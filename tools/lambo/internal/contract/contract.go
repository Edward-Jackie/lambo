// Package contract 定义 Domain 契约：业务语义的唯一规范来源。
// 契约冻结后派生 Schema 并生成代码；设计态草图、审核记录与冻结快照由 blueprint 命令维护。
package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/token"
	"io"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
)

// Contract 覆盖 plan.md 12.2 的必要维度：标识与版本、领域边界、字段、枚举、动作与状态、
// 前后端接口、数据范围与验收场景。普通 CRUD 可不定义动作，标记为「不适用」。
type Contract struct {
	Design           *DraftDesign      `json:"design,omitempty"`
	Evolution        *EvolutionPlan    `json:"evolution,omitempty"`
	ParentRouteName  string            `json:"parentRouteName,omitempty"`
	AccessRules      []AccessRule      `json:"accessRules,omitempty"`
	Page             *PageDef          `json:"page,omitempty"`
	Workflow         *WorkflowDef      `json:"workflow,omitempty"`
	TransactionRules []TransactionRule `json:"transactionRules,omitempty"`
	Version          string            `json:"version"`
	Name             string            `json:"name"`
	Domain           string            `json:"domain"`
	Title            string            `json:"title"`
	Description      string            `json:"description"`
	API              string            `json:"api"`
	Permission       string            `json:"permission"`
	IDType           string            `json:"idType"`
	DataScope        DataScopeDef      `json:"dataScope,omitempty"`
	Requirement      string            `json:"requirement,omitempty"`
	Enums            []EnumDef         `json:"enums,omitempty"`
	Fields           []FieldDef        `json:"fields"`
	Actions          []ActionDef       `json:"actions,omitempty"`
	Scenarios        []ScenarioDef     `json:"scenarios"`
}

// DataScopeDef 声明数据归属维度，供后端行级范围过滤与审批归属判断使用。
type DataScopeDef struct {
	OwnerField string `json:"ownerField,omitempty"`
	DeptField  string `json:"deptField,omitempty"`
	Rule       string `json:"rule,omitempty"`
}

// EnumDef 是具名枚举定义；存储值与展示属性分离，成员稳定标识不随中文名称变化。
type EnumDef struct {
	Name        string       `json:"name"`
	StorageType string       `json:"storageType"`
	Description string       `json:"description"`
	Field       string       `json:"field,omitempty"`
	Members     []EnumMember `json:"members"`
}

// EnumMember 的稳定标识为 Key，Value 是数据库存储值；停用成员只影响可选范围，不改写历史值。
type EnumMember struct {
	Parent      interface{} `json:"parent,omitempty"`
	Key         string      `json:"key"`
	Value       interface{} `json:"value"`
	Label       string      `json:"label"`
	Description string      `json:"description,omitempty"`
	Tone        string      `json:"tone,omitempty"`
	Sort        int         `json:"sort,omitempty"`
	Disabled    bool        `json:"disabled,omitempty"`
}

// FieldDef 在生成器字段基础上补充枚举引用、修改策略、敏感性与业务类型。
type FieldDef struct {
	Widget       string      `json:"widget,omitempty"`
	QueryType    string      `json:"queryType,omitempty"`
	Name         string      `json:"name"`
	Label        string      `json:"label"`
	Type         string      `json:"type"`
	Enum         string      `json:"enum,omitempty"`
	BusinessType string      `json:"businessType,omitempty"`
	Required     bool        `json:"required,omitempty"`
	Search       bool        `json:"search,omitempty"`
	ReadOnly     bool        `json:"readOnly,omitempty"`
	MaxLength    int         `json:"maxLength,omitempty"`
	Default      interface{} `json:"default,omitempty"`
	Sensitive    bool        `json:"sensitive,omitempty"`
	Unique       bool        `json:"unique,omitempty"`
	ModifyPolicy string      `json:"modifyPolicy,omitempty"`
	Description  string      `json:"description,omitempty"`
}

