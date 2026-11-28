package model

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"

	sysmodel "github.com/Edward-Jackie/lambo/backend/internal/system/model"
)

// 说明：本文件与 docs/contracts/leave-request.json 派生的生成区保持对齐。
// 动作提交体使用 version（乐观锁）+ comment（驳回意见），不使用任何
// 普通编辑字段；状态判断只从生成区规则表读取，不在本文件复制一份。

func TestLeaveRequestPayloadValidate(t *testing.T) {
	title := "  年假申请  "
	days := 2.5
	reason := "  外出  "
	payload := LeaveRequestPayload{Title: &title, Days: &days, Reason: &reason}
	if err := payload.Validate(); err != nil {
		t.Fatalf("合法提交体应通过：%v", err)
	}
	if *payload.Title != "年假申请" || *payload.Reason != "外出" {
		t.Fatalf("应去除首尾空白，得到 %q / %q", *payload.Title, *payload.Reason)
	}

	invalidCases := []struct {
		name    string
		payload LeaveRequestPayload
	}{
		{"缺少标题", LeaveRequestPayload{Days: &days}},
		{"空白标题", LeaveRequestPayload{Title: ptrString("  "), Days: &days}},
		{"标题超长", LeaveRequestPayload{Title: ptrString(strings.Repeat("字", LeaveRequestMaxTitleLength+1)), Days: &days}},
		{"缺少天数", LeaveRequestPayload{Title: ptrString("申请")}},
		{"天数为零", LeaveRequestPayload{Title: ptrString("申请"), Days: ptrFloat(0)}},
		{"天数为负", LeaveRequestPayload{Title: ptrString("申请"), Days: ptrFloat(-1)}},
		{"天数过大", LeaveRequestPayload{Title: ptrString("申请"), Days: ptrFloat(LeaveRequestMaxDays + 1)}},
		{"天数 NaN", LeaveRequestPayload{Title: ptrString("申请"), Days: ptrFloat(math.NaN())}},
		{"天数 Inf", LeaveRequestPayload{Title: ptrString("申请"), Days: ptrFloat(math.Inf(1))}},
		{"事由超长", LeaveRequestPayload{Title: ptrString("申请"), Days: ptrFloat(1), Reason: ptrString(strings.Repeat("字", LeaveRequestMaxReasonLength+1))}},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.payload.Validate(); !errors.Is(err, ErrLeaveRequestInvalid) {
				t.Fatalf("期望参数无效错误，得到 %v", err)
			}
		})
	}

	if err := (*LeaveRequestPayload)(nil).Validate(); !errors.Is(err, ErrLeaveRequestInvalid) {
		t.Fatalf("空请求体应拒绝，得到 %v", err)
	}
}

func TestLeaveRequestPayloadApplyDefaults(t *testing.T) {
	payload := LeaveRequestPayload{Title: ptrString("申请")}
	payload.ApplyDefaults()
	if payload.Days == nil || *payload.Days != 1 {
		t.Fatalf("缺省天数应补为 1，得到 %+v", payload.Days)
	}
}

func TestLeaveRequestActionPayloadValidate(t *testing.T) {
	// version 是乐观锁必填项：缺失或为 0 时动作必须被拒绝，避免并发覆盖。
	for _, tc := range []struct {
		name    string
		payload LeaveRequestActionPayload
	}{
		{"空请求体", LeaveRequestActionPayload{}},
		{"缺少版本号", LeaveRequestActionPayload{Comment: ptrString("说明")}},
		{"版本号为零", LeaveRequestActionPayload{Version: ptrUint64(0)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := tc.payload
			if err := payload.Validate(); !errors.Is(err, ErrLeaveRequestInvalid) {
				t.Fatalf("期望参数无效错误，得到 %v", err)
			}
		})
	}
	if err := (*LeaveRequestActionPayload)(nil).Validate(); !errors.Is(err, ErrLeaveRequestInvalid) {
		t.Fatalf("nil 动作请求应拒绝，得到 %v", err)
	}

	comment := "  材料不完整  "
	payload := LeaveRequestActionPayload{Version: ptrUint64(4), Comment: &comment}
	if err := payload.Validate(); err != nil {
		t.Fatalf("带版本与驳回意见应通过：%v", err)
	}
	if *payload.Comment != "材料不完整" {
		t.Fatalf("审核意见应去除首尾空白，得到 %q", *payload.Comment)
	}
	if err := (&LeaveRequestActionPayload{Version: ptrUint64(1)}).Validate(); err != nil {
		t.Fatalf("通过/撤回不需要意见：%v", err)
	}
	long := strings.Repeat("字", LeaveRequestMaxComment+1)
	if err := (&LeaveRequestActionPayload{Version: ptrUint64(1), Comment: &long}).Validate(); !errors.Is(err, ErrLeaveRequestInvalid) {
		t.Fatalf("超长意见应被拒绝，得到 %v", err)
	}
}

