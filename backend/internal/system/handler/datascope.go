package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	SystemDataScopeAPIPath          = "/api/system/datascopes"
	SystemDataScopeOptionsAPIPath   = "/api/system/datascope-options"
	SystemDataScopeCurrentAPIPath   = "/api/system/datascope-current"
	SystemDataScopePermissionQuery  = model.PermissionDataScopeQuery
	SystemDataScopePermissionCreate = model.PermissionDataScopeCreate
	SystemDataScopePermissionUpdate = model.PermissionDataScopeUpdate
	SystemDataScopePermissionDelete = model.PermissionDataScopeDelete
	systemDataScopeMaxBodyBytes     = 1 << 20
)

type SystemDataScopeHandler struct {
	*Handler
	dataScopeService service.DataScopeService
}

func NewSystemDataScopeHandler(handler *Handler, svc service.DataScopeService) *SystemDataScopeHandler {
	return &SystemDataScopeHandler{Handler: handler, dataScopeService: svc}
}

// RegisterRoutes 显式接入应用权限判断；未配置时拒绝注册，避免产生公开写接口。
// 配置本质是角色属性的 upsert：POST 用于首次创建、PUT 用于修改、DELETE 重置为默认拒绝。
func (h *SystemDataScopeHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
	if router == nil || authorize == nil {
		return errors.New("注册业务路由需要路由器和权限判断函数")
	}
	router.GET(SystemDataScopeAPIPath, scopeRequire(authorize, SystemDataScopePermissionQuery), h.ListDataScopeConfig)
	router.GET(SystemDataScopeAPIPath+"/:id", scopeRequire(authorize, SystemDataScopePermissionQuery), h.GetDataScopeConfig)
	router.POST(SystemDataScopeAPIPath, scopeRequire(authorize, SystemDataScopePermissionCreate), h.CreateDataScopeConfig)
	router.PUT(SystemDataScopeAPIPath+"/:id", scopeRequire(authorize, SystemDataScopePermissionUpdate), h.UpdateDataScopeConfig)
	router.DELETE(SystemDataScopeAPIPath+"/:id", scopeRequire(authorize, SystemDataScopePermissionDelete), h.ResetDataScopeConfig)
	router.GET(SystemDataScopeOptionsAPIPath, scopeRequire(authorize, SystemDataScopePermissionQuery), h.Options)
	router.GET(SystemDataScopeCurrentAPIPath, scopeRequire(authorize, SystemDataScopePermissionQuery), h.Current)
	return nil
}

func (h *SystemDataScopeHandler) ListDataScopeConfig(ctx *gin.Context) {
	result, err := h.dataScopeService.ListDataScopeConfig(ctx.Request.Context())
	if err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *SystemDataScopeHandler) GetDataScopeConfig(ctx *gin.Context) {
	id, err := h.dataScopeRoleID(ctx)
	if err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	item, err := h.dataScopeService.GetDataScopeConfig(ctx.Request.Context(), id)
	if err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

func (h *SystemDataScopeHandler) CreateDataScopeConfig(ctx *gin.Context) {
	req, err := h.decodeDataScopePayload(ctx)
	if err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	if req.RoleID == nil {
		h.handleSystemDataScopeError(ctx, fmt.Errorf("%w: 请提供角色 ID", model.ErrDataScopeInvalid))
		return
	}
	item, err := h.dataScopeService.SetDataScopeConfig(ctx.Request.Context(), *req.RoleID, req.payload())
	if err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("新增数据范围配置", zap.String("resource", "system-datascope"), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())), zap.Uint64("roleID", *req.RoleID))
	resp.HandleSuccess(ctx, item)
}

func (h *SystemDataScopeHandler) UpdateDataScopeConfig(ctx *gin.Context) {
	id, err := h.dataScopeRoleID(ctx)
	if err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	req, err := h.decodeDataScopePayload(ctx)
	if err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	item, err := h.dataScopeService.SetDataScopeConfig(ctx.Request.Context(), id, req.payload())
	if err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("编辑数据范围配置", zap.String("resource", "system-datascope"), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())), zap.Uint64("roleID", id))
	resp.HandleSuccess(ctx, item)
}

