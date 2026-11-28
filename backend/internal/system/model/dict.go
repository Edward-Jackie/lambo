package model

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// 字典管理权限码。集中定义在这里，供 ExtraPermissionCatalog 与 handler 复用。
const (
	PermissionDictQuery  = "system:dict:query"
	PermissionDictCreate = "system:dict:create"
	PermissionDictUpdate = "system:dict:update"
	PermissionDictDelete = "system:dict:delete"
)

const (
	DictDefaultPageSize = 20
	DictMaxPageSize     = 100
	DictMaxPage         = 1000000
)

// 字典值类型与语义色调白名单；仅保存语义标识，不保存任何 UI 库 CSS 类名。
const (
	DictValueTypeString  = "string"
	DictValueTypeNumber  = "number"
	DictValueTypeBoolean = "boolean"
)

var DictValueTypes = []string{DictValueTypeString, DictValueTypeNumber, DictValueTypeBoolean}
var DictTones = []string{"", "success", "warning", "danger", "info"}

var (
	ErrDictInvalid       = errors.New("参数无效")
	ErrDictNotFound      = errors.New("记录不存在")
	ErrDictItemProtected = errors.New("字典成员受保护")
)

var dictCodePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.-]{0,63}$`)
var dictItemKeyPattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,64}$`)

