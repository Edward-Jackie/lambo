package excel

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/xuri/excelize/v2"
)

// Upload 只接收一个 file 文件，限制完整表单与文件本身的大小。
func Upload(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, MaxFileSize+(1<<20))
	if err := r.ParseMultipartForm(MaxFileSize); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: 请上传有效的 Excel 文件", ErrInvalid)
	}
	defer r.MultipartForm.RemoveAll()
	files := r.MultipartForm.File
	if len(files) != 1 || len(files["file"]) != 1 || len(r.MultipartForm.Value) != 0 {
		return nil, fmt.Errorf("%w: 请使用 file 上传一个 Excel 文件", ErrInvalid)
	}
	header := files["file"][0]
	if !strings.EqualFold(filepath.Ext(header.Filename), ".xlsx") {
		return nil, fmt.Errorf("%w: 只支持 .xlsx 文件", ErrInvalid)
	}
	if header.Size > MaxFileSize {
		return nil, &http.MaxBytesError{Limit: MaxFileSize}
	}
	file, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

// Import 先按模板解析并逐行复用新增校验，全部通过后再由仓储在同一事务中落库。
func Import[P, T any](ctx context.Context, data []byte, columns []Column, prepare func(P) (*T, error)) ([]T, error) {
	if len(data) > MaxFileSize {
		return nil, &http.MaxBytesError{Limit: MaxFileSize}
	}
	if err := checkWorkbook(data); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: maxUncompressed, UnzipXMLSizeLimit: 8 << 20})
	if err != nil {
		return nil, fmt.Errorf("%w: 请使用未加密的 .xlsx 工作簿", ErrInvalid)
	}
	defer f.Close()
	names := f.GetSheetList()
	if len(names) != 1 {
		return nil, fmt.Errorf("%w: 请保留一张数据表", ErrInvalid)
	}
	props, err := f.GetWorkbookProps()
	if err != nil {
		return nil, fmt.Errorf("%w: 无法读取工作簿属性", ErrInvalid)
	}
	date1904 := props.Date1904 != nil && *props.Date1904
	rows, err := f.Rows(names[0])
	if err != nil {
		return nil, fmt.Errorf("%w: 无法读取工作表", ErrInvalid)
	}
	defer rows.Close()
	var items []T
	total := 0
	for line := 1; rows.Next(); line++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if line > MaxImportRows+1 {
			return nil, fmt.Errorf("%w: 数据最多 %d 行", ErrInvalid, MaxImportRows)
		}
		cells, err := rows.Columns(excelize.Options{RawCellValue: true})
		if err != nil {
			return nil, fmt.Errorf("%w: 第 %d 行读取失败", ErrInvalid, line)
		}
		if line == 1 {
			if len(cells) != len(columns) {
				return nil, fmt.Errorf("%w: 表头列数不符，请使用最新模板", ErrInvalid)
			}
			for i, col := range columns {
				if cells[i] != col.Label {
					return nil, fmt.Errorf("%w: 表头第 %d 列应为「%s」", ErrInvalid, i+1, col.Label)
				}
			}
			continue
		}
		if len(cells) > len(columns) {
			return nil, fmt.Errorf("%w: 第 %d 行包含模板之外的列", ErrInvalid, line)
		}
		values := make(map[string]any, len(cells))
		for i, raw := range cells {
			if raw == "" {
				continue
			}
			col := columns[i]
			// 重复引用共享字符串可能使真实数据量远大于解压后的工作簿。
			total += len(raw)
			if total > maxUncompressed {
				return nil, fmt.Errorf("%w: 导入内容过大，请拆分工作簿", ErrInvalid)
			}
			if len(utf16.Encode([]rune(raw))) > excelize.TotalCellChars {
				return nil, fmt.Errorf("%w: 第 %d 行「%s」超出单元格长度限制", ErrInvalid, line, col.Label)
			}
			value, err := col.parse(raw, date1904)
			if err != nil {
				return nil, fmt.Errorf("%w: 第 %d 行「%s」%v", ErrInvalid, line, col.Label, err)
			}
			values[col.Name] = value
		}
		if len(values) == 0 {
			continue
		}
		// 仅可编辑列能进入新增请求，保留缺省值、零值和 false 的差异。
		var payload P
		body, err := json.Marshal(values)
		if err != nil || json.Unmarshal(body, &payload) != nil {
			return nil, fmt.Errorf("%w: 第 %d 行字段格式错误", ErrInvalid, line)
		}
		item, err := prepare(payload)
		if err != nil {
			return nil, fmt.Errorf("%w: 第 %d 行，%v", ErrInvalid, line, err)
		}
		items = append(items, *item)
	}
	if rows.Error() != nil {
		return nil, fmt.Errorf("%w: 工作表读取失败", ErrInvalid)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: 没有可导入的数据", ErrInvalid)
	}
	return items, nil
}

