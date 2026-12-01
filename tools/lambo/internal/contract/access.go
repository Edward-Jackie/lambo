package contract

import (
	"fmt"
	"strings"
)

// AccessRule 将业务角色的一项操作或委派权与数据范围、入口和正反验收关联。
type AccessRule struct {
	Role          string `json:"role"`
	Entry         string `json:"entry"`
	Permission    string `json:"permission"`
	Mode          string `json:"mode"`
	Scope         string `json:"scope"`
	AllowScenario string `json:"allowScenario"`
	DenyScenario  string `json:"denyScenario"`
}

func (c *Contract) validateAccessRules() error {
	actions := map[string]string{}
	for _, action := range c.Actions {
		actions[action.Permission] = action.Name
	}
	scenarios := map[string]ScenarioDef{}
	for _, s := range c.Scenarios {
		scenarios[s.Name] = s
	}
	seen := map[[4]string]bool{}
	for _, rule := range c.AccessRules {
		if strings.TrimSpace(rule.Role) == "" || strings.TrimSpace(rule.Entry) == "" || strings.TrimSpace(rule.Scope) == "" || !permissionPattern.MatchString(rule.Permission) || !strings.Contains(rule.Permission, ":") {
			return fmt.Errorf("权限矩阵需提供角色、入口、数据范围和完整权限码")
		}
		if rule.Mode != "execute" && rule.Mode != "delegate" {
			return fmt.Errorf("权限 %s 的 mode 只支持 execute 或 delegate", rule.Permission)
		}
		key := [4]string{rule.Role, rule.Permission, rule.Mode, rule.Scope}
		if seen[key] {
			return fmt.Errorf("角色 %s 重复声明权限 %s 的相同范围与用途", rule.Role, rule.Permission)
		}
		seen[key] = true
		allow, deny := scenarios[rule.AllowScenario], scenarios[rule.DenyScenario]
		if allow.Kind != "success" || deny.Kind != "failure" {
			return fmt.Errorf("角色 %s 的 %s 应引用一个 success 和一个 failure 验收场景", rule.Role, rule.Permission)
		}
		if action := actions[rule.Permission]; rule.Mode == "execute" && action != "" && (allow.Rule != action || deny.Rule != action) {
			return fmt.Errorf("权限 %s 的正反验收均应覆盖动作 %s", rule.Permission, action)
		}
	}
	return nil
}