// DictType 字典类型，类型编码全局唯一。
type DictType struct {
	ID uint64 `json:"id" gorm:"primaryKey"`
	// 类型编码
	Code string `json:"code" gorm:"column:code;not null;size:64;uniqueIndex"`
	// 类型名称
	Name string `json:"name" gorm:"column:name;not null;size:64;index"`
	// 启停
	Enabled bool `json:"enabled" gorm:"column:enabled;not null;index"`
	// 备注
	Remark    *string   `json:"remark,omitempty" gorm:"column:remark;size:500"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (m *DictType) TableName() string { return "system_dict_type" }

// DictItem 字典成员。ItemKey 是成员稳定标识，Value 是存储值，二者在同一类型内唯一。
type DictItem struct {
	ID uint64 `json:"id" gorm:"primaryKey"`
	// 所属类型编码
	TypeCode string `json:"typeCode" gorm:"column:type_code;not null;size:64;uniqueIndex:uk_dict_item_key,priority:1;uniqueIndex:uk_dict_item_value,priority:1"`
	// 成员稳定标识（创建后不可修改）
	ItemKey string `json:"itemKey" gorm:"column:item_key;not null;size:64;uniqueIndex:uk_dict_item_key,priority:2"`
	// 存储值
	Value string `json:"value" gorm:"column:value;not null;size:128;uniqueIndex:uk_dict_item_value,priority:2"`
	// 显示名称
	Label string `json:"label" gorm:"column:label;not null;size:128"`
	// 值类型 string/number/boolean
	ValueType string `json:"valueType" gorm:"column:value_type;not null;size:16"`
	// 语义色调标识 success/warning/danger/info，可为空
	Tone string `json:"tone" gorm:"column:tone;not null;size:16"`
	// 排序
	Sort float64 `json:"sort" gorm:"column:sort;not null"`
	// 启停
	Enabled   bool      `json:"enabled" gorm:"column:enabled;not null;index"`
	Remark    *string   `json:"remark,omitempty" gorm:"column:remark;size:500"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (m *DictItem) TableName() string { return "system_dict_item" }

// DictTypePayload 仅接收可编辑字段；指针区分缺省与合法零值。
type DictTypePayload struct {
	Code    *string `json:"code"`
	Name    *string `json:"name"`
	Enabled *bool   `json:"enabled"`
	Remark  *string `json:"remark"`
}

// DictItemPayload 仅接收可编辑字段。
type DictItemPayload struct {
	TypeCode  *string  `json:"typeCode"`
	ItemKey   *string  `json:"itemKey"`
	Value     *string  `json:"value"`
	Label     *string  `json:"label"`
	ValueType *string  `json:"valueType"`
	Tone      *string  `json:"tone"`
	Sort      *float64 `json:"sort"`
	Enabled   *bool    `json:"enabled"`
	Remark    *string  `json:"remark"`
}

type DictTypeQuery struct {
	Page     int     `form:"page"`
	PageSize int     `form:"pageSize"`
	Code     *string `form:"code"`
	Name     *string `form:"name"`
	Enabled  *bool   `form:"enabled"`
}

type DictItemQuery struct {
	Page      int     `form:"page"`
	PageSize  int     `form:"pageSize"`
	TypeCode  *string `form:"typeCode"`
	Keyword   *string `form:"keyword"`
	ValueType *string `form:"valueType"`
	Enabled   *bool   `form:"enabled"`
}

type DictTypePage struct {
	Items []DictType `json:"items"`
	Total int64      `json:"total"`
}

type DictItemPage struct {
	Items []DictItem `json:"items"`
	Total int64      `json:"total"`
}

// DictOption 下拉与回显共用的最小选项，enabled 让前端区分可用项与历史项。
type DictOption struct {
	ItemKey   string  `json:"itemKey"`
	Value     string  `json:"value"`
	Label     string  `json:"label"`
	ValueType string  `json:"valueType"`
	Tone      string  `json:"tone"`
	Sort      float64 `json:"sort"`
	Enabled   bool    `json:"enabled"`
}

// DictOptionBatch 一个接口批量返回多个类型的选项。
type DictOptionBatch struct {
	Types map[string][]DictOption `json:"types"`
}

// DictResolvePayload 历史值回显请求。
type DictResolvePayload struct {
	TypeCode string   `json:"typeCode"`
	Values   []string `json:"values"`
}

// ResolvedDictValue 历史值诊断结果：保留原值，未知/停用均给中文标注，不静默丢失。
type ResolvedDictValue struct {
	Value  string `json:"value"`
	Label  string `json:"label"`
	Tone   string `json:"tone"`
	Status string `json:"status"` // active | disabled | unknown
}

func (p *DictTypePayload) ApplyDefaults() {
	if p.Enabled == nil {
		value := true
		p.Enabled = &value
	}
}

func (p *DictTypePayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrDictInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.Code == nil {
		return invalid("请提供类型编码")
	}
	value := strings.TrimSpace(*p.Code)
	p.Code = &value
	if !dictCodePattern.MatchString(value) {
		return invalid("类型编码需以字母开头，仅含字母、数字、下划线、点或连字符，最长 64 位")
	}
	if p.Name == nil {
		return invalid("请提供类型名称")
	}
	name := strings.TrimSpace(*p.Name)
	p.Name = &name
	if name == "" {
		return invalid("请输入类型名称")
	}
	if len(utf16.Encode([]rune(name))) > 64 {
		return invalid("类型名称超出最大长度")
	}
	if p.Enabled == nil {
		return invalid("请提供状态")
	}
	if p.Remark != nil && len(utf16.Encode([]rune(*p.Remark))) > 500 {
		return invalid("备注超出最大长度")
	}
	return nil
}

func (p *DictItemPayload) ApplyDefaults() {
	if p.ValueType == nil {
		value := DictValueTypeString
		p.ValueType = &value
	}
	if p.Tone == nil {
		value := ""
		p.Tone = &value
	}
	if p.Sort == nil {
		value := float64(0)
		p.Sort = &value
	}
	if p.Enabled == nil {
		value := true
		p.Enabled = &value
	}
}

func (p *DictItemPayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrDictInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.TypeCode == nil {
		return invalid("请提供所属类型编码")
	}
	typeCode := strings.TrimSpace(*p.TypeCode)
	p.TypeCode = &typeCode
	if !dictCodePattern.MatchString(typeCode) {
		return invalid("所属类型编码无效")
	}
	if p.ItemKey == nil {
		return invalid("请提供成员稳定标识")
	}
	itemKey := strings.TrimSpace(*p.ItemKey)
	p.ItemKey = &itemKey
	if !dictItemKeyPattern.MatchString(itemKey) {
		return invalid("成员稳定标识仅含字母、数字、下划线、点或连字符，最长 64 位")
	}
	if p.Value == nil {
		return invalid("请提供存储值")
	}
	if *p.Value == "" {
		return invalid("存储值不能为空")
	}
	if len(utf16.Encode([]rune(*p.Value))) > 128 {
		return invalid("存储值超出最大长度")
	}
	if p.Label == nil {
		return invalid("请提供显示名称")
	}
	label := strings.TrimSpace(*p.Label)
	p.Label = &label
	if label == "" {
		return invalid("请输入显示名称")
	}
	if len(utf16.Encode([]rune(label))) > 128 {
		return invalid("显示名称超出最大长度")
	}
	if p.ValueType == nil {
		return invalid("请提供值类型")
	}
	if !containsString(DictValueTypes, *p.ValueType) {
		return invalid("请选择有效的值类型")
	}
	if err := ValidateDictValueByType(*p.ValueType, *p.Value); err != nil {
		return err
	}
	if p.Tone == nil {
		return invalid("请提供语义色调")
	}
	if !containsString(DictTones, *p.Tone) {
		return invalid("请选择有效的语义色调")
	}
	if p.Sort == nil {
		return invalid("请提供排序")
	}
	if math.IsNaN(*p.Sort) || math.IsInf(*p.Sort, 0) || (math.Trunc(*p.Sort) == *p.Sort && math.Abs(*p.Sort) > 9007199254740991) {
		return invalid("排序必须是有效数字")
	}
	if p.Enabled == nil {
		return invalid("请提供状态")
	}
	if p.Remark != nil && len(utf16.Encode([]rune(*p.Remark))) > 500 {
		return invalid("备注超出最大长度")
	}
	return nil
}

func (q *DictTypeQuery) Validate() error { return validateDictQuery(q.Page, q.PageSize) }
func (q *DictItemQuery) Validate() error { return validateDictQuery(q.Page, q.PageSize) }

func validateDictQuery(page, pageSize int) error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrDictInvalid, message) }
	if page < 1 || page > DictMaxPage {
		return invalid("page 超出范围")
	}
	if pageSize < 1 || pageSize > DictMaxPageSize {
		return invalid("pageSize 超出范围")
	}
	return nil
}

