package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/Edward-Jackie/lambo/backend/internal/business/model"
	"github.com/Edward-Jackie/lambo/backend/internal/business/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	LeaveRequestAPIPath          = "/api/leave-requests"
	LeaveRequestPermissionQuery  = "leave:request:query"
	LeaveRequestPermissionCreate = "leave:request:create"
	LeaveRequestPermissionUpdate = "leave:request:update"
	leaveRequestMaxBodyBytes     = 1 << 20
)

var leaveRequestActions = []string{"submit", "withdraw", "approve", "reject"}

type LeaveRequestHandler struct {
	*Handler
	leaveRequestService service.LeaveRequestService
}

func NewLeaveRequestHandler(handler *Handler, svc service.LeaveRequestService) *LeaveRequestHandler {
	return &LeaveRequestHandler{Handler: handler, leaveRequestService: svc}
}

// RegisterRoutes 为每个动作静态挂载规则表声明的权限码；未配置权限判断时拒绝注册，
// 避免产生不带鉴权的公开写接口。service 执行前仍会复核状态与数据范围。
func (h *LeaveRequestHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
	if router == nil || authorize == nil {
		return errors.New("注册业务路由需要路由器和权限判断函数")
	}
	require := func(permission string) gin.HandlerFunc {
		return func(ctx *gin.Context) {
			if !authorize(ctx, permission) {
				ctx.Abort()
				resp.HandleError(ctx, http.StatusForbidden, 1, "无操作权限", nil)
				return
			}
			ctx.Next()
		}
	}
	router.GET(LeaveRequestAPIPath, require(LeaveRequestPermissionQuery), h.ListLeaveRequest)
	router.GET(LeaveRequestAPIPath+"/:id", require(LeaveRequestPermissionQuery), h.GetLeaveRequest)
	router.POST(LeaveRequestAPIPath, require(LeaveRequestPermissionCreate), h.CreateLeaveRequest)
	router.PUT(LeaveRequestAPIPath+"/:id", require(LeaveRequestPermissionUpdate), h.UpdateLeaveRequest)
	for _, action := range leaveRequestActions {
		permission, err := model.LeaveRequestActionPermission(action)
		if err != nil {
			return fmt.Errorf("动作 %s 缺少权限码：%w", action, err)
		}
		router.POST(LeaveRequestAPIPath+"/:id/"+action, require(permission), h.actionHandler(action))
	}
	return nil
}

func (h *LeaveRequestHandler) ListLeaveRequest(ctx *gin.Context) {
	query := model.LeaveRequestQuery{Page: 1, PageSize: model.LeaveRequestDefaultPageSize}
	if err := ctx.ShouldBindQuery(&query); err != nil {
		h.handleLeaveRequestError(ctx, fmt.Errorf("%w: 查询参数格式错误", model.ErrLeaveRequestInvalid))
		return
	}
	result, err := h.leaveRequestService.ListLeaveRequest(ctx.Request.Context(), query)
	if err != nil {
		h.handleLeaveRequestError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *LeaveRequestHandler) GetLeaveRequest(ctx *gin.Context) {
	id, err := h.leaveRequestID(ctx)
	if err != nil {
		h.handleLeaveRequestError(ctx, err)
		return
	}
	item, err := h.leaveRequestService.GetLeaveRequest(ctx.Request.Context(), id)
	if err != nil {
		h.handleLeaveRequestError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

func (h *LeaveRequestHandler) CreateLeaveRequest(ctx *gin.Context) {
	payload, err := h.decodeLeaveRequestPayload(ctx)
	if err != nil {
		h.handleLeaveRequestError(ctx, err)
		return
	}
	item, err := h.leaveRequestService.CreateLeaveRequest(ctx.Request.Context(), payload)
	if err != nil {
		h.handleLeaveRequestError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("新增申请草稿", zap.String("resource", "leave-request"), zap.Any("id", item.ID))
	resp.HandleSuccess(ctx, item)
}

func (h *LeaveRequestHandler) UpdateLeaveRequest(ctx *gin.Context) {
	id, err := h.leaveRequestID(ctx)
	if err != nil {
		h.handleLeaveRequestError(ctx, err)
		return
	}
	payload, err := h.decodeLeaveRequestPayload(ctx)
	if err != nil {
		h.handleLeaveRequestError(ctx, err)
		return
	}
	item, err := h.leaveRequestService.UpdateLeaveRequest(ctx.Request.Context(), id, payload)
	if err != nil {
		h.handleLeaveRequestError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("编辑申请草稿", zap.String("resource", "leave-request"), zap.Any("id", id))
	resp.HandleSuccess(ctx, item)
}

func (h *LeaveRequestHandler) actionHandler(action string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id, err := h.leaveRequestID(ctx)
		if err != nil {
			h.handleLeaveRequestError(ctx, err)
			return
		}
		payload, err := h.decodeActionPayload(ctx)
		if err != nil {
			h.handleLeaveRequestError(ctx, err)
			return
		}
		item, err := h.leaveRequestService.RunLeaveRequestAction(ctx.Request.Context(), id, action, payload)
		if err != nil {
			h.handleLeaveRequestError(ctx, err)
			return
		}
		h.logger.WithContext(ctx).Info("执行申请动作",
			zap.String("resource", "leave-request"), zap.Uint64("id", id), zap.String("action", action))
		resp.HandleSuccess(ctx, item)
	}
}

func (h *LeaveRequestHandler) leaveRequestID(ctx *gin.Context) (uint64, error) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: ID 无效", model.ErrLeaveRequestInvalid)
	}
	return id, model.ValidateLeaveRequestID(id)
}

// decodeLeaveRequestPayload 只接受契约声明为可编辑的字段。
// status / version / applicantId / deptId / approverId 属于动作或后端赋值字段，
// 出现在普通编辑提交体时直接返回 400，状态保持不变。
func (h *LeaveRequestHandler) decodeLeaveRequestPayload(ctx *gin.Context) (model.LeaveRequestPayload, error) {
	var fields map[string]json.RawMessage
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含 title、days、reason 三个可编辑字段；状态等只读字段需通过动作接口变更", model.ErrLeaveRequestInvalid)
	if ctx.ContentType() != "application/json" {
		return model.LeaveRequestPayload{}, invalid
	}
	decoder := json.NewDecoder(http.MaxBytesReader(ctx.Writer, ctx.Request.Body, leaveRequestMaxBodyBytes))
	if err := decoder.Decode(&fields); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return model.LeaveRequestPayload{}, err
		}
		return model.LeaveRequestPayload{}, invalid
	}
	if fields == nil {
		return model.LeaveRequestPayload{}, invalid
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return model.LeaveRequestPayload{}, err
		}
		return model.LeaveRequestPayload{}, invalid
	}
	var payload model.LeaveRequestPayload
	editable := map[string]bool{}
	for _, name := range model.LeaveRequestEditableFields() {
		editable[name] = true
	}
	for name, value := range fields {
		if !editable[name] {
			return model.LeaveRequestPayload{}, invalid
		}
		switch name {
		case "title":
			if err := json.Unmarshal(value, &payload.Title); err != nil || payload.Title == nil {
				return model.LeaveRequestPayload{}, invalid
			}
		case "days":
			if err := json.Unmarshal(value, &payload.Days); err != nil || payload.Days == nil {
				return model.LeaveRequestPayload{}, invalid
			}
		case "reason":
			if err := json.Unmarshal(value, &payload.Reason); err != nil {
				return model.LeaveRequestPayload{}, invalid
			}
		default:
			return model.LeaveRequestPayload{}, invalid
		}
	}
	return payload, nil
}

