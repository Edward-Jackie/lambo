package model

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
)

// 基础文件能力权限码。
const (
	PermissionFileQuery    = "system:file:query"
	PermissionFileUpload   = "system:file:upload"
	PermissionFileDownload = "system:file:download"
	PermissionFileDelete   = "system:file:delete"
)

const (
	FileDefaultPageSize = pagination.DefaultSize
	FileMaxPageSize     = pagination.MaxSize
	FileMaxPage         = pagination.MaxPage
	// MaxFileSize 单文件大小上限 10MiB。
	MaxFileSize = 10 << 20
	// DefaultFileStorageDir 存储根目录默认值（相对项目工作目录）。
	DefaultFileStorageDir = "data/uploads"
	// FileConfigStorageDirKey viper 中可覆盖存储根目录的键。
	FileConfigStorageDirKey = "file.storage_dir"
)

var (
	ErrFileInvalid  = errors.New("参数无效")
	ErrFileNotFound = errors.New("记录不存在")
)

// allowedExtensions 文件类型白名单：扩展名 -> Content-Type。仅允许这些类型落盘。
var allowedExtensions = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".bmp":  "image/bmp",
	".pdf":  "application/pdf",
	".txt":  "text/plain",
	".csv":  "text/csv",
	".json": "application/json",
	".md":   "text/markdown",
	".log":  "text/plain",
	".zip":  "application/zip",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".ppt":  "application/vnd.ms-powerpoint",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
}

var unsafeFileNameChars = regexp.MustCompile(`[^\p{L}\p{N}._-]+`)

// AllowedExtensions 返回白名单副本，供前端/接口展示可用类型。
func AllowedExtensions() map[string]string {
	result := make(map[string]string, len(allowedExtensions))
	for ext, contentType := range allowedExtensions {
		result[ext] = contentType
	}
	return result
}

// AllowedExtension 校验扩展名是否在白名单，返回规范化的扩展名与 Content-Type。
func AllowedExtension(name string) (ext string, contentType string, ok bool) {
	ext = strings.ToLower(filepath.Ext(name))
	contentType, ok = allowedExtensions[ext]
	return ext, contentType, ok
}

// IsAllowedExtension 仅判断扩展名是否允许。
func IsAllowedExtension(ext string) bool {
	_, ok := allowedExtensions[strings.ToLower(ext)]
	return ok
}

// NormalizeFileName 规范化文件名以防止路径穿越：
// 直接拒绝任何路径分隔符与 .. 片段，替换其余不安全字符，
// 拒绝隐藏名、校验长度与白名单扩展名。落盘路径另由随机名生成，绝不复用客户端名称。
func NormalizeFileName(name string) (string, error) {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrFileInvalid, message) }
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return "", invalid("不允许隐藏文件或无有效名称")
	}
	// 含路径分隔符或 .. 一律拒绝，避免把穿越意图静默改写成普通名称。
	if strings.ContainsAny(name, "/\\") || strings.Contains(name, "..") {
		return "", invalid("文件名不允许包含路径片段")
	}
	normalized := unsafeFileNameChars.ReplaceAllString(name, "_")
	normalized = strings.Trim(normalized, " ")
	if normalized == "" {
		return "", invalid("不允许隐藏文件或无有效名称")
	}
	if len(utf16.Encode([]rune(normalized))) > 180 {
		return "", invalid("文件名超出最大长度")
	}
	if _, _, ok := AllowedExtension(normalized); !ok {
		return "", invalid("不允许的文件类型")
	}
	return normalized, nil
}

// ValidateFileSize 校验文件大小在 1—10MiB 之间。
func ValidateFileSize(size int64) error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrFileInvalid, message) }
	if size <= 0 {
		return invalid("文件内容为空")
	}
	if size > MaxFileSize {
		return invalid("文件大小超过 10MiB 限制")
	}
	return nil
}

// SafeStoredPath 把「相对存储根目录」解析为绝对路径，并确认未逃逸根目录。
// 拒绝绝对路径、.. 片段与根目录之外的任何结果。
func SafeStoredPath(baseDir, relative string) (string, error) {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrFileInvalid, message) }
	if strings.TrimSpace(relative) == "" {
		return "", invalid("存储路径为空")
	}
	clean := filepath.Clean(filepath.FromSlash(relative))
	if filepath.IsAbs(clean) || clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", invalid("存储路径越界")
	}
	root, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}
	full := filepath.Join(root, clean)
	rel, err := filepath.Rel(root, full)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", invalid("存储路径越界")
	}
	return full, nil
}

// SystemFile 上传文件的元数据。StoredPath 是相对存储根目录的路径，
// 下载时经 SafeStoredPath 还原为绝对路径，绝不接受客户端传入的路径。
type SystemFile struct {
	ID uint64 `json:"id" gorm:"primaryKey"`
	// 规范化后的展示文件名
	Name string `json:"name" gorm:"column:name;not null;size:255"`
	// 相对存储根目录的路径
	StoredPath string `json:"storedPath" gorm:"column:stored_path;not null;size:512;uniqueIndex"`
	// 扩展名
	Extension string `json:"extension" gorm:"column:extension;not null;size:16;index"`
	// Content-Type
	ContentType string `json:"contentType" gorm:"column:content_type;not null;size:128"`
	// 字节数
	Size int64 `json:"size" gorm:"column:size;not null"`
	// 上传者 ID
	UploaderID uint64 `json:"uploaderId" gorm:"column:uploader_id;not null;index"`
	// 上传者名称
	UploaderName string    `json:"uploaderName" gorm:"column:uploader_name;not null;size:64"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (m *SystemFile) TableName() string { return "system_file" }

type FileQuery struct {
	Page       int     `form:"page"`
	PageSize   int     `form:"pageSize"`
	Name       *string `form:"name"`
	Extension  *string `form:"extension"`
	UploaderID *uint64 `form:"uploaderId"`
}

type FilePage struct {
	Items []SystemFile `json:"items"`
	Total int64        `json:"total"`
}

func (q *FileQuery) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrFileInvalid, message) }
	if err := pagination.Validate(q.Page, q.PageSize, ErrFileInvalid); err != nil {
		return err
	}
	if q.Name != nil {
		value := strings.TrimSpace(*q.Name)
		q.Name = &value
		if value == "" {
			return invalid("请输入文件名")
		}
	}
	if q.Extension != nil {
		value := strings.TrimSpace(*q.Extension)
		q.Extension = &value
		if value != "" && !IsAllowedExtension(value) {
			return invalid("查询的文件类型不在白名单内")
		}
	}
	return nil
}

func ValidateFileID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: ID 无效", ErrFileInvalid)
	}
	return nil
}