func (p *DictResolvePayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrDictInvalid, message) }
	if !dictCodePattern.MatchString(p.TypeCode) {
		return invalid("类型编码无效")
	}
	if len(p.Values) == 0 || len(p.Values) > 200 {
		return invalid("待回显值数量需在 1—200 之间")
	}
	for _, value := range p.Values {
		if len(utf16.Encode([]rune(value))) > 128 {
			return invalid("待回显值超出最大长度")
		}
	}
	return nil
}

func ValidateDictID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: ID 无效", ErrDictInvalid)
	}
	return nil
}

// ValidateDictValueByType 校验存储值与声明的值类型一致。
func ValidateDictValueByType(valueType, value string) error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrDictInvalid, message) }
	switch valueType {
	case DictValueTypeString:
		return nil
	case DictValueTypeNumber:
		if _, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err != nil {
			return invalid("值类型为 number，但存储值不是有效数字")
		}
	case DictValueTypeBoolean:
		if value != "true" && value != "false" {
			return invalid("值类型为 boolean，但存储值不是 true/false")
		}
	default:
		return invalid("请选择有效的值类型")
	}
	return nil
}

// ValidateDictItemUniqueness 纯逻辑校验：同一类型内成员稳定标识与存储值必须唯一。
// existing 为该类型下已有成员，excludeID 为编辑时排除的自身 ID。
func ValidateDictItemUniqueness(existing []DictItem, candidate DictItem, excludeID uint64) error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrDictInvalid, message) }
	for _, item := range existing {
		if item.ID == excludeID {
			continue
		}
		if item.ItemKey == candidate.ItemKey {
			return invalid("成员稳定标识 " + candidate.ItemKey + " 已存在")
		}
		if item.Value == candidate.Value {
			return invalid("存储值 " + candidate.Value + " 已存在")
		}
	}
	return nil
}

// CheckDictItemMutation 纯逻辑校验成员变更：稳定标识不可变；
// 已启用成员的类型与存储值不可改号，必须先停用再新增完成迁移。
func CheckDictItemMutation(existing DictItem, newTypeCode, newItemKey, newValue string) error {
	if existing.ItemKey != newItemKey {
		return fmt.Errorf("%w: 成员稳定标识创建后不可修改", ErrDictItemProtected)
	}
	if existing.Enabled && existing.TypeCode != newTypeCode {
		return fmt.Errorf("%w: 已启用的成员不允许变更所属类型，请先停用该成员，再在新类型下新增完成迁移", ErrDictItemProtected)
	}
	if existing.Enabled && existing.Value != newValue {
		return fmt.Errorf("%w: 已启用的存储值不允许直接改号，请先停用该成员，再新增新值完成迁移", ErrDictItemProtected)
	}
	return nil
}

// CheckDictItemDeletion 纯逻辑校验删除：已启用成员不允许删除。
func CheckDictItemDeletion(existing DictItem) error {
	if existing.Enabled {
		return fmt.Errorf("%w: 已启用的字典成员不允许删除，请先停用", ErrDictItemProtected)
	}
	return nil
}

// ResolveDictValues 历史值回显：命中启用成员返回显示名；命中停用成员加「已停用」；
// 找不到返回「未知」。三种情况都保留原始值，避免静默丢失。
func ResolveDictValues(items []DictItem, values []string) []ResolvedDictValue {
	index := make(map[string]DictItem, len(items))
	for _, item := range items {
		index[item.Value] = item
	}
	result := make([]ResolvedDictValue, 0, len(values))
	for _, value := range values {
		item, ok := index[value]
		switch {
		case ok && item.Enabled:
			result = append(result, ResolvedDictValue{Value: value, Label: item.Label, Tone: item.Tone, Status: "active"})
		case ok:
			result = append(result, ResolvedDictValue{Value: value, Label: item.Label + "（已停用）", Tone: item.Tone, Status: "disabled"})
		default:
			result = append(result, ResolvedDictValue{Value: value, Label: value + "（未知）", Status: "unknown"})
		}
	}
	return result
}

// ParseDictCodes 拆分批量查询的类型编码，去重并限制数量。
func ParseDictCodes(raw string) ([]string, error) {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrDictInvalid, message) }
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}, nil
	}
	parts := strings.Split(raw, ",")
	seen := make(map[string]bool, len(parts))
	codes := make([]string, 0, len(parts))
	for _, part := range parts {
		code := strings.TrimSpace(part)
		if code == "" {
			continue
		}
		if !dictCodePattern.MatchString(code) {
			return nil, invalid("批量查询包含无效的类型编码")
		}
		if !seen[code] {
			seen[code] = true
			codes = append(codes, code)
		}
	}
	if len(codes) > 20 {
		return nil, invalid("一次最多批量查询 20 个类型")
	}
	return codes, nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