func (h *LeaveRequestHandler) decodeActionPayload(ctx *gin.Context) (model.LeaveRequestActionPayload, error) {
	var fields map[string]json.RawMessage
	invalid := fmt.Errorf("%w: 动作请求体必须是合法的 JSON 对象，且只能包含 version 与 comment", model.ErrLeaveRequestInvalid)
	if ctx.ContentType() != "application/json" {
		return model.LeaveRequestActionPayload{}, invalid
	}
	decoder := json.NewDecoder(http.MaxBytesReader(ctx.Writer, ctx.Request.Body, leaveRequestMaxBodyBytes))
	if err := decoder.Decode(&fields); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return model.LeaveRequestActionPayload{}, err
		}
		return model.LeaveRequestActionPayload{}, invalid
	}
	if fields == nil {
		return model.LeaveRequestActionPayload{}, invalid
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return model.LeaveRequestActionPayload{}, err
		}
		return model.LeaveRequestActionPayload{}, invalid
	}
	var payload model.LeaveRequestActionPayload
	for name, value := range fields {
		switch name {
		case "version":
			if err := json.Unmarshal(value, &payload.Version); err != nil || payload.Version == nil {
				return model.LeaveRequestActionPayload{}, invalid
			}
		case "comment":
			if err := json.Unmarshal(value, &payload.Comment); err != nil {
				return model.LeaveRequestActionPayload{}, invalid
			}
		default:
			return model.LeaveRequestActionPayload{}, invalid
		}
	}
	return payload, nil
}

func (h *LeaveRequestHandler) handleLeaveRequestError(ctx *gin.Context, err error) {
	var limit *http.MaxBytesError
	switch {
	case errors.As(err, &limit):
		resp.HandleError(ctx, http.StatusRequestEntityTooLarge, 1, "请求体过大", nil)
	case errors.Is(err, model.ErrLeaveRequestInvalid):
		resp.HandleError(ctx, http.StatusBadRequest, 1, err.Error(), nil)
	case errors.Is(err, model.ErrLeaveRequestForbidden):
		resp.HandleError(ctx, http.StatusForbidden, 1, err.Error(), nil)
	case errors.Is(err, model.ErrLeaveRequestNotFound):
		resp.HandleError(ctx, http.StatusNotFound, 1, "记录不存在", nil)
	case errors.Is(err, model.ErrLeaveRequestConflict), errors.Is(err, model.ErrLeaveRequestIllegalState):
		resp.HandleError(ctx, http.StatusConflict, 1, err.Error(), nil)
	default:
		h.logger.WithContext(ctx).Error("流程接口失败", zap.String("resource", "leave-request"),
			zap.String("method", ctx.Request.Method), zap.Error(err))
		resp.HandleError(ctx, http.StatusInternalServerError, 1, "操作失败，请稍后重试", nil)
	}
}
