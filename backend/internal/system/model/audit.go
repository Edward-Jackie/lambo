package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
)

// 日志审计权限码（日志追加写、不可编辑）。
const (
	PermissionAuditQuery  = "system:audit:query"
	PermissionAuditCreate = "system:audit:create"
	PermissionAuditDelete = "system:audit:delete"
)

const (
	AuditDefaultPageSize = pagination.DefaultSize
	AuditMaxPageSize     = pagination.MaxSize
	AuditMaxPage         = pagination.MaxPage
)

// 日志类别与结果。
const (
	AuditCategoryLogin     = "login"
	AuditCategoryOperation = "operation"
	AuditResultSuccess     = "success"
	AuditResultFailure     = "failure"
)

var AuditCategories = []string{AuditCategoryLogin, AuditCategoryOperation}
var AuditResults = []string{AuditResultSuccess, AuditResultFailure}

var (
	ErrAuditInvalid  = errors.New("参数无效")
	ErrAuditNotFound = errors.New("记录不存在")
)

// 敏感字段名（键）匹配：密码、令牌、密钥、凭据、手机号等。
var auditSensitiveKeyPattern = regexp.MustCompile(`(?i)(password|passwd|pwd|secret|token|authorization|cookie|jwt|credential|private[_-]?key|access[_-]?key|phone|mobile|tel|密码|令牌|密钥|凭据|手机号|电话)`)
var auditPhonePattern = regexp.MustCompile(`(1[3-9]\d)\d{4}(\d{4})`)
var auditBearerPattern = regexp.MustCompile(`(?i)(bearer\s+)[a-z0-9._-]+`)
var auditLongTokenPattern = regexp.MustCompile(`[A-Za-z0-9_-]{40,}`)

// AuditLog 登录日志与操作日志共用一张表，用 Category 区分。
// 摘要字段写入前必须经过 SanitizeSummary / RedactSensitiveMap 脱敏。
type AuditLog struct {
	ID uint64 `json:"id" gorm:"primaryKey"`
	// 请求 ID（来自 gin 上下文 request_id，取不到时为空串）
	RequestID string `json:"requestId" gorm:"column:request_id;size:64;index"`
	// 类别 login/operation
	Category string `json:"category" gorm:"column:category;not null;size:16;index"`
	// 操作者 ID
	ActorID uint64 `json:"actorId" gorm:"column:actor_id;not null;index"`
	// 操作者名称
	ActorName string `json:"actorName" gorm:"column:actor_name;not null;size:64"`
	// 模块
	Module string `json:"module" gorm:"column:module;not null;size:64;index"`
	// 动作
	Action string `json:"action" gorm:"column:action;not null;size:64;index"`
	// 结果 success/failure
	Result string `json:"result" gorm:"column:result;not null;size:16;index"`
	// 耗时（毫秒）
	DurationMs int64 `json:"durationMs" gorm:"column:duration_ms;not null"`
	// 摘要（已脱敏）
	Summary string `json:"summary" gorm:"column:summary;not null;size:2000"`
	// 来源 IP
	IP        string    `json:"ip" gorm:"column:ip;size:64"`
	CreatedAt time.Time `json:"createdAt"`
}

func (m *AuditLog) TableName() string { return "system_audit_log" }

// AuditLogPayload 登记日志时可编辑字段；操作者、请求 ID、IP、时间由服务端补全。
// Fields 是可选的结构化明细，写入前会经 RedactSensitiveMap 逐键脱敏。
type AuditLogPayload struct {
	Category   *string                `json:"category"`
	Module     *string                `json:"module"`
	Action     *string                `json:"action"`
	Result     *string                `json:"result"`
	DurationMs *int64                 `json:"durationMs"`
	Summary    *string                `json:"summary"`
	Fields     map[string]interface{} `json:"fields"`
}

type AuditLogQuery struct {
	Page      int     `form:"page"`
	PageSize  int     `form:"pageSize"`
	ActorID   *uint64 `form:"actorId"`
	Category  *string `form:"category"`
	Module    *string `form:"module"`
	Result    *string `form:"result"`
	StartTime *string `form:"startTime"`
	EndTime   *string `form:"endTime"`
}

type AuditLogPage struct {
	Items []AuditLog `json:"items"`
	Total int64      `json:"total"`
}

func (p *AuditLogPayload) ApplyDefaults() {
	if p.Category == nil {
		value := AuditCategoryOperation
		p.Category = &value
	}
	if p.Result == nil {
		value := AuditResultSuccess
		p.Result = &value
	}
	if p.DurationMs == nil {
		value := int64(0)
		p.DurationMs = &value
	}
	if p.Summary == nil {
		value := ""
		p.Summary = &value
	}
}

