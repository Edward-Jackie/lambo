package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Edward-Jackie/lambo/backend/internal/business/model"
	sysmodel "github.com/Edward-Jackie/lambo/backend/internal/system/model"
)

// fakeLeaveRequestRepository 让九个验收场景无需真实 PostgreSQL 也能复现。
type fakeLeaveRequestRepository struct {
	item       *model.LeaveRequest
	within     bool
	runErr     error
	lastFrom   string
	lastTo     string
	lastValues map[string]interface{}
	lastExpect uint64
}

func (f *fakeLeaveRequestRepository) ListLeaveRequest(context.Context, model.LeaveRequestQuery) (*model.LeaveRequestPage, error) {
	return &model.LeaveRequestPage{Items: []model.LeaveRequest{}}, nil
}
func (f *fakeLeaveRequestRepository) GetLeaveRequest(_ context.Context, _ uint64) (*model.LeaveRequest, error) {
	if f.item == nil {
		return nil, model.ErrLeaveRequestNotFound
	}
	copy := *f.item
	return &copy, nil
}
func (f *fakeLeaveRequestRepository) CreateLeaveRequest(_ context.Context, item *model.LeaveRequest) error {
	item.ID = 1
	copy := *item
	f.item = &copy
	return nil
}
func (f *fakeLeaveRequestRepository) UpdateLeaveRequest(_ context.Context, _ uint64, payload model.LeaveRequestPayload) (*model.LeaveRequest, error) {
	if f.item == nil {
		return nil, model.ErrLeaveRequestNotFound
	}
	f.item.Title = *payload.Title
	f.item.Days = *payload.Days
	f.item.Reason = payload.Reason
	f.item.Version++
	copy := *f.item
	return &copy, nil
}
func (f *fakeLeaveRequestRepository) RunLeaveRequestAction(_ context.Context, _ uint64, expected uint64, from, to string, values map[string]interface{}) (*model.LeaveRequest, error) {
	if f.runErr != nil {
		return nil, f.runErr
	}
	f.lastFrom, f.lastTo, f.lastExpect, f.lastValues = from, to, expected, values
	f.item.Status = model.LeaveRequestStatus(to)
	f.item.Version++
	copy := *f.item
	return &copy, nil
}
func (f *fakeLeaveRequestRepository) LeaveRequestWithinScope(context.Context, uint64) (bool, error) {
	return f.within, nil
}
func (f *fakeLeaveRequestRepository) LeaveRequestStats(context.Context) (model.LeaveRequestStats, error) {
	return model.LeaveRequestStats{}, nil
}

func testActorContext(actorID, deptID uint64) context.Context {
	ctx := sysmodel.WithActor(context.Background(), actorID)
	return sysmodel.WithDataScope(ctx, sysmodel.ScopeContext{
		ActorID: actorID, Scope: sysmodel.DataScopeDeptAndChild, DeptID: deptID,
	})
}