func TestLeaveRequestStatusKeyValue(t *testing.T) {
	if got := LeaveRequestStatusKey("submitted"); got != "Submitted" {
		t.Fatalf("存储值到状态标识映射错误：%q", got)
	}
	if got := LeaveRequestStatusKey("unknown"); got != "" {
		t.Fatalf("未知存储值应返回空标识，得到 %q", got)
	}
	value, err := LeaveRequestStatusValue("Approved")
	if err != nil || value != "approved" {
		t.Fatalf("状态标识到存储值映射错误：%q / %v", value, err)
	}
	if _, err := LeaveRequestStatusValue("Nope"); !errors.Is(err, ErrLeaveRequestIllegalState) {
		t.Fatalf("未知状态标识应返回非法状态错误，得到 %v", err)
	}
	// 未知存储值必须可诊断，不能静默降级为草稿。
	if _, err := ParseLeaveRequestStatus("ghost"); !errors.Is(err, ErrUnknownLeaveRequestEnumValue) {
		t.Fatalf("未知枚举值应返回可诊断错误，得到 %v", err)
	}
}

func TestLeaveRequestActionRuleTable(t *testing.T) {
	expected := map[string]struct {
		permission string
		scope      string
	}{
		"submit":   {"leave:request:submit", "owner"},
		"withdraw": {"leave:request:withdraw", "owner"},
		"approve":  {"leave:request:approve", "deptAndChild"},
		"reject":   {"leave:request:reject", "deptAndChild"},
	}
	for action, want := range expected {
		got, err := LeaveRequestActionPermission(action)
		if err != nil || got != want.permission {
			t.Fatalf("动作 %s 权限码错误：%q / %v", action, got, err)
		}
		scope, err := LeaveRequestActionScope(action)
		if err != nil || scope != want.scope {
			t.Fatalf("动作 %s 数据范围策略错误：%q / %v", action, scope, err)
		}
	}
	if _, err := LeaveRequestActionPermission("unknown"); !errors.Is(err, ErrLeaveRequestIllegalState) {
		t.Fatalf("未知动作应被拒绝，得到 %v", err)
	}
	if _, err := LeaveRequestActionScope("unknown"); !errors.Is(err, ErrLeaveRequestIllegalState) {
		t.Fatalf("未知动作范围查询应被拒绝，得到 %v", err)
	}
}

// TestLeaveRequestAllowsStateMachine 覆盖契约状态机的合法与非法流转。
func TestLeaveRequestAllowsStateMachine(t *testing.T) {
	allowed := []struct {
		action, from, to string
	}{
		{"submit", "Draft", "Submitted"},
		{"submit", "Rejected", "Submitted"},
		{"withdraw", "Submitted", "Withdrawn"},
		{"approve", "Submitted", "Approved"},
		{"reject", "Submitted", "Rejected"},
	}
	for _, tc := range allowed {
		rule, err := LeaveRequestAllows(tc.action, tc.from)
		if err != nil {
			t.Fatalf("%s 应允许从 %s 执行：%v", tc.action, tc.from, err)
		}
		if rule.To != tc.to {
			t.Fatalf("%s 从 %s 的目标状态应为 %s，得到 %s", tc.action, tc.from, tc.to, rule.To)
		}
	}
	// 场景：非法状态拒绝、撤回后不可再审核、重复动作、终态不可再流转。
	rejected := []struct{ action, from string }{
		{"submit", "Approved"}, {"submit", "Withdrawn"},
		{"submit", "Submitted"}, // 重复提交
		{"withdraw", "Draft"}, {"withdraw", "Withdrawn"},
		{"approve", "Draft"}, {"approve", "Withdrawn"}, {"approve", "Approved"},
		{"reject", "Rejected"}, {"reject", "Approved"},
		{"unknown", "Draft"},
	}
	for _, tc := range rejected {
		if _, err := LeaveRequestAllows(tc.action, tc.from); !errors.Is(err, ErrLeaveRequestIllegalState) {
			t.Fatalf("%s 不应允许从 %s 执行，得到 %v", tc.action, tc.from, err)
		}
	}
}

