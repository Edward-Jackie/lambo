package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
)

// 参数配置权限码。
const (
	PermissionConfigQuery  = "system:config:query"
	PermissionConfigCreate = "system:config:create"
	PermissionConfigUpdate = "system:config:update"
	PermissionConfigDelete = "system:config:delete"
)

const (
	ConfigDefaultPageSize = pagination.DefaultSize
	ConfigMaxPageSize     = pagination.MaxSize
	ConfigMaxPage         = pagination.MaxPage
)

// 参数种类：系统参数仅后端维护，可下发参数允许进入前端下发接口。
const (
	ConfigKindSystem = "system"
	ConfigKindPublic = "public"
)

// 参数值类型。
const (
	ConfigValueTypeString  = "string"
	ConfigValueTypeNumber  = "number"
	ConfigValueTypeBoolean = "boolean"
	ConfigValueTypeJSON    = "json"
)

var ConfigKinds = []string{ConfigKindSystem, ConfigKindPublic}
var ConfigValueTypes = []string{ConfigValueTypeString, ConfigValueTypeNumber, ConfigValueTypeBoolean, ConfigValueTypeJSON}

var (
	ErrConfigInvalid  = errors.New("参数无效")
	ErrConfigNotFound = errors.New("记录不存在")
)

var configKeyPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.-]{0,127}$`)

// configSecretKeyPattern 识别运行密钥类参数，命中者永不进入可下发接口。
// 覆盖 DSN、密码、JWT/令牌、各类密钥与凭据等常见命名。
var configSecretKeyPattern = regexp.MustCompile(`(?i)(dsn|password|passwd|pwd|secret|token|jwt|credential|private[_-]?key|access[_-]?key|api[_-]?key|密钥|密码|令牌|私钥|凭据)`)

// SystemConfig 参数配置项。列名使用 config_key/config_value 规避 SQL 关键字。
type SystemConfig struct {
	ID uint64 `json:"id" gorm:"primaryKey"`
	// 参数键，全局唯一
	Key string `json:"key" gorm:"column:config_key;not null;size:128;uniqueIndex"`
	// 当前值
	Value string `json:"value" gorm:"column:config_value;not null;size:2000"`
	// 默认值（当前值为空时回退）
	DefaultValue string `json:"defaultValue" gorm:"column:default_value;not null;size:2000"`
	// 值类型 string/number/boolean/json
	ValueType string `json:"valueType" gorm:"column:value_type;not null;size:16"`
	// 种类：system 系统参数 / public 可下发前端参数
	Kind string `json:"kind" gorm:"column:kind;not null;size:16;index"`
	// 备注
	Remark    *string   `json:"remark,omitempty" gorm:"column:remark;size:500"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (m *SystemConfig) TableName() string { return "system_config" }

// ConfigPayload 仅接收可编辑字段。
type ConfigPayload struct {
	Key          *string `json:"key"`
	Value        *string `json:"value"`
	DefaultValue *string `json:"defaultValue"`
	ValueType    *string `json:"valueType"`
	Kind         *string `json:"kind"`
	Remark       *string `json:"remark"`
}

type ConfigQuery struct {
	Page     int     `form:"page"`
	PageSize int     `form:"pageSize"`
	Key      *string `form:"key"`
	Prefix   *string `form:"prefix"`
	Kind     *string `form:"kind"`
}

type ConfigPage struct {
	Items []SystemConfig `json:"items"`
	Total int64          `json:"total"`
}

// ConfigReadQuery 按 key / 前缀读取的查询参数。
type ConfigReadQuery struct {
	Key    string `form:"key"`
	Prefix string `form:"prefix"`
}

// PublicConfig 可下发前端参数的最小视图，不含默认值、备注与密钥。
type PublicConfig struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	ValueType string `json:"valueType"`
}

func (p *ConfigPayload) ApplyDefaults() {
	if p.Value == nil {
		value := ""
		p.Value = &value
	}
	if p.DefaultValue == nil {
		value := ""
		p.DefaultValue = &value
	}
	if p.ValueType == nil {
		value := ConfigValueTypeString
		p.ValueType = &value
	}
	if p.Kind == nil {
		value := ConfigKindSystem
		p.Kind = &value
	}
}