func draftItem(status model.LeaveRequestStatus, applicant uint64, version uint64) *model.LeaveRequest {
	title := "年假申请"
	days := 2.0
	return &model.LeaveRequest{
		ID: 1, Title: title, Days: days, Status: status,
		ApplicantID: applicant, DeptID: 7, Version: version,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}

func newTestService(item *model.LeaveRequest, within bool, runErr error) (LeaveRequestService, *fakeLeaveRequestRepository) {
	repo := &fakeLeaveRequestRepository{item: item, within: within, runErr: runErr}
	return NewLeaveRequestService(NewService(nil), repo), repo
}

func actionPayload(version uint64, comment *string) model.LeaveRequestActionPayload {
	v := version
	return model.LeaveRequestActionPayload{Version: &v, Comment: comment}
}

func TestSubmitDraftSuccess(t *testing.T) {
	svc, repo := newTestService(draftItem(model.LeaveRequestStatusDraft, 1, 1), true, nil)
	item, err := svc.RunLeaveRequestAction(testActorContext(1, 7), 1, "submit", actionPayload(1, nil))
	if err != nil {
		t.Fatalf("员工提交草稿应成功：%v", err)
	}
	if item.Status != model.LeaveRequestStatusSubmitted || item.Version != 2 {
		t.Fatalf("状态或版本未正确流转：%s / %d", item.Status, item.Version)
	}
	if repo.lastFrom != "draft" || repo.lastTo != "submitted" || repo.lastExpect != 1 {
		t.Fatalf("条件更新参数错误：%s -> %s @%d", repo.lastFrom, repo.lastTo, repo.lastExpect)
	}
	if _, ok := repo.lastValues["submitted_at"]; !ok {
		t.Fatal("提交动作应写入提交时间")
	}
}

func TestSubmitByOtherIsForbidden(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusDraft, 1, 1), true, nil)
	_, err := svc.RunLeaveRequestAction(testActorContext(2, 7), 1, "submit", actionPayload(1, nil))
	if !errors.Is(err, model.ErrLeaveRequestForbidden) {
		t.Fatalf("非本人提交应返回 403，得到 %v", err)
	}
}

func TestIllegalStateRejected(t *testing.T) {
	for _, status := range []model.LeaveRequestStatus{
		model.LeaveRequestStatusApproved, model.LeaveRequestStatusWithdrawn,
	} {
		svc, _ := newTestService(draftItem(status, 1, 1), true, nil)
		_, err := svc.RunLeaveRequestAction(testActorContext(1, 7), 1, "submit", actionPayload(1, nil))
		if !errors.Is(err, model.ErrLeaveRequestConflict) {
			t.Fatalf("对 %s 提交应返回冲突，得到 %v", status, err)
		}
	}
}

func TestWithdrawTerminalRejected(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusApproved, 1, 1), true, nil)
	_, err := svc.RunLeaveRequestAction(testActorContext(1, 7), 1, "withdraw", actionPayload(1, nil))
	if !errors.Is(err, model.ErrLeaveRequestConflict) {
		t.Fatalf("终态不可撤回，得到 %v", err)
	}
}

func TestSelfApprovalRejected(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusSubmitted, 1, 1), true, nil)
	_, err := svc.RunLeaveRequestAction(testActorContext(1, 7), 1, "approve", actionPayload(1, nil))
	if !errors.Is(err, model.ErrLeaveRequestForbidden) {
		t.Fatalf("自审应返回 403，得到 %v", err)
	}
}

func TestCrossDeptApprovalRejected(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusSubmitted, 1, 1), false, nil)
	_, err := svc.RunLeaveRequestAction(testActorContext(2, 99), 1, "approve", actionPayload(1, nil))
	if !errors.Is(err, model.ErrLeaveRequestForbidden) {
		t.Fatalf("越部门审核应返回 403，得到 %v", err)
	}
}

func TestRejectRequiresComment(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusSubmitted, 1, 1), true, nil)
	_, err := svc.RunLeaveRequestAction(testActorContext(2, 7), 1, "reject", actionPayload(1, nil))
	if !errors.Is(err, model.ErrLeaveRequestInvalid) {
		t.Fatalf("驳回缺意见应返回参数错误，得到 %v", err)
	}
	comment := "材料不完整"
	item, err := svc.RunLeaveRequestAction(testActorContext(2, 7), 1, "reject", actionPayload(1, &comment))
	if err != nil {
		t.Fatalf("带意见的驳回应成功：%v", err)
	}
	if item.Status != model.LeaveRequestStatusRejected {
		t.Fatalf("驳回后状态错误：%s", item.Status)
	}
}

func TestVersionMismatchRejected(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusDraft, 1, 3), true, nil)
	_, err := svc.RunLeaveRequestAction(testActorContext(1, 7), 1, "submit", actionPayload(2, nil))
	if !errors.Is(err, model.ErrLeaveRequestConflict) {
		t.Fatalf("版本不匹配应返回冲突，得到 %v", err)
	}
}