// ActionDef 表达「谁在什么源状态下，通过什么条件执行什么动作，进入什么目标状态」。
// 关键状态只能通过动作接口变更，普通编辑不能绕过。
type ActionDef struct {
	Outcomes     []StateOutcome `json:"outcomes,omitempty"`
	Reopens      bool           `json:"reopens,omitempty"`
	Name         string         `json:"name"`
	Label        string         `json:"label"`
	From         []string       `json:"from"`
	To           string         `json:"to,omitempty"`
	StateEnum    string         `json:"stateEnum"`
	Permission   string         `json:"permission"`
	Guard        string         `json:"guard,omitempty"`
	Scope        string         `json:"scope,omitempty"`
	Idempotent   bool           `json:"idempotent,omitempty"`
	SideEffects  string         `json:"sideEffects,omitempty"`
	Failure      string         `json:"failure,omitempty"`
	Transactions bool           `json:"transactions,omitempty"`
}

// ScenarioDef 是验收场景；每条场景有可观察结果并关联对应规则。
type ScenarioDef struct {
	Concurrent *ConcurrentCase `json:"concurrent,omitempty"`
	Name       string          `json:"name"`
	Kind       string          `json:"kind"` // success / failure
	Rule       string          `json:"rule,omitempty"`
	Expect     string          `json:"expect"`
}

