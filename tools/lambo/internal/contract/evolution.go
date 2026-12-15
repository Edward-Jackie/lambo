package contract

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// EvolutionPlan 记录已发布契约出现破坏性变更时必须落实的过渡方案。
type EvolutionPlan struct {
	From     string `json:"from"`
	Data     string `json:"data"`
	Callers  string `json:"callers"`
	Roles    string `json:"roles"`
	Upgrade  string `json:"upgrade"`
	Rollback string `json:"rollback"`
}

func (p *EvolutionPlan) Check(baseline string) error {
	if p == nil {
		return fmt.Errorf("请在 evolution 记录发布基线、数据、调用方、角色、升级和回退")
	}
	if p.From != baseline {
		return fmt.Errorf("evolution.from 应填写当前已发布契约摘要 %s", baseline)
	}
	for _, item := range []struct{ name, value string }{
		{"data", p.Data}, {"callers", p.Callers}, {"roles", p.Roles}, {"upgrade", p.Upgrade}, {"rollback", p.Rollback},
	} {
		if strings.TrimSpace(item.value) == "" {
			return fmt.Errorf("evolution.%s 需要说明具体影响或处置", item.name)
		}
	}
	return nil
}

func compareInterfaces(diff *Diff, old, current *Contract) {
	for _, item := range []struct{ name, before, after, impact string }{
		{"领域", old.Domain, current.Domain, "源码装配与数据存储"},
		{"接口", old.API, current.API, "现有 API 调用方"},
		{"主键类型", old.IDType, current.IDType, "历史数据与 API 调用方"},
		{"权限前缀", old.Permission, current.Permission, "已有角色、菜单与调用方"},
		{"侧栏父级", old.ParentRouteName, current.ParentRouteName, "页面入口"},
	} {
		if item.before != item.after {
			diff.Breaking = append(diff.Breaking, fmt.Sprintf("%s %q → %q，需核对%s", item.name, item.before, item.after, item.impact))
		}
	}
	oldPage, newPage := old.Page.MenuPage(old.Name), current.Page.MenuPage(current.Name)
	if oldPage.Path != newPage.Path || oldPage.RouteName != newPage.RouteName || oldPage.Component != newPage.Component ||
		!slices.Equal(sorted(oldPage.Modules), sorted(newPage.Modules)) {
		diff.Breaking = append(diff.Breaking, fmt.Sprintf("页面入口或关联模块变化（%s → %s），需核对侧栏和直链调用方", oldPage.Path, newPage.Path))
	}
	if old.DataScope != current.DataScope {
		diff.Breaking = append(diff.Breaking, fmt.Sprintf("数据范围 %q → %q（归属 %s/%s → %s/%s），需核对历史归属与受影响角色",
			old.DataScope.Rule, current.DataScope.Rule, old.DataScope.OwnerField, old.DataScope.DeptField, current.DataScope.OwnerField, current.DataScope.DeptField))
	}
	compareFields(diff, old.Fields, current.Fields)
	compareAccess(diff, old.AccessRules, current.AccessRules)
	compareActions(diff, old.Actions, current.Actions)
	if !reflect.DeepEqual(old.Workflow, current.Workflow) || !slices.EqualFunc(old.TransactionRules, current.TransactionRules, func(a, b TransactionRule) bool {
		return a.Name == b.Name && a.Invariant == b.Invariant && slices.Equal(sorted(a.Actions), sorted(b.Actions)) &&
			slices.Equal(sorted(a.Participants), sorted(b.Participants))
	}) {
		diff.Breaking = append(diff.Breaking, "流程初态、终态或事务条件变化，需核对在途记录、重复执行与回退")
	}
}

