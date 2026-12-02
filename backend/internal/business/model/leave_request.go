// 手写业务模型：与 leave_request_enum.go / leave_request_contract.go 的生成区分开。
// 生成区提供具名状态枚举、动作规则表与字段策略，本文件只定义持久化实体、
// 请求/查询投影与输入校验，不复制状态判断规则。
package model

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
)

const (
	LeaveRequestDefaultPageSize = pagination.DefaultSize
	LeaveRequestMaxPageSize     = pagination.MaxSize
	LeaveRequestMaxPage         = pagination.MaxPage
	LeaveRequestMaxTitleLength  = 128
	LeaveRequestMaxReasonLength = 500
	LeaveRequestMaxDays         = 365
	LeaveRequestMaxComment      = 500
)

var (
	ErrLeaveRequestInvalid   = errors.New("参数无效")
	ErrLeaveRequestNotFound  = errors.New("记录不存在")
	ErrLeaveRequestForbidden = errors.New("无操作权限")
	ErrLeaveRequestConflict  = errors.New("状态或版本冲突")
)

// LeaveRequest 是部门申请审批的持久化实体。状态字段使用契约派生的具名枚举，
// 申请人/部门/审核人/版本号均为后端赋值字段，不进入普通编辑提交体。
type LeaveRequest struct {
	ID          uint64             `json:"id" gorm:"primaryKey"`
	Title       string             `json:"title" gorm:"column:title;not null;size:128;index"`
	Days        float64            `json:"days" gorm:"column:days;not null"`
	Reason      *string            `json:"reason,omitempty" gorm:"column:reason;size:500"`
	Status      LeaveRequestStatus `json:"status" gorm:"column:status;not null;size:32;default:draft;index"`
	ApplicantID uint64             `json:"applicantId" gorm:"column:applicant_id;not null;index"`
	DeptID      uint64             `json:"deptId" gorm:"column:dept_id;not null;default:0;index"`
	ApproverID  *uint64            `json:"approverId,omitempty" gorm:"column:approver_id;index"`
	// 驳回意见由审核动作写入，普通编辑不可修改。
	ApproverComment *string    `json:"approverComment,omitempty" gorm:"column:approver_comment;size:500"`
	SubmittedAt     *time.Time `json:"submittedAt,omitempty" gorm:"column:submitted_at"`
	ApprovedAt      *time.Time `json:"approvedAt,omitempty" gorm:"column:approved_at"`
	Version         uint64     `json:"version" gorm:"column:version;not null;default:1"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

func (m *LeaveRequest) TableName() string { return "leave_request" }

// LeaveRequestPayload 只接收可编辑字段。status / applicantId / deptId /
// approverId / version 由生成区的字段策略声明为只读或后端赋值，handler 白名单
// 会拒绝任何试图通过普通 PUT 指定它们的请求。
type LeaveRequestPayload struct {
	Title  *string  `json:"title"`
	Days   *float64 `json:"days"`
	Reason *string  `json:"reason"`
}

type LeaveRequestQuery struct {
	Page     int     `form:"page"`
	PageSize int     `form:"pageSize"`
	Title    *string `form:"title"`
	Status   *string `form:"status"`
	Mine     *bool   `form:"mine"`
}

type LeaveRequestStats struct {
	// Pending 是当前账号数据范围内待审核的申请数，流转后随列表一起刷新。
	Pending int64 `json:"pending"`
	// Mine 是当前账号提交的申请总数。
	Mine int64 `json:"mine"`
	// Draft 是当前账号仍在草稿状态的申请数。
	Draft int64 `json:"draft"`
}

type LeaveRequestPage struct {
	Items []LeaveRequest    `json:"items"`
	Total int64             `json:"total"`
	Stats LeaveRequestStats `json:"stats"`
}

// LeaveRequestActionPayload 是动作接口的输入。version 用于乐观锁条件更新，
// comment 仅在驳回动作必填。
type LeaveRequestActionPayload struct {
	Version *uint64 `json:"version"`
	Comment *string `json:"comment"`
}

func (p *LeaveRequestPayload) ApplyDefaults() {
	if p.Days == nil {
		value := float64(1)
		p.Days = &value
	}
}

func (p *LeaveRequestPayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrLeaveRequestInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.Title == nil {
		return invalid("请提供申请标题")
	}
	value := strings.TrimSpace(*p.Title)
	p.Title = &value
	if value == "" {
		return invalid("请输入申请标题")
	}
	if len(utf16.Encode([]rune(value))) > LeaveRequestMaxTitleLength {
		return invalid("申请标题超出最大长度")
	}
	if p.Days == nil {
		return invalid("请提供申请天数")
	}
	days := *p.Days
	if math.IsNaN(days) || math.IsInf(days, 0) || days <= 0 || days > LeaveRequestMaxDays {
		return invalid("申请天数必须为 0 到 365 之间的正数")
	}
	if p.Reason != nil {
		reason := strings.TrimSpace(*p.Reason)
		p.Reason = &reason
		if len(utf16.Encode([]rune(reason))) > LeaveRequestMaxReasonLength {
			return invalid("申请事由超出最大长度")
		}
	}
	return nil
}

func (q *LeaveRequestQuery) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrLeaveRequestInvalid, message) }
	if q == nil {
		return invalid("缺少查询参数")
	}
	if err := pagination.Validate(q.Page, q.PageSize, ErrLeaveRequestInvalid); err != nil {
		return err
	}
	if q.Title != nil {
		value := strings.TrimSpace(*q.Title)
		q.Title = &value
		if len(utf16.Encode([]rune(value))) > LeaveRequestMaxTitleLength {
			return invalid("申请标题超出最大长度")
		}
		if value == "" {
			q.Title = nil
		}
	}
	if q.Status != nil {
		status, err := ParseLeaveRequestStatus(*q.Status)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrLeaveRequestInvalid, err)
		}
		value := string(status)
		q.Status = &value
	}
	return nil
}

func (p *LeaveRequestActionPayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrLeaveRequestInvalid, message) }
	if p == nil || p.Version == nil || *p.Version == 0 {
		return invalid("请提供记录版本号")
	}
	if p.Comment != nil {
		comment := strings.TrimSpace(*p.Comment)
		p.Comment = &comment
		if len(utf16.Encode([]rune(comment))) > LeaveRequestMaxComment {
			return invalid("审核意见超出最大长度")
		}
	}
	return nil
}

func ValidateLeaveRequestID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: ID 无效", ErrLeaveRequestInvalid)
	}
	return nil
}

// LeaveRequestStatusKey 把存储值映射为契约状态标识（Draft / Submitted / ...）。
// 生成区的动作规则表以稳定标识声明 from/to，存储值不参与业务判断。
func LeaveRequestStatusKey(value string) string {
	for _, member := range LeaveRequestStatusMembers() {
		if member.Value == value {
			return member.Key
		}
	}
	return ""
}

// LeaveRequestStatusValue 把契约状态标识映射回稳定存储值。
func LeaveRequestStatusValue(key string) (string, error) {
	for _, member := range LeaveRequestStatusMembers() {
		if member.Key == key {
			return member.Value, nil
		}
	}
	return "", fmt.Errorf("%w: 未知的状态标识 %s", ErrLeaveRequestIllegalState, key)
}

// LeaveRequestActionPermission 从规则表读取动作权限码，避免在 handler 里复制一份。
func LeaveRequestActionPermission(action string) (string, error) {
	for _, rule := range LeaveRequestActionRules {
		if rule.Name == action {
			return rule.Permission, nil
		}
	}
	return "", fmt.Errorf("%w: 未知动作 %s", ErrLeaveRequestIllegalState, action)
}

// LeaveRequestActionScope 从规则表读取动作的数据范围约束。
func LeaveRequestActionScope(action string) (string, error) {
	for _, rule := range LeaveRequestActionRules {
		if rule.Name == action {
			return rule.Scope, nil
		}
	}
	return "", fmt.Errorf("%w: 未知动作 %s", ErrLeaveRequestIllegalState, action)
}

// LeaveRequestEditableStatusKeys 返回允许普通编辑的状态标识。
// 草稿与已驳回可重新编辑，其余状态只能通过动作变更。
func LeaveRequestEditableStatusKeys() map[string]bool {
	return map[string]bool{"Draft": true, "Rejected": true}
}