func TestLeaveRequestFieldPolicies(t *testing.T) {
	editable := map[string]bool{}
	for _, name := range LeaveRequestEditableFields() {
		editable[name] = true
	}
	for _, name := range []string{"title", "days", "reason"} {
		if !editable[name] {
			t.Fatalf("%s 应是可编辑字段", name)
		}
	}
	// 场景：普通编辑绕过状态。只读与后端/动作策略字段绝不进入提交体。
	for _, name := range []string{"status", "applicantId", "deptId", "approverId", "version"} {
		if editable[name] {
			t.Fatalf("%s 不应进入普通编辑提交体", name)
		}
	}
	readOnly := map[string]bool{}
	for _, policy := range LeaveRequestFieldPolicies {
		readOnly[policy.Name] = policy.ReadOnly
	}
	if !readOnly["status"] || !readOnly["version"] || readOnly["title"] {
		t.Fatalf("字段策略读写标记错误：%+v", readOnly)
	}
}

func TestLeaveRequestEditableStatusKeys(t *testing.T) {
	keys := LeaveRequestEditableStatusKeys()
	if !keys["Draft"] || !keys["Rejected"] {
		t.Fatal("草稿与已驳回应允许重新编辑")
	}
	if keys["Submitted"] || keys["Approved"] || keys["Withdrawn"] {
		t.Fatal("待审核与终态不允许普通编辑")
	}
}

func TestLeaveRequestQueryValidate(t *testing.T) {
	q := LeaveRequestQuery{Page: 1, PageSize: 20}
	if err := q.Validate(); err != nil {
		t.Fatalf("合法查询应通过：%v", err)
	}
	badStatus := "unknown"
	if err := (&LeaveRequestQuery{Page: 1, PageSize: 20, Status: &badStatus}).Validate(); !errors.Is(err, ErrLeaveRequestInvalid) {
		t.Fatalf("未知状态筛选应被拒绝，得到 %v", err)
	}
	if err := (&LeaveRequestQuery{Page: 0, PageSize: 20}).Validate(); !errors.Is(err, ErrLeaveRequestInvalid) {
		t.Fatalf("页码越界应被拒绝，得到 %v", err)
	}
	if err := (&LeaveRequestQuery{Page: 1, PageSize: LeaveRequestMaxPageSize + 1}).Validate(); !errors.Is(err, ErrLeaveRequestInvalid) {
		t.Fatalf("分页大小越界应被拒绝，得到 %v", err)
	}
}

func TestValidateLeaveRequestID(t *testing.T) {
	if err := ValidateLeaveRequestID(0); !errors.Is(err, ErrLeaveRequestInvalid) {
		t.Fatalf("零 ID 应被拒绝，得到 %v", err)
	}
	// 超出 JS 安全整数上界的 ID 应拒绝，避免前端精度丢失。
	if err := ValidateLeaveRequestID(9007199254740992); !errors.Is(err, ErrLeaveRequestInvalid) {
		t.Fatalf("超出安全整数范围的 ID 应被拒绝，得到 %v", err)
	}
	if err := ValidateLeaveRequestID(1); err != nil {
		t.Fatalf("合法 ID 应通过：%v", err)
	}
}

func TestLeaveRequestStatusLabel(t *testing.T) {
	if got := LeaveRequestStatusSubmitted.Label(); got != "待审核" {
		t.Fatalf("状态中文名错误：%q", got)
	}
	if !LeaveRequestStatusDraft.IsKnown() || LeaveRequestStatus("ghost").IsKnown() {
		t.Fatal("枚举 IsKnown 判断错误")
	}
	if !strings.Contains(LeaveRequestStatus("ghost").Label(), "ghost") {
		t.Fatal("未知状态文案应带诊断信息，避免静默降级")
	}
	if len(ActiveLeaveRequestStatusOptions()) == 0 {
		t.Fatal("可用状态选项不应为空")
	}
	// 确认系统区范围快照可注入，供创建时取 DeptID。
	scope := sysmodel.WithDataScope(context.Background(), sysmodel.ScopeContext{ActorID: 1, DeptID: 9})
	if got, ok := sysmodel.DataScopeFromContext(scope); !ok || got.DeptID != 9 {
		t.Fatal("数据范围快照注入失败")
	}
}

func ptrString(v string) *string  { return &v }
func ptrFloat(v float64) *float64 { return &v }
func ptrUint64(v uint64) *uint64  { return &v }
