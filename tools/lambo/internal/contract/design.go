package contract

import (
	"fmt"
	"strings"
)

// DraftDesign 按主体、流转和冗余记录生成前必须讨论的业务决策。
type DraftDesign struct {
	Subjects   []DesignSubject    `json:"subjects"`
	Flows      []DesignFlow       `json:"flows"`
	Redundancy []DesignRedundancy `json:"redundancy"`
}

type DesignSubject struct {
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	Identity       string `json:"identity"`
	Responsibility string `json:"responsibility"`
}

type DesignFlow struct {
	Name    string   `json:"name"`
	Subject string   `json:"subject"`
	Kind    string   `json:"kind"`
	Entry   string   `json:"entry"`
	Steps   []string `json:"steps"`
	Expect  string   `json:"expect"`
}

type DesignRedundancy struct {
	Field       string `json:"field"`
	Source      string `json:"source"`
	Reason      string `json:"reason"`
	Consistency string `json:"consistency"`
}

type BaseField struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Assignment  string `json:"assignment"`
	Description string `json:"description"`
}

// BaseFields 列出通用模型字段和标准归属字段，业务时间仍由契约单独声明。
func (c *Contract) BaseFields() []BaseField {
	assignID := "数据库写入时生成"
	if c.IDType == "string" {
		assignID = "业务服务创建时生成 UUID"
	}
	if len(c.Actions) > 0 || len(c.TransactionRules) > 0 {
		assignID = "由手写创建入口定义并赋值"
	}
	fields := []BaseField{
		{"id", c.IDType, assignID, "稳定主键，创建后不可修改"},
		{"createdAt", "时间", "持久化层创建记录时写入", "记录创建时间，与业务发生时间分别保存"},
		{"updatedAt", "时间", "持久化层修改记录时写入", "记录最近一次更新时间"},
	}
	if c.DataScope.OwnerField != "" {
		fields = append(fields, BaseField{c.DataScope.OwnerField, "账号主键，可空", "后端从当前身份取得", "创建人或业务归属人，新记录由后端写入，历史未知保留为空"})
	}
	if c.DataScope.DeptField != "" {
		fields = append(fields, BaseField{c.DataScope.DeptField, "部门主键，可空", "后端按当前业务归属取得", "用于数据范围过滤，历史归属未知保留为空"})
	}
	return fields
}

func (c *Contract) designIssues() []Issue {
	if c.Design == nil {
		return []Issue{{Code: "DRAFT_DESIGN", Message: "请在 design 补齐主要主体、执行角色、各类流转和冗余取舍。"}}
	}
	var issues []Issue
	add := func(code, message string, values ...any) {
		issues = append(issues, Issue{Code: code, Blocking: true, Message: fmt.Sprintf(message, values...)})
	}
	subjects := map[string]bool{}
	hasPrimary := false
	for _, subject := range c.Design.Subjects {
		name := strings.TrimSpace(subject.Name)
		switch subject.Kind {
		case "primary":
			hasPrimary = true
		case "actor", "related":
		default:
			add("DRAFT_SUBJECT", "主体 %q 的 kind 需为 primary、actor 或 related", name)
		}
		if name == "" || name != subject.Name || subjects[name] || blank(subject.Identity, subject.Responsibility) {
			add("DRAFT_SUBJECT", "主体 %q 需要唯一名称、标识与职责", name)
		}
		subjects[name] = true
	}
	if !hasPrimary {
		add("DRAFT_SUBJECT", "至少需要一个主要业务主体")
	}
	flows := map[string]bool{}
	kinds := map[string]bool{}
	for _, flow := range c.Design.Flows {
		switch flow.Kind {
		case "main", "branch", "denied", "recovery":
			kinds[flow.Kind] = true
		default:
			add("DRAFT_FLOW", "流转 %q 的 kind 需为 main、branch、denied 或 recovery", flow.Name)
		}
		if !subjects[flow.Subject] || flows[flow.Name] || blank(flow.Name, flow.Entry, flow.Expect) ||
			len(flow.Steps) == 0 || blank(flow.Steps...) {
			add("DRAFT_FLOW", "流转 %q 需要已定义主体、唯一名称、真实入口、步骤和可观察结果", flow.Name)
		}
		flows[flow.Name] = true
	}
	if !kinds["main"] || !kinds["denied"] {
		add("DRAFT_FLOW", "需要分别说明主流程与拒绝或失败流程")
	}
	if c.HasConditionalActions() && !kinds["branch"] {
		add("DRAFT_FLOW", "契约包含条件流转，需要说明分支")
	}
	for _, field := range c.Fields {
		if blank(field.Description) {
			add("DRAFT_FIELD_NOTE", "业务字段 %s 缺少含义、来源或写入规则说明", field.Name)
		}
	}
	if c.Design.Redundancy == nil {
		add("DRAFT_REDUNDANCY", "请填写冗余字段的来源与一致性规则，无冗余时填写空数组")
	}
	copies := map[string]bool{}
	for _, copy := range c.Design.Redundancy {
		if copies[copy.Field] || blank(copy.Field, copy.Source, copy.Reason, copy.Consistency) {
			add("DRAFT_REDUNDANCY", "冗余字段 %q 需唯一，并说明来源、保留原因以及更新或快照规则", copy.Field)
		}
		copies[copy.Field] = true
	}
	return issues
}

func blank(values ...string) bool {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return true
		}
	}
	return false
}
