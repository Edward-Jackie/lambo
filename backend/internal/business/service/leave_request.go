// 手写业务 service：状态流转、归属、数据范围、自审与并发冲突集中在此处判断，
// 状态规则表与枚举来自契约生成区，不在 service 里复制判断逻辑。
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Edward-Jackie/lambo/backend/internal/business/model"
	"github.com/Edward-Jackie/lambo/backend/internal/business/repository"
	sysmodel "github.com/Edward-Jackie/lambo/backend/internal/system/model"
)

type LeaveRequestService interface {
	ListLeaveRequest(ctx context.Context, query model.LeaveRequestQuery) (*model.LeaveRequestPage, error)
	GetLeaveRequest(ctx context.Context, id uint64) (*model.LeaveRequest, error)
	CreateLeaveRequest(ctx context.Context, payload model.LeaveRequestPayload) (*model.LeaveRequest, error)
	UpdateLeaveRequest(ctx context.Context, id uint64, payload model.LeaveRequestPayload) (*model.LeaveRequest, error)
	RunLeaveRequestAction(ctx context.Context, id uint64, action string, payload model.LeaveRequestActionPayload) (*model.LeaveRequest, error)
}

type leaveRequestService struct {
	*Service
	leaveRequestRepository repository.LeaveRequestRepository
}

func NewLeaveRequestService(service *Service, repo repository.LeaveRequestRepository) LeaveRequestService {
	return &leaveRequestService{Service: service, leaveRequestRepository: repo}
}

// leaveRequestActor 从请求上下文读取后端鉴权后的账号与部门快照，
// 绝不接受前端传入的 applicantId / deptId。缺少账号时默认拒绝。
type leaveRequestActorInfo struct {
	ID     uint64
	DeptID uint64
}

func leaveRequestActor(ctx context.Context) (leaveRequestActorInfo, error) {
	id := sysmodel.ActorID(ctx)
	if id == 0 {
		return leaveRequestActorInfo{}, fmt.Errorf("%w: 缺少当前账号，拒绝写入", model.ErrLeaveRequestForbidden)
	}
	info := leaveRequestActorInfo{ID: id}
	if scope, ok := sysmodel.DataScopeFromContext(ctx); ok {
		info.DeptID = scope.DeptID
	}
	return info, nil
}

func (s *leaveRequestService) ListLeaveRequest(ctx context.Context, query model.LeaveRequestQuery) (*model.LeaveRequestPage, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.leaveRequestRepository.ListLeaveRequest(ctx, query)
}

func (s *leaveRequestService) GetLeaveRequest(ctx context.Context, id uint64) (*model.LeaveRequest, error) {
	if err := model.ValidateLeaveRequestID(id); err != nil {
		return nil, err
	}
	// 详情同样经过后端数据范围过滤，避免绕过列表直接按 ID 越权读取。
	within, err := s.leaveRequestRepository.LeaveRequestWithinScope(ctx, id)
	if err != nil {
		return nil, err
	}
	if !within {
		return nil, fmt.Errorf("%w: 该申请不在当前数据范围内", model.ErrLeaveRequestForbidden)
	}
	return s.leaveRequestRepository.GetLeaveRequest(ctx, id)
}