func (h *SystemDataScopeHandler) ResetDataScopeConfig(ctx *gin.Context) {
	id, err := h.dataScopeRoleID(ctx)
	if err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	if err := h.dataScopeService.ResetDataScopeConfig(ctx.Request.Context(), id); err != nil {
		h.handleSystemDataScopeError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("重置数据范围配置", zap.String("resource", "system-datascope"), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())), zap.Uint64("roleID", id))
	resp.HandleSuccess(ctx, nil)
}

// Options 返回 Go 侧枚举单一真源，供前端下拉复用，避免前端另维护一份档位定义。
func (h *SystemDataScopeHandler) Options(ctx *gin.Context) {
	resp.HandleSuccess(ctx, h.dataScopeService.DataScopeOptions())
}

// Current 返回当前账号聚合后的数据范围快照，便于诊断「为什么看不到某条数据」。
func (h *SystemDataScopeHandler) Current(ctx *gin.Context) {
	scope := h.dataScopeService.CurrentScope(ctx.Request.Context())
	custom := scope.CustomDeptIDs
	if custom == nil {
		custom = []uint64{}
	}
	resp.HandleSuccess(ctx, gin.H{
		"actorId":       scope.ActorID,
		"dataScope":     scope.Scope,
		"dataScopeName": scope.Scope.Label(),
		"deptId":        scope.DeptID,
		"customDeptIds": custom,
	})
}

func (h *SystemDataScopeHandler) dataScopeRoleID(ctx *gin.Context) (uint64, error) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: 角色 ID 无效", model.ErrDataScopeInvalid)
	}
	return id, model.ValidateDataScopeRoleID(id)
}

// dataScopeRequest 是严格白名单解码的中间结构，roleId 仅 POST 使用。
type dataScopeRequest struct {
	RoleID    *uint64
	DataScope *model.DataScope
	DeptIDs   []uint64
}

func (r dataScopeRequest) payload() model.DataScopeConfigPayload {
	return model.DataScopeConfigPayload{DataScope: r.DataScope, DeptIDs: r.DeptIDs}
}

func (h *SystemDataScopeHandler) decodeDataScopePayload(ctx *gin.Context) (dataScopeRequest, error) {
	var fields map[string]json.RawMessage
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.ErrDataScopeInvalid)
	if ctx.ContentType() != "application/json" {
		return dataScopeRequest{}, invalid
	}
	decoder := json.NewDecoder(http.MaxBytesReader(ctx.Writer, ctx.Request.Body, systemDataScopeMaxBodyBytes))
	if err := decoder.Decode(&fields); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return dataScopeRequest{}, err
		}
		return dataScopeRequest{}, invalid
	}
	if fields == nil {
		return dataScopeRequest{}, invalid
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return dataScopeRequest{}, err
		}
		return dataScopeRequest{}, invalid
	}
	var req dataScopeRequest
	for name, value := range fields {
		switch name {
		case "roleId":
			if err := json.Unmarshal(value, &req.RoleID); err != nil || req.RoleID == nil {
				return dataScopeRequest{}, invalid
			}
		case "dataScope":
			if err := json.Unmarshal(value, &req.DataScope); err != nil || req.DataScope == nil {
				return dataScopeRequest{}, invalid
			}
		case "deptIds":
			if err := json.Unmarshal(value, &req.DeptIDs); err != nil || req.DeptIDs == nil {
				return dataScopeRequest{}, invalid
			}
		default:
			return dataScopeRequest{}, invalid
		}
	}
	return req, nil
}

func (h *SystemDataScopeHandler) handleSystemDataScopeError(ctx *gin.Context, err error) {
	var limit *http.MaxBytesError
	if h.handleIAMError(ctx, err) {
		return
	}
	switch {
	case errors.As(err, &limit):
		resp.HandleError(ctx, http.StatusRequestEntityTooLarge, 1, "请求体过大", nil)
	case errors.Is(err, model.ErrDataScopeInvalid), errors.Is(err, model.ErrDataScopeUnknown):
		resp.HandleError(ctx, http.StatusBadRequest, 1, err.Error(), nil)
	case errors.Is(err, model.ErrDataScopeNotFound):
		resp.HandleError(ctx, http.StatusNotFound, 1, "记录不存在", nil)
	default:
		h.logger.WithContext(ctx).Error("业务接口失败", zap.String("resource", "system-datascope"), zap.String("method", ctx.Request.Method), zap.Error(err))
		resp.HandleError(ctx, http.StatusInternalServerError, 1, "操作失败，请稍后重试", nil)
	}
}