func compareFields(diff *Diff, old, current []FieldDef) {
	previous := make(map[string]FieldDef, len(old))
	for _, field := range old {
		previous[field.Name] = field
	}
	for _, field := range current {
		before, exists := previous[field.Name]
		delete(previous, field.Name)
		name := "字段 " + field.Name
		if !exists {
			if field.Required {
				diff.Breaking = append(diff.Breaking, name+" 新增且必填，需回填历史记录并核对旧调用方")
			} else {
				diff.Notes = append(diff.Notes, name+" 新增且可空")
			}
			continue
		}
		if before.Type != field.Type || before.Enum != field.Enum || before.BusinessType != field.BusinessType {
			diff.Breaking = append(diff.Breaking, name+" 的类型或枚举引用变化，需核对历史记录与调用方")
		}
		if !before.Required && field.Required || !before.Unique && field.Unique ||
			field.MaxLength > 0 && (before.MaxLength == 0 || before.MaxLength > field.MaxLength) {
			diff.Breaking = append(diff.Breaking, name+" 的必填、唯一或长度约束收紧，需核对旧数据与请求")
		}
		if before.Widget != field.Widget || before.QueryType != field.QueryType {
			diff.Breaking = append(diff.Breaking, name+" 的控件或查询运算符改变，需核对存储格式与调用方")
		}
		if before.ReadOnly != field.ReadOnly || before.Sensitive != field.Sensitive ||
			fieldPolicy(before) != fieldPolicy(field) || before.Search && !field.Search {
			diff.Breaking = append(diff.Breaking, name+" 的读写策略、敏感性或筛选能力变化，需核对调用方与权限")
		}
		if canonicalValue(before.Default) != canonicalValue(field.Default) {
			diff.Breaking = append(diff.Breaking, fmt.Sprintf("%s 的默认值 %v → %v，需核对省略该字段的旧请求", name, before.Default, field.Default))
		}
	}
	for name := range previous {
		diff.Breaking = append(diff.Breaking, "字段 "+name+" 删除，需处理历史记录及调用方")
	}
}

func fieldPolicy(field FieldDef) string {
	if field.ModifyPolicy == "" {
		if field.ReadOnly {
			return "readonly"
		}
		return "editable"
	}
	return field.ModifyPolicy
}

func compareAccess(diff *Diff, old, current []AccessRule) {
	type grant struct{ role, entry, permission, mode, scope string }
	key := func(rule AccessRule) grant {
		return grant{rule.Role, rule.Entry, rule.Permission, rule.Mode, rule.Scope}
	}
	before, after := map[grant]bool{}, map[grant]bool{}
	for _, rule := range old {
		before[key(rule)] = true
	}
	for _, rule := range current {
		after[key(rule)] = true
	}
	for rule := range before {
		if !after[rule] {
			diff.Breaking = append(diff.Breaking, fmt.Sprintf("角色 %s 的 %s（%s，%s，%s）被移除或调整，需复验原授权",
				rule.role, rule.permission, rule.mode, rule.scope, rule.entry))
		}
	}
	for rule := range after {
		if !before[rule] {
			diff.Notes = append(diff.Notes, fmt.Sprintf("角色 %s 新声明 %s（%s，%s，%s），需验收允许和拒绝",
				rule.role, rule.permission, rule.mode, rule.scope, rule.entry))
		}
	}
}

func compareActions(diff *Diff, old, current []ActionDef) {
	previous := make(map[string]ActionDef, len(old))
	for _, action := range old {
		previous[action.Name] = action
	}
	for _, action := range current {
		before, exists := previous[action.Name]
		delete(previous, action.Name)
		if !exists {
			diff.Notes = append(diff.Notes, "新增动作 "+action.Name+"，需核对入口和角色权限")
			continue
		}
		if before.Permission != action.Permission || before.Scope != action.Scope {
			diff.Breaking = append(diff.Breaking, fmt.Sprintf("动作 %s 的权限或范围变化（%s/%s → %s/%s），需核对角色",
				action.Name, before.Permission, before.Scope, action.Permission, action.Scope))
		}
		if before.StateEnum != action.StateEnum || !slices.Equal(sorted(before.From), sorted(action.From)) || before.To != action.To ||
			!slices.Equal(before.Outcomes, action.Outcomes) || before.Guard != action.Guard || before.Reopens != action.Reopens ||
			before.Idempotent != action.Idempotent || before.Transactions != action.Transactions || before.SideEffects != action.SideEffects ||
			before.Failure != action.Failure {
			diff.Breaking = append(diff.Breaking, "动作 "+action.Name+" 的状态、前置条件或执行语义变化，需核对在途记录与调用方")
		}
	}
	for name := range previous {
		diff.Breaking = append(diff.Breaking, "动作 "+name+" 删除，需核对依赖该动作的角色和在途记录")
	}
}

func sorted(values []string) []string {
	out := slices.Clone(values)
	slices.Sort(out)
	return out
}