// 工作表流式读取可能忽略损坏的尾部和未缓存结果的公式，先验证 XML，避免部分导入。
func checkWorkbook(data []byte) error {
	bad := errors.New("工作簿格式错误或文件已损坏")
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return bad
	}
	remaining := uint64(maxUncompressed)
	for _, file := range archive.File {
		if file.UncompressedSize64 > remaining {
			return errors.New("工作簿解压后超过大小限制")
		}
		remaining -= file.UncompressedSize64
		if !strings.HasPrefix(file.Name, "xl/worksheets/") || !strings.HasSuffix(file.Name, ".xml") {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			return bad
		}
		decoder := xml.NewDecoder(reader)
		var cell string
		for {
			tok, err := decoder.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				reader.Close()
				return bad
			}
			if elem, ok := tok.(xml.StartElement); ok {
				switch elem.Name.Local {
				case "c":
					for _, attr := range elem.Attr {
						if attr.Name.Local == "r" {
							cell = attr.Value
						}
						if attr.Name.Local == "t" && attr.Value == "e" {
							reader.Close()
							return errors.New("工作表存在错误值，请检查单元格")
						}
					}
				case "f":
					reader.Close()
					return fmt.Errorf("单元格 %s 包含公式，请先粘贴为值", cell)
				}
			}
		}
		reader.Close()
	}
	return nil
}

func (c Column) parse(raw string, date1904 bool) (any, error) {
	value := strings.TrimSpace(raw)
	if c.Widget == "checkbox" {
		parts := strings.Split(strings.ReplaceAll(value, "，", ","), ",")
		chosen := make(map[any]bool, len(parts))
		for _, part := range parts {
			opt, err := c.option(strings.TrimSpace(part))
			if err != nil {
				return nil, err
			}
			if chosen[opt] {
				return nil, errors.New("不能重复选择")
			}
			chosen[opt] = true
		}
		// 与前端保持同一选项顺序，等值查询不受勾选顺序影响。
		parts = parts[:0]
		for _, opt := range c.Options {
			if chosen[opt.Value] {
				parts = append(parts, fmt.Sprint(opt.Value))
			}
		}
		return strings.Join(parts, ","), nil
	}
	if len(c.Options) > 0 {
		if c.Kind == "boolean" && (value == "1" || value == "0") {
			value = strconv.FormatBool(value == "1")
		}
		return c.option(value)
	}
	if c.Widget == "date" || c.Widget == "datetime" {
		if n, err := strconv.ParseFloat(value, 64); err == nil {
			if !(n >= 0 && n < 2958466) {
				return nil, errors.New("日期序号无效")
			}
			date, err := excelize.ExcelDateToTime(n, date1904)
			if err != nil {
				return nil, errors.New("日期序号无效")
			}
			if c.Widget == "date" {
				return date.Format("2006-01-02"), nil
			}
			return date.Format("2006-01-02 15:04:05"), nil
		}
	}
	if c.Kind == "number" {
		n, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, errors.New("必须是有效数字")
		}
		return n, nil
	}
	return raw, nil
}

func (c Column) option(text string) (any, error) {
	var value any
	for _, opt := range c.Options {
		if opt.Label == text || fmt.Sprint(opt.Value) == text || (c.Kind == "boolean" && strings.EqualFold(fmt.Sprint(opt.Value), text)) {
			if opt.Disabled {
				return nil, errors.New("选项已停用")
			}
			if value != nil {
				return nil, errors.New("选项含义不明确，请检查选项配置")
			}
			value = opt.Value
		}
	}
	if value == nil {
		return nil, errors.New("不是有效选项")
	}
	return value, nil
}