func (p *AuditLogPayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrAuditInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.Category == nil || !containsString(AuditCategories, *p.Category) {
		return invalid("请选择有效的日志类别")
	}
	if p.Module == nil || strings.TrimSpace(*p.Module) == "" {
		return invalid("请提供模块")
	}
	module := strings.TrimSpace(*p.Module)
	p.Module = &module
	if len(utf16.Encode([]rune(module))) > 64 {
		return invalid("模块超出最大长度")
	}
	if p.Action == nil || strings.TrimSpace(*p.Action) == "" {
		return invalid("请提供动作")
	}
	action := strings.TrimSpace(*p.Action)
	p.Action = &action
	if len(utf16.Encode([]rune(action))) > 64 {
		return invalid("动作超出最大长度")
	}
	if p.Result == nil || !containsString(AuditResults, *p.Result) {
		return invalid("请选择有效的结果")
	}
	if p.DurationMs == nil || *p.DurationMs < 0 {
		return invalid("耗时必须是非负整数")
	}
	if p.Summary == nil {
		return invalid("请提供摘要")
	}
	if len(utf16.Encode([]rune(*p.Summary))) > 2000 {
		return invalid("摘要超出最大长度")
	}
	if len(p.Fields) > 50 {
		return invalid("结构化明细字段过多")
	}
	return nil
}

// ParsedTime 保存校验过的时间范围，避免 repository 重复解析。
type ParsedTime struct {
	StartTime *time.Time
	EndTime   *time.Time
}

// Validate 同时完成时间范围解析，返回可在 repository 直接使用的边界。
func (q *AuditLogQuery) Validate() (ParsedTime, error) {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrAuditInvalid, message) }
	if err := pagination.Validate(q.Page, q.PageSize, ErrAuditInvalid); err != nil {
		return ParsedTime{}, err
	}
	if q.Category != nil && !containsString(AuditCategories, *q.Category) {
		return ParsedTime{}, invalid("请选择有效的日志类别")
	}
	if q.Result != nil && !containsString(AuditResults, *q.Result) {
		return ParsedTime{}, invalid("请选择有效的结果")
	}
	if q.Module != nil {
		value := strings.TrimSpace(*q.Module)
		q.Module = &value
		if value == "" {
			return ParsedTime{}, invalid("请输入模块")
		}
	}
	var parsed ParsedTime
	if q.StartTime != nil && strings.TrimSpace(*q.StartTime) != "" {
		t, err := ParseAuditTime(*q.StartTime)
		if err != nil {
			return ParsedTime{}, invalid("开始时间格式无效，需为 RFC3339")
		}
		parsed.StartTime = &t
	}
	if q.EndTime != nil && strings.TrimSpace(*q.EndTime) != "" {
		t, err := ParseAuditTime(*q.EndTime)
		if err != nil {
			return ParsedTime{}, invalid("结束时间格式无效，需为 RFC3339")
		}
		parsed.EndTime = &t
	}
	if parsed.StartTime != nil && parsed.EndTime != nil && parsed.StartTime.After(*parsed.EndTime) {
		return ParsedTime{}, invalid("开始时间不能晚于结束时间")
	}
	return parsed, nil
}

// ParseAuditTime 兼容 RFC3339 与「YYYY-MM-DD HH:MM:SS」两种输入，统一按本地时区解析。
func ParseAuditTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", value, time.Local)
}

func ValidateAuditID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: ID 无效", ErrAuditInvalid)
	}
	return nil
}

// SanitizeSummary 对任意摘要文本做最终脱敏：手机号、Bearer 令牌、长令牌一律打码。
func SanitizeSummary(text string) string {
	if text == "" {
		return ""
	}
	text = auditPhonePattern.ReplaceAllString(text, "$1****$2")
	text = auditBearerPattern.ReplaceAllString(text, "$1[已隐藏]")
	text = auditLongTokenPattern.ReplaceAllString(text, "[已隐藏]")
	return text
}

// RedactSensitiveMap 把键值集合转成可安全写入的摘要：
// 敏感键的值直接替换为 ***；非敏感字符串值再做一次文本脱敏；最后整体脱敏并按 key 排序保证稳定。
func RedactSensitiveMap(fields map[string]interface{}) string {
	if len(fields) == 0 {
		return ""
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	sanitized := make(map[string]interface{}, len(fields))
	for _, key := range keys {
		value := fields[key]
		if auditSensitiveKeyPattern.MatchString(key) {
			sanitized[key] = "***"
			continue
		}
		if text, ok := value.(string); ok {
			sanitized[key] = SanitizeSummary(text)
		} else {
			sanitized[key] = value
		}
	}
	data, err := json.Marshal(sanitized)
	if err != nil {
		return SanitizeSummary(fmt.Sprint(fields))
	}
	return SanitizeSummary(string(data))
}