func TestConcurrentUpdateRejected(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusSubmitted, 1, 1), true, model.ErrLeaveRequestConflict)
	_, err := svc.RunLeaveRequestAction(testActorContext(2, 7), 1, "approve", actionPayload(1, nil))
	if !errors.Is(err, model.ErrLeaveRequestConflict) {
		t.Fatalf("并发条件更新失败应返回冲突且状态不回退，得到 %v", err)
	}
}

func TestResubmitAfterReject(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusRejected, 1, 4), true, nil)
	item, err := svc.RunLeaveRequestAction(testActorContext(1, 7), 1, "submit", actionPayload(4, nil))
	if err != nil {
		t.Fatalf("已驳回申请应可重新提交：%v", err)
	}
	if item.Status != model.LeaveRequestStatusSubmitted || item.Version != 5 {
		t.Fatalf("重新提交后的状态或版本错误：%s / %d", item.Status, item.Version)
	}
}

func TestApproveWritesApprover(t *testing.T) {
	svc, repo := newTestService(draftItem(model.LeaveRequestStatusSubmitted, 1, 2), true, nil)
	item, err := svc.RunLeaveRequestAction(testActorContext(9, 7), 1, "approve", actionPayload(2, nil))
	if err != nil {
		t.Fatalf("主管通过本部门申请应成功：%v", err)
	}
	if item.Status != model.LeaveRequestStatusApproved {
		t.Fatalf("通过后状态错误：%s", item.Status)
	}
	if repo.lastValues["approver_id"] != uint64(9) {
		t.Fatalf("审核人未由后端写入：%v", repo.lastValues["approver_id"])
	}
}

func TestMissingActorRejected(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusDraft, 1, 1), true, nil)
	_, err := svc.RunLeaveRequestAction(context.Background(), 1, "submit", actionPayload(1, nil))
	if !errors.Is(err, model.ErrLeaveRequestForbidden) {
		t.Fatalf("缺少账号上下文应默认拒绝，得到 %v", err)
	}
}

func TestUnknownActionRejected(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusDraft, 1, 1), true, nil)
	_, err := svc.RunLeaveRequestAction(testActorContext(1, 7), 1, "unknown", actionPayload(1, nil))
	if !errors.Is(err, model.ErrLeaveRequestInvalid) {
		t.Fatalf("未知动作应被拒绝，得到 %v", err)
	}
}

func TestCreateWritesBackendFields(t *testing.T) {
	svc, repo := newTestService(nil, true, nil)
	title := "出差申请"
	days := 3.0
	item, err := svc.CreateLeaveRequest(testActorContext(5, 7), model.LeaveRequestPayload{Title: &title, Days: &days})
	if err != nil {
		t.Fatalf("创建草稿应成功：%v", err)
	}
	if item.ApplicantID != 5 || item.DeptID != 7 || item.Version != 1 {
		t.Fatalf("申请人/部门/版本应由后端写入：%d / %d / %d", item.ApplicantID, item.DeptID, item.Version)
	}
	if item.Status != model.LeaveRequestStatusDraft {
		t.Fatalf("新建应为草稿：%s", item.Status)
	}
	if repo.item == nil {
		t.Fatal("创建结果未写入仓储")
	}
}

func TestUpdateRejectsTerminalState(t *testing.T) {
	svc, _ := newTestService(draftItem(model.LeaveRequestStatusApproved, 1, 2), true, nil)
	title, days := "修改", 4.0
	_, err := svc.UpdateLeaveRequest(testActorContext(1, 7), 1, model.LeaveRequestPayload{Title: &title, Days: &days})
	if !errors.Is(err, model.ErrLeaveRequestConflict) {
		t.Fatalf("终态不允许普通编辑，得到 %v", err)
	}
}
