package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/backend/internal/business/model"
	"github.com/gin-gonic/gin"
)

func newPayloadContext(t *testing.T, body string) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/api/leave-requests/1", strings.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	return ctx
}

func TestDecodeLeaveRequestPayloadRejectsReadOnlyFields(t *testing.T) {
	h := &LeaveRequestHandler{}
	// 契约验收场景「普通编辑绕过状态」：PUT 请求体包含 status 时返回 400，状态不变。
	readonly := []string{
		`{"title":"申请","days":2,"status":"approved"}`,
		`{"title":"申请","days":2,"version":3}`,
		`{"title":"申请","days":2,"applicantId":9}`,
		`{"title":"申请","days":2,"deptId":9}`,
		`{"title":"申请","days":2,"approverId":9}`,
		`{"title":"申请","days":2,"submittedAt":"2026-01-01T00:00:00Z"}`,
	}
	for _, body := range readonly {
		_, err := h.decodeLeaveRequestPayload(newPayloadContext(t, body))
		if !errors.Is(err, model.ErrLeaveRequestInvalid) {
			t.Fatalf("只读字段应被拒绝（%s），得到 %v", body, err)
		}
	}
}

func TestDecodeLeaveRequestPayloadAcceptsEditableFields(t *testing.T) {
	h := &LeaveRequestHandler{}
	payload, err := h.decodeLeaveRequestPayload(newPayloadContext(t,
		`{"title":"年假申请","days":2.5,"reason":"回家"}`))
	if err != nil {
		t.Fatalf("合法提交体应通过：%v", err)
	}
	if payload.Title == nil || *payload.Title != "年假申请" || payload.Days == nil || *payload.Days != 2.5 {
		t.Fatalf("可编辑字段解析错误：%+v", payload)
	}
	if err := payload.Validate(); err != nil {
		t.Fatalf("合法提交体应通过校验：%v", err)
	}
}

func TestDecodeLeaveRequestPayloadRejectsTrailingJSON(t *testing.T) {
	h := &LeaveRequestHandler{}
	_, err := h.decodeLeaveRequestPayload(newPayloadContext(t,
		`{"title":"申请","days":2} {"title":"第二个对象"}`))
	if !errors.Is(err, model.ErrLeaveRequestInvalid) {
		t.Fatalf("尾随 JSON 应被拒绝，得到 %v", err)
	}
}

func TestDecodeActionPayload(t *testing.T) {
	h := &LeaveRequestHandler{}
	payload, err := h.decodeActionPayload(newPayloadContext(t, `{"version":4,"comment":"材料不全"}`))
	if err != nil {
		t.Fatalf("合法动作请求应通过：%v", err)
	}
	if err := payload.Validate(); err != nil {
		t.Fatalf("合法动作参数应通过校验：%v", err)
	}
	if payload.Version == nil || *payload.Version != 4 {
		t.Fatalf("版本号解析错误：%+v", payload)
	}
	for _, body := range []string{
		`{"version":1,"status":"approved"}`,
		`{"version":1,"action":"submit"}`,
		`{"version":1} {"version":2}`,
	} {
		_, err := h.decodeActionPayload(newPayloadContext(t, body))
		if !errors.Is(err, model.ErrLeaveRequestInvalid) {
			t.Fatalf("动作请求体只允许 version/comment（%s），得到 %v", body, err)
		}
	}
	missing, err := h.decodeActionPayload(newPayloadContext(t, `{"comment":"说明"}`))
	if err != nil {
		t.Fatalf("解码阶段不应强制 version：%v", err)
	}
	if err := missing.Validate(); !errors.Is(err, model.ErrLeaveRequestInvalid) {
		t.Fatalf("缺少 version 的动作应被校验拒绝，得到 %v", err)
	}
}

func TestLeaveRequestIDValidation(t *testing.T) {
	h := &LeaveRequestHandler{}
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/leave-requests/abc", nil)
	ctx.Params = gin.Params{{Key: "id", Value: "abc"}}
	if _, err := h.leaveRequestID(ctx); !errors.Is(err, model.ErrLeaveRequestInvalid) {
		t.Fatalf("非数字 ID 应被拒绝，得到 %v", err)
	}
}
