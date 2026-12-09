package contract

import (
	"fmt"
	"sort"
	"strings"
)

// Issue 表示审核发现的问题；Blocking 为 true 时阻断冻结。
type Issue struct {
	Code     string `json:"code"`
	Blocking bool   `json:"blocking"`
	Message  string `json:"message"`
}

// Audit 是第一次审核（plan.md 12.4）的结构化结果。
type Audit struct {
	Passed   bool     `json:"passed"`
	Issues   []Issue  `json:"issues"`
	Summary  string   `json:"summary"`
	Coverage Coverage `json:"coverage"`
}

// Coverage 记录需求覆盖、状态流转、前后端闭合等维度的检查结论。
type Coverage struct {
	Requirement   []string `json:"requirement"`
	Consistency   []string `json:"consistency"`
	StateFlow     []string `json:"stateFlow"`
	Interface     []string `json:"interface"`
	Development   []string `json:"development"`
	EvolutionRisk []string `json:"evolutionRisk"`
}

// Gap 表示生成器当前无法承载、需要手写或改造生成器的规则。
type Gap struct {
	Rule   string `json:"rule"`
	Reason string `json:"reason"`
	Action string `json:"action"`
}

// Review 执行第一次审核：需求覆盖、领域一致性、状态流转、前后端闭合、开发评估、演进风险。
// 结论为「通过/需修订」，阻断项关闭后才能冻结。
func (c *Contract) Review() Audit {
	audit := Audit{Passed: true, Coverage: Coverage{
		Requirement: []string{}, Consistency: []string{}, StateFlow: []string{},
		Interface: []string{}, Development: []string{}, EvolutionRisk: []string{},
	}}
	add := func(code string, blocking bool, format string, args ...interface{}) {
		audit.Issues = append(audit.Issues, Issue{Code: code, Blocking: blocking, Message: fmt.Sprintf(format, args...)})
		if blocking {
			audit.Passed = false
		}
	}

	// 1. 需求覆盖：成功路径、失败路径、动作与场景关联。
	success, failure := 0, 0
	scenarioRules := map[string]bool{}
	for _, s := range c.Scenarios {
		if s.Kind == "success" {
			success++
		} else if s.Kind == "failure" {
			failure++
		}
		if s.Rule != "" {
			scenarioRules[s.Rule] = true
		}
	}
	audit.Coverage.Requirement = append(audit.Coverage.Requirement,
		fmt.Sprintf("成功路径 %d 条、失败路径 %d 条", success, failure),
		fmt.Sprintf("字段 %d 个、枚举 %d 个、动作 %d 个", len(c.Fields), len(c.Enums), len(c.Actions)))
	if success == 0 {
		add("REQ_SUCCESS", true, "缺少核心成功路径")
	}
	if len(c.Actions) > 0 {
		if failure == 0 {
			add("REQ_FAILURE", true, "存在状态动作但缺少非法状态、越权或重复操作的失败路径")
		}
		for _, a := range c.Actions {
			if !scenarioRules[a.Name] {
				add("REQ_ACTION_COVERAGE", false, "动作 %s 没有直接关联的验收场景，建议补充可观察结果", a.Name)
			}
		}
	}

	for _, tx := range c.TransactionRules {
		covered := false
		for _, scenario := range c.ConcurrencyScenarios() {
			if scenario.Concurrent != nil && scenario.Concurrent.Transaction == tx.Name {
				covered = true
				break
			}
		}
		if !covered {
			add("TX_CONCURRENCY", true, "跨记录事务 %s 缺少关联的并发验收场景", tx.Name)
		}
		audit.Coverage.Requirement = append(audit.Coverage.Requirement, "事务 "+tx.Name+" 的提交条件："+tx.Invariant)
	}
	for _, issue := range c.designIssues() {
		add(issue.Code, issue.Blocking, "%s", issue.Message)
	}

	// 2. 领域与数据一致性：只读、敏感、动作专属字段不进入通用可编辑提交体。
	enums := c.EnumMap()
	for _, f := range c.Fields {
		switch f.ModifyPolicy {
		case "action":
			if !f.ReadOnly {
				add("CONSISTENCY_ACTION_FIELD", true, "字段 %s 声明由动作专属修改，必须同时设为 readOnly", f.Name)
			}
		case "backend", "readonly":
			if !f.ReadOnly {
				add("CONSISTENCY_READONLY", true, "字段 %s 声明 %s 策略，必须设为 readOnly 以免进入普通编辑提交体", f.Name, f.ModifyPolicy)
			}
		}
		if f.Type == "enum" && (f.ModifyPolicy == "action" || f.ModifyPolicy == "backend" || f.ModifyPolicy == "readonly") && !f.ReadOnly {
			add("CONSISTENCY_ENUM_EDIT", true, "关键枚举字段 %s 应由动作或后端赋值，不允许普通编辑任意指定", f.Name)
		}
		if f.Type == "enum" && f.ModifyPolicy == "" {
			audit.Coverage.Consistency = append(audit.Coverage.Consistency,
				fmt.Sprintf("字典枚举字段 %s 允许普通编辑，合法值由契约选项校验", f.Name))
		}
		if f.Sensitive && !f.ReadOnly {
			audit.Coverage.Consistency = append(audit.Coverage.Consistency, fmt.Sprintf("敏感字段 %s 可编辑，需确认脱敏与回显策略", f.Name))
		}
	}
	audit.Coverage.Consistency = append(audit.Coverage.Consistency,
		fmt.Sprintf("枚举 %d 个，成员值唯一性与类型已在契约校验阶段通过", len(c.Enums)))
	_ = enums

	// 3. 状态流转正确性：初始状态、终止状态、无合法入口、缺失分支、重复与并发策略。
	if state := c.StateEnum(); state != nil {
		audit.Coverage.StateFlow = append(audit.Coverage.StateFlow, fmt.Sprintf("状态枚举 %s 共 %d 个成员", state.Name, len(state.Members)))
		c.StateFlowCheck(&audit, state, add)
	} else if len(c.Actions) > 0 {
		add("STATE_ENUM", true, "存在动作但找不到承载状态的状态枚举")
	} else {
		audit.Coverage.StateFlow = append(audit.Coverage.StateFlow, "状态流转不适用：未声明状态动作")
	}

	// 4. 前后端闭合：权限码、查询字段、数据范围与刷新规则。
	for _, f := range c.Fields {
		if f.Search && f.Type == "enum" {
			_ = f
		}
	}
	if c.DataScope.Rule != "" && c.DataScope.OwnerField == "" && c.DataScope.DeptField == "" {
		add("INTERFACE_SCOPE", true, "声明了数据范围规则 %s，但未指定归属字段", c.DataScope.Rule)
	}
	audit.Coverage.Interface = append(audit.Coverage.Interface,
		fmt.Sprintf("API %s，权限前缀 %s", c.API, c.Permission),
		fmt.Sprintf("可查询字段 %d 个", len(c.SearchFields())))
	for _, a := range c.Actions {
		if !strings.HasPrefix(a.Permission, c.Permission) {
			add("INTERFACE_PERMISSION", false, "动作 %s 的权限码 %q 未使用契约权限前缀", a.Name, a.Permission)
		}
		if a.Scope == "" {
			add("INTERFACE_ACTION_SCOPE", false, "动作 %s 未声明数据范围（scope），后端无法校验归属", a.Name)
		}
	}

	// 5. 开发评估：区分可直接生成、需手写、需改造生成器。
	audit.Coverage.Development = append(audit.Coverage.Development,
		"可直接生成：模型、分页查询、详情、通用 CRUD、前端列表表单、菜单种子、Go 枚举、前端类型与字典数据",
		fmt.Sprintf("需手写业务：%d 个动作的状态与权限校验、并发条件更新、流转后刷新", len(c.Actions)))
	for _, g := range c.Gaps() {
		audit.Coverage.Development = append(audit.Coverage.Development, "能力缺口："+g.Rule+" — "+g.Action)
	}

	// 6. 生成与演进风险：已有数据兼容、覆盖冲突、未决项。
	audit.Coverage.EvolutionRisk = append(audit.Coverage.EvolutionRisk,
		"冻结后契约变更须重新审核；已发布存储值改号或删除需要迁移和回退验收",
		"生成产物与手写代码冲突时整批拒绝，不自动覆盖")
	if c.Version == "0" || c.Version == "draft" {
		add("EVOLUTION_VERSION", false, "契约版本 %q 建议改为语义化版本号", c.Version)
	}

	if audit.Passed {
		audit.Summary = "通过：设计覆盖与状态流转未发现阻断项，可冻结并生成起始代码"
	} else {
		count := 0
		for _, issue := range audit.Issues {
			if issue.Blocking {
				count++
			}
		}
		audit.Summary = fmt.Sprintf("需修订：存在 %d 项阻断问题，关闭后重新审核", count)
	}
	return audit
}

