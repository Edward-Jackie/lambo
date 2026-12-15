// excel 包为业务模块提供单表模板与批量数据读写。列的读写权限由调用方按字段声明传入。
package excel

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/xuri/excelize/v2"
)

const (
	MaxFileSize     = 5 << 20
	MaxImportRows   = 2000
	MaxExportRows   = 10000
	maxUncompressed = 32 << 20
	sheetName       = "Sheet1"
)

var ErrInvalid = errors.New("表格数据无效")

type Option struct {
	Label    string
	Value    any
	Disabled bool
}

type Column struct {
	Name, Label, Kind, Widget string
	Required                  bool
	Options                   []Option
}

// Download 仅在工作簿完整生成后写出，避免中途出错时下载半个文件。
func Download(w http.ResponseWriter, name string, data []byte) error {
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name + ".xlsx"}))
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	_, err := w.Write(data)
	return err
}

// Template 将输入列设为文本，防止编号前导零、日期和长数字被电子表格自动改写。
func Template(columns []Column) ([]byte, error) {
	f, err := newBook(columns, true)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	for i, col := range columns {
		key, _ := excelize.ColumnNumberToName(i + 1)
		rule := excelize.NewDataValidation(!col.Required)
		rule.SetSqref(fmt.Sprintf("%s2:%s%d", key, key, MaxImportRows+1))
		tip := "可选"
		if col.Required {
			tip = "必填，仅设有默认值时可留空"
		}
		switch col.Widget {
		case "date":
			tip += "，格式为 YYYY-MM-DD"
		case "datetime":
			tip += "，格式为 YYYY-MM-DD HH:mm:ss"
		case "image", "file":
			tip += "，填写系统文件 ID"
		case "checkbox":
			tip += "，多项用英文逗号分隔"
		}
		rule.SetInput("填写提示", tip)
		var labels []string
		for _, opt := range col.Options {
			if !opt.Disabled {
				labels = append(labels, opt.Label)
			}
		}
		// 下拉文本超过 Excel 限制、含分隔符或会被解释为公式时，仅保留提示。
		joined := strings.Join(labels, ",")
		if col.Widget != "checkbox" && len(labels) > 0 && !strings.HasPrefix(joined, "=") && strings.Count(joined, ",") == len(labels)-1 && len(utf16.Encode([]rune(joined))) <= 255 {
			if err = rule.SetDropList(labels); err != nil {
				return nil, err
			}
		}
		if err = f.AddDataValidation(sheetName, rule); err != nil {
			return nil, err
		}
	}
	return encode(f)
}

func newBook(columns []Column, template bool) (*excelize.File, error) {
	if len(columns) == 0 || len(columns) > excelize.MaxColumns {
		return nil, fmt.Errorf("%w: 表格列数超出范围", ErrInvalid)
	}
	f := excelize.NewFile()
	last, _ := excelize.ColumnNumberToName(len(columns))
	if template {
		style, err := f.NewStyle(&excelize.Style{NumFmt: 49})
		if err == nil {
			err = f.SetColStyle(sheetName, "A:"+last, style)
		}
		if err != nil {
			f.Close()
			return nil, err
		}
	}
	header, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"23558A"}, Pattern: 1},
	})
	if err != nil {
		f.Close()
		return nil, err
	}
	if err = f.SetColWidth(sheetName, "A", last, 24); err != nil {
		f.Close()
		return nil, err
	}
	for i, col := range columns {
		key, _ := excelize.ColumnNumberToName(i + 1)
		if err = f.SetCellStr(sheetName, key+"1", col.Label); err != nil {
			f.Close()
			return nil, err
		}
	}
	if err = f.SetCellStyle(sheetName, "A1", last+"1", header); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func encode(f *excelize.File) ([]byte, error) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Export 只接收生成器列出的可导出值，禁止整行结构体回退。字符串一律写为文本，避免公式执行。
func Export[T any](ctx context.Context, columns []Column, items []T, values func(*T) []any) ([]byte, error) {
	if len(items) > MaxExportRows {
		return nil, fmt.Errorf("%w: 导出最多 %d 行，请缩小筛选范围", ErrInvalid, MaxExportRows)
	}
	f, err := newBook(columns, false)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	total := 0
	for i := range items {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		cells := values(&items[i])
		if len(cells) != len(columns) {
			return nil, errors.New("导出字段与表头不匹配")
		}
		for j, v := range cells {
			value := scalar(v)
			text := columns[j].display(value)
			total += len(text)
			if total > maxUncompressed {
				return nil, fmt.Errorf("%w: 导出内容过大，请缩小筛选范围", ErrInvalid)
			}
			if len(utf16.Encode([]rune(text))) > excelize.TotalCellChars {
				return nil, fmt.Errorf("%w: 第 %d 行「%s」超出单元格长度限制", ErrInvalid, i+2, columns[j].Label)
			}
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			// 普通数值可直接参与表格运算，超过 Excel 有效数字限制的值按文本保留。
			if n, ok := value.(float64); ok && len(columns[j].Options) == 0 && strconv.FormatFloat(n, 'g', 15, 64) == strconv.FormatFloat(n, 'g', -1, 64) {
				err = f.SetCellFloat(sheetName, cell, n, -1, 64)
			} else {
				err = f.SetCellStr(sheetName, cell, text)
			}
			if err != nil {
				return nil, err
			}
		}
	}
	return encode(f)
}

func scalar(v any) any {
	switch p := v.(type) {
	case *string:
		if p == nil {
			return ""
		}
		v = *p
	case *bool:
		if p == nil {
			return ""
		}
		v = *p
	case *float64:
		if p == nil {
			return ""
		}
		v = *p
	}
	return v
}

func (c Column) display(v any) string {
	if v == nil {
		return ""
	}
	if c.Widget == "checkbox" {
		values := strings.Split(fmt.Sprint(v), ",")
		for i, value := range values {
			for _, opt := range c.Options {
				if opt.Value == value {
					values[i] = opt.Label
					break
				}
			}
		}
		return strings.Join(values, ",")
	}
	for _, opt := range c.Options {
		if opt.Value == v {
			return opt.Label
		}
	}
	if n, ok := v.(float64); ok {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}
