package create

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/token"
	"io"
	"math"
	"os"
	"regexp"
	"strings"
	"unicode/utf16"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
	"github.com/duke-git/lancet/v2/strutil"
)

// Spec 是当前开发期生成契约，不替代后续字典后台与枚举发布模型。
type Spec struct {
	ParentRouteName string                 `json:"parentRouteName,omitempty"`
	DataScope       *contract.DataScopeDef `json:"dataScope,omitempty"`
	Page            *contract.PageDef      `json:"page,omitempty"`
	Name            string                 `json:"name"`
	Domain          string                 `json:"domain"`
	Title           string                 `json:"title"`
	API             string                 `json:"api"`
	Permission      string                 `json:"permission"`
	IDType          string                 `json:"idType"`
	Fields          []Field                `json:"fields"`
}

type Field struct {
	noActive    bool
	Widget      string      `json:"widget,omitempty"`
	QueryType   string      `json:"queryType,omitempty"`
	Sensitive   bool        `json:"sensitive,omitempty"`
	Description string      `json:"description,omitempty"`
	Name        string      `json:"name"`
	Label       string      `json:"label"`
	Type        string      `json:"type"`
	Required    bool        `json:"required"`
	Search      bool        `json:"search"`
	ReadOnly    bool        `json:"readOnly"`
	MaxLength   int         `json:"maxLength"`
	Default     interface{} `json:"default"`
	Options     []Option    `json:"options"`
}

type Option = contract.SchemaOption

type templateData struct {
	Spec
	Module string
}

func (data templateData) MenuSeedMetadata() map[string]string {
	page := data.MenuPage()
	result := map[string]string{"domain": data.Domain, "name": data.Name, "title": data.Title, "routeName": page.RouteName, "permission": data.Permission}
	result["parentRouteName"] = data.MenuParent()
	if data.Page != nil {
		result["path"], result["component"] = page.Path, page.Component
	}
	return result
}

func (s Spec) validateScope() error {
	if s.DataScope == nil {
		return nil
	}
	fields := make([]string, 0, len(s.Fields))
	for _, field := range s.Fields {
		fields = append(fields, field.Name)
	}
	return s.DataScope.ValidateCRUD(fields)
}

func (s Spec) MenuParent() string {
	if s.ParentRouteName != "" {
		return s.ParentRouteName
	}
	if s.Domain == "system" {
		return "SystemTools"
	}
	return "BusinessWorkspace"
}