// StateFlowCheck 检查状态机的初始状态、终止状态、无合法入口与缺失分支。
func (c *Contract) StateFlowCheck(audit *Audit, state *EnumDef, add func(string, bool, string, ...interface{})) {
	var initial, terminal []string
	if c.Workflow != nil {
		for _, branch := range c.Workflow.Initial {
			initial = append(initial, branch.To)
		}
		terminal = append(terminal, c.Workflow.Terminals...)
	} else {
		for _, field := range c.Fields {
			if field.Enum == state.Name && field.Default != nil {
				if member, ok := state.MemberByValue(field.Default); ok {
					initial = []string{member.Key}
				}
			}
		}
	}
	outgoing, incoming := map[string][]string{}, map[string][]string{}
	for _, action := range c.Actions {
		for _, from := range action.From {
			for _, to := range action.Targets() {
				outgoing[from] = append(outgoing[from], to)
				incoming[to] = append(incoming[to], from)
			}
		}
	}
	if len(terminal) == 0 {
		for _, member := range state.Members {
			if len(outgoing[member.Key]) == 0 {
				terminal = append(terminal, member.Key)
			}
		}
		sort.Strings(terminal)
	}
	if len(initial) == 0 {
		add("STATE_INITIAL", true, "状态枚举 %s 缺少创建入口或字段默认值", state.Name)
	} else {
		audit.Coverage.StateFlow = append(audit.Coverage.StateFlow, "初始状态："+strings.Join(initial, "、"))
	}
	audit.Coverage.StateFlow = append(audit.Coverage.StateFlow, "终止状态："+strings.Join(terminal, "、"))
	if len(terminal) == 0 && len(state.Members) > 1 {
		add("STATE_NO_TERMINAL", true, "状态机没有终止状态，流程无法收敛")
	}
	reachable := reachableStates(initial, outgoing)
	canFinish := reachableStates(terminal, incoming)
	for _, member := range state.Members {
		if len(initial) > 0 && !reachable[member.Key] {
			add("STATE_NO_ENTRY", true, "从任何创建入口均无法到达状态 %s", member.Key)
		}
		if len(terminal) > 0 && !canFinish[member.Key] {
			add("STATE_NO_EXIT", true, "状态 %s 无法到达任何终态", member.Key)
		}
	}
	for _, a := range c.Actions {
		if !a.Idempotent {
			add("STATE_IDEMPOTENT", false, "动作 %s 未声明重复请求处理策略，建议明确幂等或冲突反馈", a.Name)
		}
	}
}