var (
	namePattern       = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[-_][a-z0-9]+)*$`)
	fieldPattern      = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)
	apiPattern        = regexp.MustCompile(`^/[a-zA-Z0-9_-]+(?:/[a-zA-Z0-9_-]+)*$`)
	permissionPattern = regexp.MustCompile(`^[a-z][a-z0-9:_-]*$`)
	memberPattern     = regexp.MustCompile(`^[A-Z][a-zA-Z0-9]*$`)
	validTones        = map[string]bool{"": true, "primary": true, "success": true, "warning": true, "danger": true, "info": true}
	validPolicies     = map[string]bool{"": true, "editable": true, "readonly": true, "backend": true, "action": true}
	validTypes        = map[string]bool{"string": true, "number": true, "boolean": true, "enum": true}
)

func utf16Length(value string) int { return len(utf16.Encode([]rune(value))) }

// Load 严格解析契约：拒绝未知字段与尾随内容，数字保持 json.Number 以便精确校验。
func Load(path string) (*Contract, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取契约：%w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	var c Contract
	if err := decoder.Decode(&c); err != nil {
		return nil, fmt.Errorf("解析契约：%w", err)
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("契约只能包含一个 JSON 对象")
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// Decode 从已读取的字节解析并校验，供冻结快照比对使用。
func Decode(data []byte) (*Contract, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	var c Contract
	if err := decoder.Decode(&c); err != nil {
		return nil, fmt.Errorf("解析契约快照：%w", err)
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// Validate 执行契约一致性检查：类型、默认值、引用唯一性、状态流转与验收覆盖。
func (c *Contract) Validate() error {
	if strings.TrimSpace(c.Version) == "" {
		return fmt.Errorf("契约缺少版本号")
	}
	if !namePattern.MatchString(c.Name) {
		return fmt.Errorf("领域名称 %q 非法，需小写英文、数字及中间连字符或下划线", c.Name)
	}
	if c.Domain != "business" && c.Domain != "system" {
		return fmt.Errorf("domain 只支持 business 或 system")
	}
	if strings.TrimSpace(c.Title) == "" || !apiPattern.MatchString(c.API) || !permissionPattern.MatchString(c.Permission) {
		return fmt.Errorf("必须提供标题、以 / 开头的静态 API 路径和合法权限前缀")
	}
	if c.IDType != "number" && c.IDType != "string" {
		return fmt.Errorf("idType 只支持 number 或 string")
	}
	if len(c.Actions) == 0 && len(c.TransactionRules) == 0 {
		if err := c.validateCRUDScope(); err != nil {
			return err
		}
	}
	if err := c.Page.ValidateParentRoute(c.ParentRouteName, c.Name); err != nil {
		return err
	}
	if err := c.Page.Validate(c.Name); err != nil {
		return err
	}
	if len(c.Fields) == 0 {
		return fmt.Errorf("至少需要一个业务字段")
	}
	if len(c.Scenarios) == 0 {
		return fmt.Errorf("至少需要一个验收场景")
	}
	if err := c.validateEnums(); err != nil {
		return err
	}
	if err := c.validateFields(); err != nil {
		return err
	}
	if err := c.validateActions(); err != nil {
		return err
	}
	if err := c.validateWorkflow(); err != nil {
		return err
	}
	if err := c.validateScenarios(); err != nil {
		return err
	}
	return c.validateAccessRules()
}

func (c *Contract) validateEnums() error {
	names := map[string]bool{}
	for i := range c.Enums {
		e := &c.Enums[i]
		if !token.IsIdentifier(e.Name) || !memberPattern.MatchString(e.Name) || names[e.Name] {
			return fmt.Errorf("枚举 %q 名称非法或重复，需大写开头的 Go 标识符", e.Name)
		}
		names[e.Name] = true
		if e.StorageType != "string" && e.StorageType != "number" {
			return fmt.Errorf("枚举 %s 的 storageType 只支持 string 或 number", e.Name)
		}
		if strings.TrimSpace(e.Description) == "" || len(e.Members) == 0 {
			return fmt.Errorf("枚举 %s 缺少中文说明或成员", e.Name)
		}
		keys, values := map[string]bool{}, map[string]bool{}
		for _, m := range e.Members {
			if !token.IsIdentifier(m.Key) || !memberPattern.MatchString(m.Key) || keys[m.Key] {
				return fmt.Errorf("枚举 %s 成员标识 %q 非法或重复", e.Name, m.Key)
			}
			keys[m.Key] = true
			if strings.TrimSpace(m.Label) == "" {
				return fmt.Errorf("枚举 %s 成员 %s 缺少中文名称", e.Name, m.Key)
			}
			if !acceptsEnumValue(e.StorageType, m.Value) {
				return fmt.Errorf("枚举 %s 成员 %s 的存储值与 storageType 不匹配", e.Name, m.Key)
			}
			valueKey := canonicalValue(m.Value)
			if values[valueKey] {
				return fmt.Errorf("枚举 %s 的存储值 %s 重复", e.Name, valueKey)
			}
			values[valueKey] = true
			if !validTones[m.Tone] {
				return fmt.Errorf("枚举 %s 成员 %s 的语义色调 %q 无效", e.Name, m.Key, m.Tone)
			}
		}
	}
	return nil
}

func (c *Contract) validateFields() error {
	enums := c.EnumMap()
	names := map[string]bool{"id": true, "constructor": true, "prototype": true}
	goNames := map[string]bool{"ID": true, "Id": true, "CreatedAt": true, "UpdatedAt": true, "DeletedAt": true, "TableName": true, "Validate": true, "ApplyDefaults": true}
	editable := 0
	for i := range c.Fields {
		f := &c.Fields[i]
		goName := upperFirst(f.Name)
		if !fieldPattern.MatchString(f.Name) || names[f.Name] || goNames[goName] {
			return fmt.Errorf("字段名 %q 非法、重复或与系统字段冲突", f.Name)
		}
		if f.Search && (f.Name == "page" || f.Name == "pageSize" || f.Name == "selectedId") {
			return fmt.Errorf("查询字段 %s 与分页或导出参数冲突", f.Name)
		}
		names[f.Name], goNames[goName] = true, true
		if strings.TrimSpace(f.Label) == "" {
			return fmt.Errorf("字段 %s 缺少标签", f.Name)
		}
		if !validTypes[f.Type] {
			return fmt.Errorf("字段 %s 不支持类型 %q", f.Name, f.Type)
		}
		if !validPolicies[f.ModifyPolicy] {
			return fmt.Errorf("字段 %s 的修改策略 %q 无效", f.Name, f.ModifyPolicy)
		}
		if f.MaxLength < 0 || (f.MaxLength > 0 && f.EffectiveType(enums) != "string") {
			return fmt.Errorf("字段 %s 的 maxLength 仅支持非负字符串长度", f.Name)
		}
		if f.Type == "enum" {
			e, ok := enums[f.Enum]
			if !ok {
				return fmt.Errorf("字段 %s 引用了不存在的枚举 %q", f.Name, f.Enum)
			}
			if e.StorageType == "string" && f.MaxLength == 0 {
				f.MaxLength = 64
			}
		} else if f.Enum != "" {
			return fmt.Errorf("字段 %s 只有 enum 类型才能引用枚举", f.Name)
		}
		if f.QueryType == "between" {
			if names[f.Name+"Start"] || names[f.Name+"End"] {
				return fmt.Errorf("字段 %s 的区间参数与已有字段冲突", f.Name)
			}
			goNames[goName+"Start"], goNames[goName+"End"] = true, true
		}
		var options []SchemaOption
		if f.Type == "enum" {
			for _, member := range enums[f.Enum].Members {
				options = append(options, SchemaOption{Label: member.Label, Value: member.Value, Parent: member.Parent, Disabled: member.Disabled})
			}
		}
		if err := c.validateFieldDefault(f, enums); err != nil {
			return err
		}
		if err := ValidateControl(f.Name, f.EffectiveType(enums), f.Widget, f.QueryType, f.Search, f.MaxLength, f.Default, options); err != nil {
			return err
		}
		if f.Sensitive && f.Search {
			return fmt.Errorf("敏感字段 %s 不能作为查询条件", f.Name)
		}
		if !f.ReadOnly {
			editable++
		}
	}
	if editable == 0 {
		return fmt.Errorf("至少需要一个可编辑字段")
	}
	return nil
}

func (c *Contract) validateFieldDefault(f *FieldDef, enums map[string]*EnumDef) error {
	if f.Default == nil {
		if f.Type == "enum" {
			e := enums[f.Enum]
			if f.Required && !f.ReadOnly && f.Widget != "checkbox" {
				return fmt.Errorf("枚举字段 %s 必填但缺少默认值，请显式声明初始状态", f.Name)
			}
			_ = e
		}
		return nil
	}
	if f.Type == "enum" {
		e := enums[f.Enum]
		if f.Widget != "checkbox" && !e.HasValue(f.Default) {
			return fmt.Errorf("字段 %s 的默认值不在枚举 %s 的成员中", f.Name, f.Enum)
		}
		return nil
	}
	if !acceptsValue(f.Type, f.Default) {
		return fmt.Errorf("字段 %s 的默认值类型不匹配", f.Name)
	}
	if s, ok := f.Default.(string); ok {
		if (f.Required && strings.TrimSpace(s) == "") || (f.MaxLength > 0 && utf16Length(s) > f.MaxLength) {
			return fmt.Errorf("字段 %s 的默认值不符合必填或长度规则", f.Name)
		}
	}
	return nil
}

func (c *Contract) validateActions() error {
	if len(c.Actions) == 0 {
		return nil // 普通 CRUD 可标记状态流转为「不适用」
	}
	enums := c.EnumMap()
	names := map[string]bool{}
	for _, a := range c.Actions {
		if !namePattern.MatchString(a.Name) || names[a.Name] {
			return fmt.Errorf("动作 %q 名称非法或重复", a.Name)
		}
		names[a.Name] = true
		if strings.TrimSpace(a.Label) == "" || !permissionPattern.MatchString(a.Permission) {
			return fmt.Errorf("动作 %s 缺少中文名称或合法权限码", a.Name)
		}
		e, ok := enums[a.StateEnum]
		if !ok {
			return fmt.Errorf("动作 %s 引用了不存在的状态枚举 %q", a.Name, a.StateEnum)
		}
		if len(a.From) == 0 {
			return fmt.Errorf("动作 %s 缺少源状态", a.Name)
		}
		for _, from := range a.From {
			if !e.HasKey(from) {
				return fmt.Errorf("动作 %s 的源状态 %q 不在枚举 %s 中", a.Name, from, a.StateEnum)
			}
		}
		if len(a.Outcomes) > 0 {
			if a.To != "" || len(a.Outcomes) < 2 {
				return fmt.Errorf("动作 %s 的条件分支至少两条，不能同时指定固定目标 to", a.Name)
			}
			if err := validateOutcomes(a.Name, e, a.Outcomes); err != nil {
				return err
			}
		} else if !e.HasKey(a.To) {
			return fmt.Errorf("动作 %s 的目标状态 %q 不在枚举 %s 中", a.Name, a.To, a.StateEnum)
		}
		for _, from := range a.From {
			if slices.Contains(a.Targets(), from) {
				return fmt.Errorf("动作 %s 的源状态与目标状态相同", a.Name)
			}
		}
		if strings.TrimSpace(a.Guard) == "" {
			return fmt.Errorf("动作 %s 缺少前置条件说明", a.Name)
		}
		if !a.Transactions {
			return fmt.Errorf("动作 %s 必须声明事务与条件更新策略（transactions）", a.Name)
		}
	}
	return nil
}

func (c *Contract) validateScenarios() error {
	hasSuccess, hasFailure := false, false
	names := map[string]bool{}
	for _, s := range c.Scenarios {
		if strings.TrimSpace(s.Name) == "" || names[s.Name] {
			return fmt.Errorf("验收场景名称为空或重复")
		}
		names[s.Name] = true
		if strings.TrimSpace(s.Expect) == "" {
			return fmt.Errorf("验收场景 %s 缺少可观察结果", s.Name)
		}
		if s.Concurrent != nil && s.Kind != "concurrency" {
			return fmt.Errorf("场景 %s 的 concurrent 只能用于 concurrency", s.Name)
		}
		switch s.Kind {
		case "concurrency":
			if err := c.validateConcurrentCase(s); err != nil {
				return err
			}
		case "success":
			hasSuccess = true
		case "failure":
			hasFailure = true
		default:
			return fmt.Errorf("验收场景 %s 的 kind 只支持 success、failure 或 concurrency", s.Name)
		}
	}
	if !hasSuccess {
		return fmt.Errorf("至少需要一条核心成功路径")
	}
	if len(c.Actions) > 0 && !hasFailure {
		return fmt.Errorf("存在状态动作时必须包含失败路径（越权、非法状态或重复操作）")
	}
	return nil
}

// EnumMap 返回名称到枚举定义的索引。
func (c *Contract) EnumMap() map[string]*EnumDef {
	result := make(map[string]*EnumDef, len(c.Enums))
	for i := range c.Enums {
		result[c.Enums[i].Name] = &c.Enums[i]
	}
	return result
}

// StateEnum 返回承载流程状态的枚举；不存在时返回 nil。
func (c *Contract) StateEnum() *EnumDef {
	for _, a := range c.Actions {
		if e, ok := c.EnumMap()[a.StateEnum]; ok {
			return e
		}
	}
	for i := range c.Enums {
		for j := range c.Fields {
			if c.Fields[j].Enum == c.Enums[i].Name && c.Fields[j].ModifyPolicy == "action" {
				return &c.Enums[i]
			}
		}
	}
	return nil
}

// EffectiveType 返回字段的实际存储类型，enum 字段按枚举的 storageType 解析。
func (f FieldDef) EffectiveType(enums map[string]*EnumDef) string {
	if f.Type == "enum" {
		if e, ok := enums[f.Enum]; ok {
			return e.StorageType
		}
	}
	return f.Type
}

// HasValue 判断存储值是否属于该枚举成员。
func (e *EnumDef) HasValue(value interface{}) bool {
	for i := range e.Members {
		if canonicalValue(e.Members[i].Value) == canonicalValue(value) {
			return true
		}
	}
	return false
}

// MemberByKey 按稳定标识查找成员。
func (e *EnumDef) MemberByKey(key string) (EnumMember, bool) {
	for _, m := range e.Members {
		if m.Key == key {
			return m, true
		}
	}
	return EnumMember{}, false
}

// HasKey 判断稳定标识是否属于该枚举。
func (e *EnumDef) HasKey(key string) bool { _, ok := e.MemberByKey(key); return ok }

// MemberByValue 按存储值查找成员，用于未知值诊断与回显。
func (e *EnumDef) MemberByValue(value interface{}) (EnumMember, bool) {
	for _, m := range e.Members {
		if canonicalValue(m.Value) == canonicalValue(value) {
			return m, true
		}
	}
	return EnumMember{}, false
}

func acceptsEnumValue(storageType string, value interface{}) bool {
	return acceptsValue(storageType, value)
}

func acceptsValue(kind string, value interface{}) bool {
	switch kind {
	case "string":
		_, ok := value.(string)
		return ok
	case "number":
		number, ok := value.(json.Number)
		if !ok {
			return false
		}
		v, err := number.Float64()
		return err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) &&
			(math.Trunc(v) != v || math.Abs(v) <= 9007199254740991)
	case "boolean":
		_, ok := value.(bool)
		return ok
	default:
		return false
	}
}

// canonicalValue 统一数字与字符串的表示，避免 1 与 1.0 被误判为不同值。
func canonicalValue(value interface{}) string {
	if number, ok := value.(json.Number); ok {
		if v, err := number.Float64(); err == nil {
			return fmt.Sprintf("n:%g", v)
		}
		return "n:" + number.String()
	}
	data, _ := json.Marshal(value)
	return string(data)
}

func upperFirst(value string) string {
	if value == "" {
		return ""
	}
	return strings.ToUpper(value[:1]) + value[1:]
}
