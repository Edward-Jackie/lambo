// #region lambo:generated
// 由 Lambo 契约生成：流程领域骨架，业务动作需手写实现。生成区外可追加手写逻辑。
// 契约：docs/contracts/leave-request.json（v1.0.0）
package model

import "fmt"

// ErrLeaveRequestIllegalState 表示动作在当前状态下不合法。
var ErrLeaveRequestIllegalState = fmt.Errorf("当前状态不允许该动作")

// LeaveRequestActionRule 描述动作的合法源状态、目标状态与权限约束。
// 后端动作必须同时校验：权限码、当前状态、数据范围、归属与版本号。
type LeaveRequestActionRule struct {
	Name       string
	From       []string
	To         string
	Permission string
	Guard      string
	Scope      string
	Idempotent bool
}

// LeaveRequestActionRules 是领域动作的唯一规则表，禁止在别处复制状态判断。
var LeaveRequestActionRules = []LeaveRequestActionRule{
	{
		Name: "submit", From: []string{"Draft", "Rejected"}, To: "Submitted",
		Permission: "leave:request:submit", Guard: "仅申请人本人可提交，标题与天数已校验，状态为草稿或已驳回",
		Scope: "owner", Idempotent: true,
	},
	{
		Name: "withdraw", From: []string{"Submitted"}, To: "Withdrawn",
		Permission: "leave:request:withdraw", Guard: "仅申请人本人可撤回待审申请",
		Scope: "owner", Idempotent: true,
	},
	{
		Name: "approve", From: []string{"Submitted"}, To: "Approved",
		Permission: "leave:request:approve", Guard: "主管角色、数据范围覆盖本部门及以下、禁止自审",
		Scope: "deptAndChild", Idempotent: true,
	},
	{
		Name: "reject", From: []string{"Submitted"}, To: "Rejected",
		Permission: "leave:request:reject", Guard: "主管角色、数据范围覆盖本部门及以下、禁止自审、需填写驳回意见",
		Scope: "deptAndChild", Idempotent: true,
	},
}

// Allows 判断源状态是否允许执行目标动作；未知动作返回错误，避免静默放行。
func LeaveRequestAllows(action, from string) (LeaveRequestActionRule, error) {
	for _, rule := range LeaveRequestActionRules {
		if rule.Name != action {
			continue
		}
		for _, allowed := range rule.From {
			if allowed == from {
				return rule, nil
			}
		}
		return LeaveRequestActionRule{}, fmt.Errorf("%w: %s 不能从 %s 执行", ErrLeaveRequestIllegalState, action, from)
	}
	return LeaveRequestActionRule{}, fmt.Errorf("%w: 未知动作 %s", ErrLeaveRequestIllegalState, action)
}

// LeaveRequestFieldPolicy 声明字段的修改策略，供 service 构建提交体时校验。
type LeaveRequestFieldPolicy struct {
	Name         string
	ReadOnly     bool
	ModifyPolicy string
	Required     bool
}

var LeaveRequestFieldPolicies = []LeaveRequestFieldPolicy{
	{Name: "title", ReadOnly: false, ModifyPolicy: "editable", Required: true},
	{Name: "days", ReadOnly: false, ModifyPolicy: "editable", Required: true},
	{Name: "reason", ReadOnly: false, ModifyPolicy: "editable", Required: false},
	{Name: "status", ReadOnly: true, ModifyPolicy: "action", Required: true},
	{Name: "applicantId", ReadOnly: true, ModifyPolicy: "backend", Required: true},
	{Name: "deptId", ReadOnly: true, ModifyPolicy: "backend", Required: true},
	{Name: "approverId", ReadOnly: true, ModifyPolicy: "action", Required: false},
	{Name: "version", ReadOnly: true, ModifyPolicy: "backend", Required: true},
}

// EditableFields 返回允许进入普通编辑提交体的字段。
func LeaveRequestEditableFields() []string {
	result := make([]string, 0)
	for _, policy := range LeaveRequestFieldPolicies {
		if !policy.ReadOnly && policy.ModifyPolicy != "backend" && policy.ModifyPolicy != "action" {
			result = append(result, policy.Name)
		}
	}
	return result
}

// #endregion lambo:generated