func reachableStates(starts []string, edges map[string][]string) map[string]bool {
	seen := map[string]bool{}
	queue := append([]string(nil), starts...)
	for len(queue) > 0 {
		key := queue[0]
		queue = queue[1:]
		if seen[key] {
			continue
		}
		seen[key] = true
		queue = append(queue, edges[key]...)
	}
	return seen
}

// Gaps 列出当前生成器无法承载、必须手写或后续改造的规则，避免静默降级成普通 CRUD。
func (c *Contract) Gaps() []Gap {
	gaps := []Gap{}
	for _, a := range c.Actions {
		gaps = append(gaps, Gap{
			Rule:   "动作 " + a.Name,
			Reason: "生成器只产出通用 CRUD，不生成状态校验、权限与条件更新",
			Action: "在 service 手写动作方法，后端同时校验当前状态、权限与数据范围",
		})
	}
	for _, tx := range c.TransactionRules {
		gaps = append(gaps, Gap{Rule: "跨记录事务 " + tx.Name, Reason: tx.Invariant,
			Action: "在同一事务内处理 " + strings.Join(tx.Participants, "、") + "，以独立并发请求实测提交结果并保留证据"})
	}
	for _, f := range c.Fields {
		if f.Unique {
			gaps = append(gaps, Gap{Rule: "字段唯一约束 " + f.Name, Reason: "生成器不推导唯一索引", Action: "在模型与迁移中补唯一索引"})
		}
		if f.BusinessType != "" && f.BusinessType != f.Type {
			gaps = append(gaps, Gap{Rule: "业务类型 " + f.Name + ":" + f.BusinessType, Reason: "生成器只支持 string/number/boolean 基础类型", Action: "在领域层补精度、格式与转换逻辑"})
		}
	}
	if c.DataScope.Rule != "" && (len(c.Actions) > 0 || len(c.TransactionRules) > 0) {
		gaps = append(gaps, Gap{Rule: "数据范围 " + c.DataScope.Rule, Reason: "生成器不生成行级范围过滤", Action: "在 repository 列表与动作查询中应用后端范围条件"})
	}
	for _, f := range c.Fields {
		if f.ReadOnly && f.Required && f.ModifyPolicy == "action" {
			gaps = append(gaps, Gap{
				Rule:   "初始状态赋值 " + f.Name,
				Reason: "只读字段不进入 Payload，生成器不会在新增时写入默认值",
				Action: "在手写创建逻辑中显式写入初始状态，禁止由请求体指定",
			})
		}
	}
	return gaps
}

// SearchFields 返回参与查询的字段，用于 Schema 派生与审核报告。
func (c *Contract) SearchFields() []FieldDef {
	result := []FieldDef{}
	for _, f := range c.Fields {
		if f.Search {
			result = append(result, f)
		}
	}
	return result
}