func (p *ConfigPayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrConfigInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.Key == nil {
		return invalid("请提供参数键")
	}
	key := strings.TrimSpace(*p.Key)
	p.Key = &key
	if !configKeyPattern.MatchString(key) {
		return invalid("参数键需以字母开头，仅含字母、数字、下划线、点或连字符，最长 128 位")
	}
	if p.Value == nil {
		return invalid("请提供参数值")
	}
	if p.DefaultValue == nil {
		return invalid("请提供默认值")
	}
	if len(utf16.Encode([]rune(*p.Value))) > 2000 || len(utf16.Encode([]rune(*p.DefaultValue))) > 2000 {
		return invalid("参数值或默认值超出最大长度")
	}
	if p.ValueType == nil {
		return invalid("请提供值类型")
	}
	if !containsString(ConfigValueTypes, *p.ValueType) {
		return invalid("请选择有效的值类型")
	}
	// 当前值与默认值都按声明类型校验；空串允许（依赖默认值回退）。
	if *p.Value != "" {
		if err := ValidateConfigValue(*p.ValueType, *p.Value); err != nil {
			return err
		}
	}
	if *p.DefaultValue != "" {
		if err := ValidateConfigValue(*p.ValueType, *p.DefaultValue); err != nil {
			return err
		}
	}
	if p.Kind == nil {
		return invalid("请提供参数种类")
	}
	if !containsString(ConfigKinds, *p.Kind) {
		return invalid("请选择有效的参数种类")
	}
	// 防御性约束：运行密钥不允许标记为可下发。
	if *p.Kind == ConfigKindPublic && IsSecretConfigKey(key) {
		return invalid("运行密钥类参数不允许标记为可下发前端参数")
	}
	if p.Remark != nil && len(utf16.Encode([]rune(*p.Remark))) > 500 {
		return invalid("备注超出最大长度")
	}
	return nil
}

func (q *ConfigQuery) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrConfigInvalid, message) }
	if err := pagination.Validate(q.Page, q.PageSize, ErrConfigInvalid); err != nil {
		return err
	}
	if q.Key != nil {
		value := strings.TrimSpace(*q.Key)
		q.Key = &value
		if value == "" {
			return invalid("请输入参数键")
		}
	}
	if q.Prefix != nil {
		value := strings.TrimSpace(*q.Prefix)
		q.Prefix = &value
		if value == "" {
			return invalid("请输入参数前缀")
		}
	}
	if q.Kind != nil && !containsString(ConfigKinds, *q.Kind) {
		return invalid("请选择有效的参数种类")
	}
	return nil
}

func (q *ConfigReadQuery) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrConfigInvalid, message) }
	q.Key = strings.TrimSpace(q.Key)
	q.Prefix = strings.TrimSpace(q.Prefix)
	if q.Key == "" && q.Prefix == "" {
		return invalid("请提供参数键或前缀")
	}
	if q.Key != "" && !configKeyPattern.MatchString(q.Key) {
		return invalid("参数键无效")
	}
	if q.Prefix != "" && len(utf16.Encode([]rune(q.Prefix))) > 128 {
		return invalid("参数前缀超出最大长度")
	}
	return nil
}

func ValidateConfigID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: ID 无效", ErrConfigInvalid)
	}
	return nil
}

// ValidateConfigValue 按值类型校验参数值，供默认值与当前值复用。
func ValidateConfigValue(valueType, value string) error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrConfigInvalid, message) }
	switch valueType {
	case ConfigValueTypeString:
		return nil
	case ConfigValueTypeNumber:
		if _, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err != nil {
			return invalid("值类型为 number，但参数值不是有效数字")
		}
	case ConfigValueTypeBoolean:
		if value != "true" && value != "false" {
			return invalid("值类型为 boolean，但参数值不是 true/false")
		}
	case ConfigValueTypeJSON:
		if !json.Valid([]byte(value)) {
			return invalid("值类型为 json，但参数值不是合法 JSON")
		}
	default:
		return invalid("请选择有效的值类型")
	}
	return nil
}

