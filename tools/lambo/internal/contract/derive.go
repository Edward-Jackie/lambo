package contract

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

// Schema 是 Domain 契约的生成投影：只表达代码类型、字段配置、枚举引用与生成目标，
// 不自行发明业务规则。它与契约版本互相引用，供生成器与 Codemap 消费。
type Schema struct {
	ParentRouteName      string            `json:"parentRouteName,omitempty"`
	AccessRules          []AccessRule      `json:"accessRules,omitempty"`
	Page                 *PageDef          `json:"page,omitempty"`
	Workflow             *WorkflowDef      `json:"workflow,omitempty"`
	TransactionRules     []TransactionRule `json:"transactionRules,omitempty"`
	ConcurrencyScenarios []ScenarioDef     `json:"concurrencyScenarios,omitempty"`
	ContractVersion      string            `json:"contractVersion"`
	ContractHash         string            `json:"contractHash"`
	Name                 string            `json:"name"`
	Domain               string            `json:"domain"`
	Title                string            `json:"title"`
	API                  string            `json:"api"`
	Permission           string            `json:"permission"`
	IDType               string            `json:"idType"`
	BaseFields           []BaseField       `json:"baseFields,omitempty"`
	Fields               []SchemaField     `json:"fields"`
	Enums                []SchemaEnum      `json:"enums"`
	Actions              []ActionDef       `json:"actions"`
	DataScope            DataScopeDef      `json:"dataScope"`
	Gaps                 []Gap             `json:"gaps"`
	Targets              []string          `json:"targets"`
}

// SchemaField 是生成器可直接消费的字段定义。
type SchemaField struct {
	Widget       string         `json:"widget,omitempty"`
	QueryType    string         `json:"queryType,omitempty"`
	Name         string         `json:"name"`
	Label        string         `json:"label"`
	Type         string         `json:"type"`
	GoType       string         `json:"goType"`
	Enum         string         `json:"enum,omitempty"`
	Required     bool           `json:"required"`
	Search       bool           `json:"search"`
	ReadOnly     bool           `json:"readOnly"`
	MaxLength    int            `json:"maxLength,omitempty"`
	Default      interface{}    `json:"default,omitempty"`
	Options      []SchemaOption `json:"options,omitempty"`
	ModifyPolicy string         `json:"modifyPolicy"`
	Sensitive    bool           `json:"sensitive"`
	Unique       bool           `json:"unique"`
	Description  string         `json:"description,omitempty"`
}

// SchemaOption 由枚举成员派生，选项、筛选与回显复用同一份定义。
type SchemaOption struct {
	Parent   interface{} `json:"parent,omitempty"`
	Label    string      `json:"label"`
	Value    interface{} `json:"value"`
	Disabled bool        `json:"disabled,omitempty"`
}

// SchemaEnum 是具名枚举的生成投影。
type SchemaEnum struct {
	Name        string       `json:"name"`
	StorageType string       `json:"storageType"`
	Description string       `json:"description"`
	Members     []EnumMember `json:"members"`
}

