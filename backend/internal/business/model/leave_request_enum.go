// #region lambo:generated
// 由 Lambo 契约生成，可由业务代码直接引用；生成区内再次生成会更新，区外手写代码保留。
// 契约：docs/contracts/leave-request.json（v1.0.0）
package model

import (
	"fmt"
	"sort"
)

// ErrUnknownLeaveRequestEnumValue 表示契约未声明的历史或异常存储值。
var ErrUnknownLeaveRequestEnumValue = fmt.Errorf("未知的枚举存储值")

// LeaveRequestStatus 申请单状态
// 存储值稳定，展示名称与色调不改变业务语义。
type LeaveRequestStatus string

const (
	// Draft：草稿 —— 员工可编辑或提交
	LeaveRequestStatusDraft LeaveRequestStatus = "draft"
	// Submitted：待审核 —— 等待主管处理
	LeaveRequestStatusSubmitted LeaveRequestStatus = "submitted"
	// Approved：已通过 —— 流程终止
	LeaveRequestStatusApproved LeaveRequestStatus = "approved"
	// Rejected：已驳回 —— 流程终止，可重新编辑后提交
	LeaveRequestStatusRejected LeaveRequestStatus = "rejected"
	// Withdrawn：已撤回 —— 员工主动撤回
	LeaveRequestStatusWithdrawn LeaveRequestStatus = "withdrawn"
)

// LeaveRequestStatusMember 是成员的展示投影，不参与业务判断。
type LeaveRequestStatusMember struct {
	Key         string
	Value       string
	Label       string
	Description string
	Tone        string
	Disabled    bool
	Sort        int
}

// LeaveRequestStatusMembers 按排序返回全部成员，包含已停用成员以便历史值回显。
func LeaveRequestStatusMembers() []LeaveRequestStatusMember {
	return []LeaveRequestStatusMember{
		{Key: "Draft", Value: "draft", Label: "草稿", Description: "员工可编辑或提交", Tone: "info", Disabled: false, Sort: 1},
		{Key: "Submitted", Value: "submitted", Label: "待审核", Description: "等待主管处理", Tone: "warning", Disabled: false, Sort: 2},
		{Key: "Approved", Value: "approved", Label: "已通过", Description: "流程终止", Tone: "success", Disabled: false, Sort: 3},
		{Key: "Rejected", Value: "rejected", Label: "已驳回", Description: "流程终止，可重新编辑后提交", Tone: "danger", Disabled: false, Sort: 4},
		{Key: "Withdrawn", Value: "withdrawn", Label: "已撤回", Description: "员工主动撤回", Tone: "info", Disabled: false, Sort: 5},
	}
}

// ParseLeaveRequestStatus 将存储值解析为具名枚举；未知值返回可诊断错误，不静默降级。
func ParseLeaveRequestStatus(value string) (LeaveRequestStatus, error) {
	for _, member := range LeaveRequestStatusMembers() {
		if member.Value == value {
			return LeaveRequestStatus(value), nil
		}
	}
	return LeaveRequestStatus(value), fmt.Errorf("%w: 未知的LeaveRequestStatus存储值 %v", ErrUnknownLeaveRequestEnumValue, value)
}

// Member 返回成员的展示信息；停用成员仍可回显，未知值标注为「未知」。
func (v LeaveRequestStatus) Member() LeaveRequestStatusMember {
	for _, member := range LeaveRequestStatusMembers() {
		if member.Value == string(v) {
			return member
		}
	}
	return LeaveRequestStatusMember{Key: "Unknown", Value: string(v), Label: "未知", Tone: "danger", Disabled: true}
}

// Label 返回中文名称，未知值返回带诊断信息的文案。
func (v LeaveRequestStatus) Label() string {
	member := v.Member()
	if member.Key == "Unknown" || member.Disabled {
		return member.Label + "（" + fmt.Sprint(string(v)) + "）"
	}
	return member.Label
}

// IsKnown 判断存储值是否在契约成员中。
func (v LeaveRequestStatus) IsKnown() bool {
	_, err := ParseLeaveRequestStatus(string(v))
	return err == nil
}

// ActiveLeaveRequestStatusOptions 返回未停用成员，供新增表单与查询筛选使用。
func ActiveLeaveRequestStatusOptions() []LeaveRequestStatusMember {
	result := make([]LeaveRequestStatusMember, 0)
	for _, member := range LeaveRequestStatusMembers() {
		if !member.Disabled {
			result = append(result, member)
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Sort < result[j].Sort })
	return result
}

// LeaveRequestActionSpec 描述动作的状态约束，后端动作执行前必须重新校验。
type LeaveRequestActionSpec struct {
	Name       string
	From       []string
	To         string
	Permission string
	Guard      string
	Scope      string
}

// LeaveRequestActionSpecs 是领域动作契约，供 service 层引用，不替代后端状态校验。
var LeaveRequestActionSpecs = []LeaveRequestActionSpec{
	{Name: "submit", From: []string{"Draft", "Rejected"}, To: "Submitted", Permission: "leave:request:submit", Guard: "仅申请人本人可提交，标题与天数已校验，状态为草稿或已驳回", Scope: "owner"},
	{Name: "withdraw", From: []string{"Submitted"}, To: "Withdrawn", Permission: "leave:request:withdraw", Guard: "仅申请人本人可撤回待审申请", Scope: "owner"},
	{Name: "approve", From: []string{"Submitted"}, To: "Approved", Permission: "leave:request:approve", Guard: "主管角色、数据范围覆盖本部门及以下、禁止自审", Scope: "deptAndChild"},
	{Name: "reject", From: []string{"Submitted"}, To: "Rejected", Permission: "leave:request:reject", Guard: "主管角色、数据范围覆盖本部门及以下、禁止自审、需填写驳回意见", Scope: "deptAndChild"},
}

// #endregion lambo:generated