// IsSecretConfigKey 判断参数键是否属于运行密钥类。
func IsSecretConfigKey(key string) bool {
	return configSecretKeyPattern.MatchString(key)
}

// EffectiveConfigValue 当前值为空时回退到默认值。
func EffectiveConfigValue(config SystemConfig) string {
	if config.Value != "" {
		return config.Value
	}
	return config.DefaultValue
}

// FilterPublicConfigs 只保留可下发且非密钥的参数，结果按 key 排序保证稳定。
// 即使数据库中存在误标为 public 的密钥，也在此处被强制剔除。
func FilterPublicConfigs(configs []SystemConfig, prefix string) []PublicConfig {
	result := make([]PublicConfig, 0, len(configs))
	for _, config := range configs {
		if config.Kind != ConfigKindPublic {
			continue
		}
		if IsSecretConfigKey(config.Key) {
			continue
		}
		if prefix != "" && !strings.HasPrefix(config.Key, prefix) {
			continue
		}
		result = append(result, PublicConfig{
			Key:       config.Key,
			Value:     EffectiveConfigValue(config),
			ValueType: config.ValueType,
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Key < result[j].Key })
	return result
}

// ExtraPermissionCatalog 汇总 P1 四个模块新增的权限码，供主 agent 合并进 PermissionCatalog。
func ExtraPermissionCatalog() map[string]string {
	return map[string]string{
		PermissionDictQuery:    "字典查询",
		PermissionDictCreate:   "字典新增",
		PermissionDictUpdate:   "字典编辑",
		PermissionDictDelete:   "字典删除",
		PermissionConfigQuery:  "参数查询",
		PermissionConfigCreate: "参数新增",
		PermissionConfigUpdate: "参数编辑",
		PermissionConfigDelete: "参数删除",
		PermissionAuditQuery:   "审计日志查询",
		PermissionAuditCreate:  "审计日志登记",
		PermissionAuditDelete:  "审计日志清理",
		PermissionFileQuery:    "文件查询",
		PermissionFileUpload:   "文件上传",
		PermissionFileDownload: "文件下载",
		PermissionFileDelete:   "文件删除",
	}
}

// ExtraPageComponents 汇总 P1 四个模块的新页面组件，供主 agent 合并进 PageComponents。
func ExtraPageComponents() map[string]string {
	return map[string]string{
		"/business/dict/index":   "字典管理",
		"/business/config/index": "参数配置",
		"/business/audit/index":  "日志审计",
		"/business/file/index":   "文件管理",
	}
}

// ExtraMenuRegistrations 供主 agent 在 provideMenuCatalog 中直接展开，避免手工拼接。
func ExtraMenuRegistrations() []MenuRegistration {
	return []MenuRegistration{
		{
			Component: "/business/dict/index",
			Title:     "字典管理",
			Permissions: map[string]string{
				PermissionDictQuery:  "查询字典管理",
				PermissionDictCreate: "新增字典管理",
				PermissionDictUpdate: "编辑字典管理",
				PermissionDictDelete: "删除字典管理",
			},
		},
		{
			Component: "/business/config/index",
			Title:     "参数配置",
			Permissions: map[string]string{
				PermissionConfigQuery:  "查询参数配置",
				PermissionConfigCreate: "新增参数配置",
				PermissionConfigUpdate: "编辑参数配置",
				PermissionConfigDelete: "删除参数配置",
			},
		},
		{
			Component: "/business/audit/index",
			Title:     "日志审计",
			Permissions: map[string]string{
				PermissionAuditQuery:  "查询日志审计",
				PermissionAuditCreate: "登记日志审计",
				PermissionAuditDelete: "清理日志审计",
			},
		},
		{
			Component: "/business/file/index",
			Title:     "文件管理",
			Permissions: map[string]string{
				PermissionFileQuery:    "查询文件管理",
				PermissionFileUpload:   "上传文件管理",
				PermissionFileDownload: "下载文件管理",
				PermissionFileDelete:   "删除文件管理",
			},
		},
	}
}