// Hash 计算契约内容的稳定摘要，用于冻结快照与生成记录比对。
func (c *Contract) Hash() string {
	// 先规范化为契约 JSON，避免字段顺序影响摘要。
	data, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Derive 把冻结的契约投影为 Schema。只读与动作专属字段不会进入可编辑提交体。
func (c *Contract) Derive() Schema {
	enums := c.EnumMap()
	schema := Schema{
		ParentRouteName: c.ParentRouteName,
		AccessRules:     c.AccessRules,
		Page:            c.Page,
		Workflow:        c.Workflow, TransactionRules: c.TransactionRules, ConcurrencyScenarios: c.ConcurrencyScenarios(),
		ContractVersion: c.Version,
		ContractHash:    c.Hash(),
		Name:            c.Name,
		Domain:          c.Domain,
		Title:           c.Title,
		API:             c.API,
		Permission:      c.Permission,
		IDType:          c.IDType,
		Actions:         append([]ActionDef(nil), c.Actions...),
		DataScope:       c.DataScope,
		Gaps:            c.Gaps(),
		Targets: []string{
			"backend/internal/" + c.Domain + "/model/" + snake(c.Name) + ".go",
			"backend/internal/" + c.Domain + "/repository/" + snake(c.Name) + ".go",
			"backend/internal/" + c.Domain + "/service/" + snake(c.Name) + ".go",
			"backend/internal/" + c.Domain + "/handler/" + snake(c.Name) + ".go",
			"backend/internal/" + c.Domain + "/seed/" + snake(c.Name) + ".sql",
			"backend/internal/" + c.Domain + "/enum/" + snake(c.Name) + "_enum.go",
			"frontend/apps/web-ele/src/api/business/" + c.Name + ".ts",
		},
	}
	if c.Design != nil {
		schema.BaseFields = c.BaseFields()
	}
	advanced := len(c.TransactionRules) > 0 || c.Workflow != nil || c.HasConditionalActions()
	if advanced {
		// 涉及跨记录事务时不发布通用写接口，只列出本次能够真正生成的文件。
		model := "backend/internal/" + c.Domain + "/model/" + snake(c.Name)
		schema.Targets = []string{model + "_contract.go"}
		if len(c.Enums) > 0 {
			schema.Targets = append(schema.Targets, model+"_enum.go", "frontend/apps/web-ele/src/views/business/"+c.Name+"/dict.ts",
				"backend/internal/"+c.Domain+"/seed/"+snake(c.Name)+"_dict.sql")
		}
	}
	if c.Page != nil {
		if advanced {
			schema.Targets = append(schema.Targets, "backend/internal/"+c.Domain+"/seed/"+snake(c.Name)+".sql")
		}
		schema.Targets = append(schema.Targets, c.Page.ViewFile(), "frontend/apps/web-ele/src/router/routes/modules/business/"+c.Name+".ts")
		for _, name := range c.Page.Modules {
			schema.Targets = append(schema.Targets, "docs/contracts/"+name+".json")
		}
	} else if !advanced {
		schema.Targets = append(schema.Targets, "frontend/apps/web-ele/src/views/business/"+c.Name+"/data.ts")
	}
	for _, e := range c.Enums {
		members := append([]EnumMember(nil), e.Members...)
		sort.SliceStable(members, func(i, j int) bool { return members[i].Sort < members[j].Sort })
		schema.Enums = append(schema.Enums, SchemaEnum{Name: e.Name, StorageType: e.StorageType, Description: e.Description, Members: members})
	}
	for _, f := range c.Fields {
		field := SchemaField{
			Widget: f.Widget, QueryType: f.QueryType,
			Name: f.Name, Label: f.Label, Type: f.EffectiveType(enums), GoType: goType(f.EffectiveType(enums)),
			Enum: f.Enum, Required: f.Required, Search: f.Search, ReadOnly: f.ReadOnly,
			MaxLength: f.MaxLength, Default: f.Default, ModifyPolicy: f.ModifyPolicy,
			Sensitive: f.Sensitive, Unique: f.Unique, Description: f.Description,
		}
		if f.Type == "enum" {
			if e, ok := enums[f.Enum]; ok {
				members := append([]EnumMember(nil), e.Members...)
				sort.SliceStable(members, func(i, j int) bool { return members[i].Sort < members[j].Sort })
				for _, m := range members {
					field.Options = append(field.Options, SchemaOption{Label: m.Label, Value: m.Value, Disabled: m.Disabled, Parent: m.Parent})
				}
			}
		}
		schema.Fields = append(schema.Fields, field)
	}
	return schema
}

// Diff 记录契约从冻结版本到当前草稿的语义变更。
type Diff struct {
	AddedEnums    []string `json:"addedEnums"`
	AddedMembers  []string `json:"addedMembers"`
	DisabledKeys  []string `json:"disabledKeys"`
	RenamedLabels []string `json:"renamedLabels"`
	RemovedKeys   []string `json:"removedKeys"`
	ChangedValues []string `json:"changedValues"`
	Breaking      []string `json:"breaking"`
	Notes         []string `json:"notes"`
}

// Compare 检查历史数据、调用方、角色和状态流转受契约演进的影响。
func Compare(frozen, draft *Contract) Diff {
	diff := Diff{}
	compareInterfaces(&diff, frozen, draft)
	oldEnums, newEnums := frozen.EnumMap(), draft.EnumMap()
	for name := range newEnums {
		if _, ok := oldEnums[name]; !ok {
			diff.AddedEnums = append(diff.AddedEnums, name)
		}
	}
	for name, old := range oldEnums {
		current, ok := newEnums[name]
		if !ok {
			diff.Breaking = append(diff.Breaking, fmt.Sprintf("枚举 %s 被删除，历史数据无法回显", name))
			continue
		}
		oldByKey := map[string]EnumMember{}
		for _, m := range old.Members {
			oldByKey[m.Key] = m
		}
		if old.StorageType != current.StorageType || old.Field != current.Field {
			diff.Breaking = append(diff.Breaking, fmt.Sprintf("枚举 %s 的存储类型或绑定字段变化，需验证历史值和调用方", name))
		}
		newByValue := map[string]EnumMember{}
		newByKey := map[string]EnumMember{}
		for _, m := range current.Members {
			newByValue[canonicalValue(m.Value)] = m
			newByKey[m.Key] = m
		}
		for _, m := range old.Members {
			if updated, exists := newByKey[m.Key]; !exists {
				diff.RemovedKeys = append(diff.RemovedKeys, name+"."+m.Key)
			} else if canonicalValue(updated.Value) != canonicalValue(m.Value) {
				diff.ChangedValues = append(diff.ChangedValues, fmt.Sprintf("%s.%s：%v → %v", name, m.Key, m.Value, updated.Value))
			}
			next, exists := newByValue[canonicalValue(m.Value)]
			if !exists {
				diff.Breaking = append(diff.Breaking, fmt.Sprintf("枚举 %s 成员 %s 的存储值 %v 被删除或改号，历史数据将变成未知值", name, m.Key, m.Value))
				continue
			}
			if next.Key != m.Key {
				diff.Breaking = append(diff.Breaking, fmt.Sprintf("枚举 %s 的稳定标识 %s 被改为 %s，业务判断将失效", name, m.Key, next.Key))
			}
			if next.Label != m.Label {
				diff.RenamedLabels = append(diff.RenamedLabels, fmt.Sprintf("%s.%s：%s → %s", name, m.Key, m.Label, next.Label))
			}
			if !m.Disabled && next.Disabled {
				diff.DisabledKeys = append(diff.DisabledKeys, name+"."+m.Key)
			}
		}
		for _, m := range current.Members {
			if _, exists := oldByKey[m.Key]; !exists {
				diff.AddedMembers = append(diff.AddedMembers, name+"."+m.Key)
			}
		}
	}
	sort.Strings(diff.AddedEnums)
	sort.Strings(diff.AddedMembers)
	sort.Strings(diff.DisabledKeys)
	sort.Strings(diff.RenamedLabels)
	sort.Strings(diff.RemovedKeys)
	sort.Strings(diff.ChangedValues)
	sort.Strings(diff.Breaking)
	sort.Strings(diff.Notes)
	for _, item := range diff.ChangedValues {
		diff.Notes = append(diff.Notes, "存储值映射 "+item)
	}
	if len(diff.RenamedLabels) > 0 {
		diff.Notes = append(diff.Notes, "中文名称变化不影响存储值与状态语义，生成的字典展示文案需同步发布")
	}
	if len(diff.DisabledKeys) > 0 {
		diff.Notes = append(diff.Notes, "停用成员不再进入新增可选范围，历史值仍按「已停用」回显")
	}
	if len(diff.Breaking) == 0 {
		diff.Notes = append(diff.Notes, "未发现契约兼容性阻断，运行结果仍需验收")
	}
	return diff
}

func goType(kind string) string {
	switch kind {
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	default:
		return "string"
	}
}

func snake(value string) string {
	result := make([]byte, 0, len(value)+4)
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch >= 'A' && ch <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, ch-'A'+'a')
		} else if ch == '-' {
			result = append(result, '_')
		} else {
			result = append(result, ch)
		}
	}
	return string(result)
}