func (s Spec) MenuPage() contract.PageDef {
	return s.Page.MenuPage(s.Name)
}

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[-_][a-z0-9]+)*$`)
var fieldPattern = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)
var apiPattern = regexp.MustCompile(`^/[a-zA-Z0-9_-]+(?:/[a-zA-Z0-9_-]+)*$`)
var permissionPattern = regexp.MustCompile(`^[a-z][a-z0-9:_-]*$`)

// stringLength 与前端字符串校验统一按 UTF-16 代码单元计数。
func stringLength(value string) int { return len(utf16.Encode([]rune(value))) }

func loadSpec(name, path string) (Spec, error) {
	if path == "" {
		return decodeSpec(name, nil)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Spec{}, fmt.Errorf("读取字段定义：%w", err)
	}
	return decodeSpec(name, data)
}

// decodeSpec 供单模块、批量清单与本地可视化配置共用。
func decodeSpec(name string, data []byte) (Spec, error) {
	spec := Spec{Name: name, Domain: "business", Title: name, API: "/api/" + name, Permission: "business:" + name, IDType: "number"}
	if !namePattern.MatchString(name) {
		return spec, fmt.Errorf("名称 %q 必须使用小写英文、数字及中间的连字符或下划线", name)
	}
	if data == nil {
		spec.Fields = []Field{{Name: "name", Label: "名称", Type: "string", Required: true, Search: true, MaxLength: 128}}
	} else {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		decoder.UseNumber()
		if err := decoder.Decode(&spec); err != nil {
			return spec, fmt.Errorf("解析字段定义：%w", err)
		}
		var extra interface{}
		if err := decoder.Decode(&extra); err != io.EOF {
			return spec, fmt.Errorf("字段定义只能包含一个 JSON 对象")
		}
	}
	if spec.Name != name {
		return spec, fmt.Errorf("字段定义名称 %q 与命令名称 %q 不一致", spec.Name, name)
	}
	if spec.Domain != "system" && spec.Domain != "business" {
		return spec, fmt.Errorf("domain 只支持 system 或 business")
	}
	if strings.TrimSpace(spec.Title) == "" || !apiPattern.MatchString(spec.API) || !permissionPattern.MatchString(spec.Permission) {
		return spec, fmt.Errorf("必须提供标题、以 / 开头的静态 API 路径和合法权限前缀")
	}
	if err := spec.Page.ValidateParentRoute(spec.MenuParent(), name); err != nil {
		return spec, err
	}
	if err := spec.Page.Validate(name); err != nil {
		return spec, err
	}
	if spec.IDType != "number" && spec.IDType != "string" {
		return spec, fmt.Errorf("idType 只支持 number 或 string")
	}
	if len(spec.Fields) == 0 {
		return spec, fmt.Errorf("至少需要一个业务字段")
	}
	names, goNames := map[string]bool{"id": true, "constructor": true, "prototype": true}, map[string]bool{"ID": true, "Id": true, "CreatedAt": true, "UpdatedAt": true, "DeletedAt": true, "TableName": true, "Validate": true, "ApplyDefaults": true}
	editable := 0
	for i := range spec.Fields {
		field := &spec.Fields[i]
		goName := field.GoName()
		if !fieldPattern.MatchString(field.Name) || names[field.Name] || goNames[goName] || !token.IsIdentifier(goName) {
			return spec, fmt.Errorf("字段名 %q 非法、重复或与系统字段冲突", field.Name)
		}
		if field.Search && (field.Name == "page" || field.Name == "pageSize" || field.Name == "selectedId") {
			return spec, fmt.Errorf("查询字段 %s 与分页或导出参数冲突", field.Name)
		}
		names[field.Name], goNames[goName] = true, true
		if strings.TrimSpace(field.Label) == "" {
			return spec, fmt.Errorf("字段 %s 缺少标签", field.Name)
		}
		switch field.Type {
		case "string", "number", "boolean":
		default:
			return spec, fmt.Errorf("字段 %s 不支持类型 %q，目前支持 string/number/boolean", field.Name, field.Type)
		}
		if field.MaxLength < 0 || (field.MaxLength > 0 && field.Type != "string") {
			return spec, fmt.Errorf("字段 %s 的 maxLength 仅支持非负字符串长度", field.Name)
		}
		values := map[string]bool{}
		for _, option := range field.Options {
			key := jsonValue(option.Value)
			if strings.TrimSpace(option.Label) == "" || !field.accepts(option.Value) || values[key] {
				return spec, fmt.Errorf("字段 %s 的选项标签、类型或值唯一性无效", field.Name)
			}
			values[key] = true
			if value, ok := option.Value.(string); ok {
				if (field.Required && (value == "" || strings.TrimSpace(value) != value)) || (field.MaxLength > 0 && stringLength(value) > field.MaxLength) {
					return spec, fmt.Errorf("字段 %s 的选项不符合必填或长度规则", field.Name)
				}
			}
		}
		if err := contract.ValidateControl(field.Name, field.Type, field.Widget, field.QueryType, field.Search, field.MaxLength, field.Default, field.Options); err != nil {
			return spec, err
		}
		if field.Sensitive && field.Search {
			return spec, fmt.Errorf("敏感字段 %s 不能作为查询条件", field.Name)
		}
		if field.QueryType == "between" {
			goNames[goName+"Start"], goNames[goName+"End"] = true, true
			if names[field.Name+"Start"] || names[field.Name+"End"] {
				return spec, fmt.Errorf("查询字段 %s 的区间参数与已有字段冲突", field.Name)
			}
		}
		if field.Default != nil {
			if !field.accepts(field.Default) || (len(values) > 0 && field.Widget != "checkbox" && !values[jsonValue(field.Default)]) {
				return spec, fmt.Errorf("字段 %s 的默认值不符合字段类型或选项", field.Name)
			}
			if value, ok := field.Default.(string); ok && ((field.Required && strings.TrimSpace(value) == "") || (field.MaxLength > 0 && stringLength(value) > field.MaxLength)) {
				return spec, fmt.Errorf("字段 %s 默认值不符合必填或最大长度规则", field.Name)
			}
		}
		if !field.ReadOnly {
			editable++
		}
	}
	if editable == 0 {
		return spec, fmt.Errorf("至少需要一个可编辑字段")
	}
	return spec, spec.validateScope()
}

func (s Spec) StructName() string { return strutil.UpperFirst(strutil.CamelCase(s.Name)) }
func (s Spec) LowerName() string  { return strutil.LowerFirst(s.StructName()) }
func (s Spec) SnakeName() string  { return strutil.SnakeCase(s.StructName()) }
func (s Spec) IDGoType() string {
	if s.IDType == "string" {
		return "string"
	}
	return "uint64"
}
func (s Spec) UsesNumberValidation() bool {
	for _, f := range s.Fields {
		if f.Type == "number" && (!f.ReadOnly || f.Search) {
			return true
		}
	}
	return false
}
func (s Spec) UsesStringValidation() bool {
	if s.IDType == "string" {
		return true
	}
	for _, f := range s.Fields {
		if f.Type != "string" || !f.usesFieldValidation() {
			continue
		}
		if f.Required || (f.Widget == "checkbox" && (f.Search || !f.Writable().NoActive())) {
			return true
		}
	}
	return false
}
func (s Spec) UsesAttachment() bool {
	for _, f := range s.Fields {
		if (f.Widget == "file" || f.Widget == "image") && (!f.ReadOnly || f.Search) {
			return true
		}
	}
	return false
}

// Writable 只限制提交值，查询和详情仍可匹配停用的历史选项。
func (f Field) Writable() Field {
	var active []Option
	for _, option := range f.Options {
		if !option.Disabled {
			active = append(active, option)
		}
	}
	if len(f.Options) != 0 {
		f.Options = active
		f.noActive = len(active) == 0
	}
	return f
}

func (f Field) NoActive() bool { return f.noActive }

// 只读的日期区间单独验证两个边界，不会生成单字段的长度和必填校验。
func (f Field) usesFieldValidation() bool {
	return !f.ReadOnly || (f.Search && f.Operator() != "between")
}

func (s Spec) UsesStringLength() bool {
	for _, f := range s.Fields {
		if f.MaxLength > 0 && f.usesFieldValidation() {
			return true
		}
	}
	return false
}
func (s Spec) UsesSubstringSearch() bool {
	for _, f := range s.SearchFields() {
		if f.Operator() == "like" {
			return true
		}
	}
	return false
}
func (s Spec) EditableFields() []Field {
	fields := []Field{}
	for _, field := range s.Fields {
		if !field.ReadOnly {
			fields = append(fields, field)
		}
	}
	return fields
}
func (s Spec) SearchFields() []Field {
	fields := []Field{}
	for _, field := range s.Fields {
		if field.Search {
			fields = append(fields, field)
		}
	}
	return fields
}
func (f Field) Comment() string {
	label := strings.Join(strings.Fields(f.Label), " ")
	if description := strings.Join(strings.Fields(f.Description), " "); description != "" && label != description {
		return label + "：" + description
	}
	return label
}

func (f Field) GoName() string     { return strutil.UpperFirst(f.Name) }
func (f Field) ColumnName() string { return strutil.SnakeCase(f.GoName()) }
func (f Field) HasDefault() bool   { return f.Default != nil }

// StorageTags 让长字符串的查询索引只取前缀，字段本身仍保存完整内容。
func (f Field) StorageTags() string {
	size := f.MaxLength
	index := ""
	if f.Search {
		index = ";index"
		if f.Type == "string" && (size == 0 || size > 191) {
			// MySQL 为 utf8mb4 留足索引空间；PostgreSQL 和 SQLite 忽略索引前缀长度。
			index = ";index:,length:191"
			if size == 0 {
				// 明确使用长文本，避免 MySQL 驱动把无长度限制的索引列缩为 varchar(191)。
				size = -1
			}
		}
	}
	if size != 0 {
		return fmt.Sprintf(";size:%d%s", size, index)
	}
	return index
}

func (f Field) GoType() string {
	switch f.Type {
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	default:
		return "string"
	}
}
func (f Field) Operator() string {
	if f.QueryType != "" {
		return f.QueryType
	}
	if f.Type == "string" && len(f.Options) == 0 && (f.Widget == "" || f.Widget == "input" || f.Widget == "textarea" || f.Widget == "editor") {
		return "like"
	}
	return "eq"
}

func (f Field) DateLayout() string {
	switch f.Widget {
	case "date":
		return "2006-01-02"
	case "datetime":
		return "2006-01-02 15:04:05"
	}
	return ""
}

func (f Field) Component() string {
	switch f.Widget {
	case "textarea", "input":
		return "Input"
	case "radio":
		return "RadioGroup"
	case "checkbox":
		return "BusinessCheckbox"
	case "date", "datetime":
		return "DatePicker"
	case "image", "file":
		return "BusinessAttachment"
	case "editor":
		return "BusinessEditor"
	case "tree":
		return "TreeSelect"
	}
	if len(f.Options) > 0 || f.Type == "boolean" {
		return "Select"
	}
	if f.Type == "number" {
		return "InputNumber"
	}
	return "Input"
}
func (f Field) Choices() []Option {
	if len(f.Options) > 0 {
		return f.Options
	}
	if f.Type == "boolean" {
		return []Option{{Label: "是", Value: true}, {Label: "否", Value: false}}
	}
	return nil
}
func (f Field) DefaultJSON() string {
	if f.Default != nil {
		return jsonValue(f.Default)
	}
	if len(f.Options) > 0 {
		return "undefined"
	}
	switch f.Type {
	case "string":
		return `""`
	case "boolean":
		return "false"
	default:
		return "undefined"
	}
}
func (f Field) accepts(value interface{}) bool {
	switch f.Type {
	case "string":
		_, ok := value.(string)
		return ok
	case "number":
		number, ok := value.(json.Number)
		if !ok {
			return false
		}
		value, err := number.Float64()
		return err == nil && !math.IsNaN(value) && !math.IsInf(value, 0) && (math.Trunc(value) != value || math.Abs(value) <= 9007199254740991)
	case "boolean":
		_, ok := value.(bool)
		return ok
	default:
		return false
	}
}
func jsonValue(value interface{}) string {
	if number, ok := value.(json.Number); ok {
		value, _ = number.Float64()
	}
	data, _ := json.Marshal(value)
	return string(data)
}

// sqlQuote 生成 PostgreSQL 单引号字符串字面量，标题等用户输入可能含单引号。
func sqlQuote(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }
