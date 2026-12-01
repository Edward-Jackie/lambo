package contract

import (
	"fmt"
	"slices"
	"strings"
)

// WorkflowDef 为同一状态字段明确创建入口和可结束本轮生命周期的状态。
type WorkflowDef struct {
	StateEnum string         `json:"stateEnum"`
	Initial   []StateOutcome `json:"initial"`
	Terminals []string       `json:"terminals,omitempty"`
}

// StateOutcome 使用枚举成员的稳定标识，条件由领域服务在事务内判定。
type StateOutcome struct {
	To   string `json:"to"`
	When string `json:"when"`
}

// TransactionRule 描述同一事务内共同读写的记录，以及提交时必须成立的条件。
type TransactionRule struct {
	Name         string   `json:"name"`
	Actions      []string `json:"actions"`
	Participants []string `json:"participants"`
	Invariant    string   `json:"invariant"`
}

// ConcurrentCase 记录应并行发起的请求；同名动作可出现多次。
type ConcurrentCase struct {
	Transaction string   `json:"transaction,omitempty"`
	Setup       string   `json:"setup"`
	Actions     []string `json:"actions"`
}

func (a ActionDef) Targets() []string {
	if len(a.Outcomes) == 0 {
		return []string{a.To}
	}
	keys := make([]string, 0, len(a.Outcomes))
	for _, branch := range a.Outcomes {
		keys = append(keys, branch.To)
	}
	return keys
}

func (a ActionDef) TargetDescription() string {
	if len(a.Outcomes) == 0 {
		return a.To
	}
	labels := make([]string, 0, len(a.Outcomes))
	for _, branch := range a.Outcomes {
		labels = append(labels, branch.When+" → "+branch.To)
	}
	return strings.Join(labels, "；")
}

func (c *Contract) ConcurrencyScenarios() []ScenarioDef {
	var result []ScenarioDef
	for _, scenario := range c.Scenarios {
		if scenario.Kind == "concurrency" {
			result = append(result, scenario)
		}
	}
	return result
}

func (c *Contract) HasConditionalActions() bool {
	for _, action := range c.Actions {
		if len(action.Outcomes) != 0 || action.Reopens {
			return true
		}
	}
	return false
}

func validateOutcomes(owner string, state *EnumDef, outcomes []StateOutcome) error {
	targets, conditions := map[string]bool{}, map[string]bool{}
	for _, branch := range outcomes {
		condition := strings.TrimSpace(branch.When)
		if !state.HasKey(branch.To) || targets[branch.To] {
			return fmt.Errorf("%s 的分支目标 %q 不存在或重复", owner, branch.To)
		}
		if condition == "" || conditions[condition] {
			return fmt.Errorf("%s 的分支条件为空或重复", owner)
		}
		targets[branch.To], conditions[condition] = true, true
	}
	return nil
}

// 写入入口与自定义动作分开命名，避免同名动作或首次创建没有源状态时产生歧义。
func (c *Contract) writeOperations() map[string]bool {
	operations := map[string]bool{"@create": true, "@update": true, "@delete": true}
	for _, action := range c.Actions {
		operations[action.Name] = true
	}
	return operations
}

func (c *Contract) validateWorkflow() error {
	actions := c.writeOperations()
	for _, a := range c.Actions {
		if a.Reopens && (c.Workflow == nil || len(c.Workflow.Terminals) == 0) {
			return fmt.Errorf("动作 %s 的 reopens 需要显式终态", a.Name)
		}
	}
	if w := c.Workflow; w != nil {
		state := c.EnumMap()[w.StateEnum]
		if state == nil || len(w.Initial) == 0 || len(c.Actions) == 0 {
			return fmt.Errorf("workflow 必须引用状态枚举，声明创建入口以及流程动作")
		}
		if err := validateOutcomes("workflow.initial", state, w.Initial); err != nil {
			return err
		}
		found := false
		for _, field := range c.Fields {
			if field.Enum != state.Name || field.ModifyPolicy != "action" {
				continue
			}
			if found || !field.ReadOnly {
				return fmt.Errorf("workflow 的状态字段必须唯一、只读且由动作管理")
			}
			found = true
			if field.Default != nil {
				member, ok := state.MemberByValue(field.Default)
				if !ok || !slices.ContainsFunc(w.Initial, func(out StateOutcome) bool { return out.To == member.Key }) {
					return fmt.Errorf("workflow 状态字段默认值必须属于创建入口")
				}
			}
		}
		if !found {
			return fmt.Errorf("workflow 缺少绑定状态枚举的动作专属字段")
		}
		seen := map[string]bool{}
		for _, terminal := range w.Terminals {
			if !state.HasKey(terminal) || seen[terminal] {
				return fmt.Errorf("workflow 终态 %q 不存在或重复", terminal)
			}
			seen[terminal] = true
		}
		for _, a := range c.Actions {
			if a.StateEnum != state.Name {
				return fmt.Errorf("动作 %s 的状态枚举与 workflow 不一致", a.Name)
			}
			if a.Reopens {
				for _, to := range a.Targets() {
					if seen[to] {
						return fmt.Errorf("重入动作 %s 的目标 %s 仍为终态", a.Name, to)
					}
				}
			}
			for _, from := range a.From {
				if seen[from] != a.Reopens {
					return fmt.Errorf("动作 %s 从终态重入必须明确 reopens，且源状态均应为该生命周期终态", a.Name)
				}
			}
		}
	}
	names := map[string]bool{}
	for _, rule := range c.TransactionRules {
		if !namePattern.MatchString(rule.Name) || names[rule.Name] || strings.TrimSpace(rule.Invariant) == "" {
			return fmt.Errorf("事务规则 %q 的名称非法、重复或缺少不变量", rule.Name)
		}
		names[rule.Name] = true
		if len(rule.Participants) < 2 || len(rule.Actions) == 0 {
			return fmt.Errorf("事务规则 %s 至少需要两个参与对象和一个动作", rule.Name)
		}
		seen := map[string]bool{}
		for _, participant := range rule.Participants {
			if !namePattern.MatchString(participant) || seen[participant] {
				return fmt.Errorf("事务规则 %s 的参与对象 %q 非法或重复", rule.Name, participant)
			}
			seen[participant] = true
		}
		seen = map[string]bool{}
		for _, action := range rule.Actions {
			if !actions[action] || seen[action] {
				return fmt.Errorf("事务规则 %s 的动作 %q 不存在或重复", rule.Name, action)
			}
			seen[action] = true
		}
	}
	return nil
}

func (c *Contract) validateConcurrentCase(s ScenarioDef) error {
	caseDef := s.Concurrent
	if caseDef == nil || strings.TrimSpace(caseDef.Setup) == "" || len(caseDef.Actions) < 2 {
		return fmt.Errorf("并发场景 %s 需要竞争前置条件及至少两个并行动作", s.Name)
	}
	if caseDef.Transaction == "" {
		known := c.writeOperations()
		for _, name := range caseDef.Actions {
			if !known[name] {
				return fmt.Errorf("并发场景 %s 的动作 %s 不存在", s.Name, name)
			}
		}
		return nil
	}
	for _, rule := range c.TransactionRules {
		if rule.Name != caseDef.Transaction {
			continue
		}
		for _, action := range caseDef.Actions {
			if !slices.Contains(rule.Actions, action) {
				return fmt.Errorf("并发场景 %s 的动作 %s 不属于事务规则 %s", s.Name, action, rule.Name)
			}
		}
		return nil
	}
	return fmt.Errorf("并发场景 %s 引用了未知事务规则 %q", s.Name, caseDef.Transaction)
}