func (s *leaveRequestService) CreateLeaveRequest(ctx context.Context, payload model.LeaveRequestPayload) (*model.LeaveRequest, error) {
	actor, err := leaveRequestActor(ctx)
	if err != nil {
		return nil, err
	}
	payload.ApplyDefaults()
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	item := &model.LeaveRequest{
		Title:       *payload.Title,
		Days:        *payload.Days,
		Reason:      payload.Reason,
		Status:      model.LeaveRequestStatusDraft,
		ApplicantID: actor.ID,
		DeptID:      actor.DeptID,
		Version:     1,
	}
	if err := s.leaveRequestRepository.CreateLeaveRequest(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *leaveRequestService) UpdateLeaveRequest(ctx context.Context, id uint64, payload model.LeaveRequestPayload) (*model.LeaveRequest, error) {
	actor, err := leaveRequestActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := model.ValidateLeaveRequestID(id); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	item, err := s.leaveRequestRepository.GetLeaveRequest(ctx, id)
	if err != nil {
		return nil, err
	}
	if item.ApplicantID != actor.ID {
		return nil, fmt.Errorf("%w: 只能编辑本人提交的申请", model.ErrLeaveRequestForbidden)
	}
	key := model.LeaveRequestStatusKey(string(item.Status))
	if !model.LeaveRequestEditableStatusKeys()[key] {
		return nil, fmt.Errorf("%w: 当前状态不允许普通编辑，请通过动作接口处理", model.ErrLeaveRequestConflict)
	}
	return s.leaveRequestRepository.UpdateLeaveRequest(ctx, id, payload)
}

// RunLeaveRequestAction 是四个动作的唯一执行入口。
// 校验顺序：参数 → 当前记录 → 状态规则 → 归属/自审/数据范围 → 驳回意见 → 版本号 → 条件更新。
// 权限码由路由中间件按规则表静态挂载，执行前此处仍复核状态与范围（纵深防御）。
func (s *leaveRequestService) RunLeaveRequestAction(ctx context.Context, id uint64, action string, payload model.LeaveRequestActionPayload) (*model.LeaveRequest, error) {
	actor, err := leaveRequestActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := model.ValidateLeaveRequestID(id); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	if _, err := model.LeaveRequestActionPermission(action); err != nil {
		return nil, fmt.Errorf("%w: %v", model.ErrLeaveRequestInvalid, err)
	}
	item, err := s.leaveRequestRepository.GetLeaveRequest(ctx, id)
	if err != nil {
		return nil, err
	}
	key := model.LeaveRequestStatusKey(string(item.Status))
	if key == "" {
		return nil, fmt.Errorf("%w: 申请状态 %q 未在契约中登记", model.ErrLeaveRequestConflict, string(item.Status))
	}
	rule, err := model.LeaveRequestAllows(action, key)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", model.ErrLeaveRequestConflict, err)
	}
	to, err := model.LeaveRequestStatusValue(rule.To)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", model.ErrLeaveRequestConflict, err)
	}

	switch rule.Scope {
	case "owner":
		if item.ApplicantID != actor.ID {
			return nil, fmt.Errorf("%w: 只能操作本人提交的申请", model.ErrLeaveRequestForbidden)
		}
	case "deptAndChild":
		if item.ApplicantID == actor.ID {
			return nil, fmt.Errorf("%w: 不能审核本人提交的申请", model.ErrLeaveRequestForbidden)
		}
		within, err := s.leaveRequestRepository.LeaveRequestWithinScope(ctx, id)
		if err != nil {
			return nil, err
		}
		if !within {
			return nil, fmt.Errorf("%w: 该申请不在当前数据范围内，禁止跨部门审核", model.ErrLeaveRequestForbidden)
		}
	default:
		return nil, fmt.Errorf("%w: 动作 %s 的数据范围策略 %q 未实现", model.ErrLeaveRequestConflict, action, rule.Scope)
	}

	if action == "reject" && (payload.Comment == nil || *payload.Comment == "") {
		return nil, fmt.Errorf("%w: 驳回必须填写审核意见", model.ErrLeaveRequestInvalid)
	}
	if *payload.Version != item.Version {
		return nil, fmt.Errorf("%w: 版本号不匹配，请刷新后重试", model.ErrLeaveRequestConflict)
	}

	now := time.Now()
	values := map[string]interface{}{}
	switch action {
	case "submit":
		values["submitted_at"] = now
	case "withdraw":
		// 已撤回为终态，不写额外字段。
	case "approve", "reject":
		values["approver_id"] = actor.ID
		values["approved_at"] = now
		if action == "reject" {
			values["approver_comment"] = *payload.Comment
		} else {
			values["approver_comment"] = nil
		}
	}
	return s.leaveRequestRepository.RunLeaveRequestAction(ctx, id, item.Version, string(item.Status), to, values)
}
