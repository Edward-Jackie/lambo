// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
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
	SystemDeptAPIPath          = "/api/system/depts"
	SystemDeptTreeAPIPath      = "/api/system/dept-tree"
	SystemDeptPermissionQuery  = model.PermissionDeptQuery
	SystemDeptPermissionCreate = model.PermissionDeptCreate
	SystemDeptPermissionUpdate = model.PermissionDeptUpdate
	SystemDeptPermissionDelete = model.PermissionDeptDelete
	systemDeptMaxBodyBytes     = 1 << 20
)

// InjectDataScope 从 gin context 读取当前账号，把后端计算的数据范围快照注入请求 context。
// 这是导出的公共入口：业务模块在鉴权后（RequireSession 之后）调用，或作为 group 中间件挂载，
// 使 repository.ApplyDataScope 拿到可信范围；范围来自 loadAccess，不接受前端参数。
// 未注入时 ApplyDataScope 按「默认拒绝」退化为仅本人。
func InjectDataScope(ctx *gin.Context) {
	if account := currentAccount(ctx); account != nil {
		ctx.Request = ctx.Request.WithContext(model.WithDataScope(ctx.Request.Context(), account.PermissionScope(model.RequiredCode(ctx.Request.Context()))))
	}
}

// scopeRequire 是部门、岗位、数据范围三个模块共用的权限闭包。
// 鉴权通过后把当前账号的数据范围快照注入请求 context，供 repository.ApplyDataScope
// 在后端执行过滤；范围来自登录时 loadAccess 的计算结果，不接受前端参数。
func scopeRequire(authorize func(*gin.Context, string) bool, permission string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !authorize(ctx, permission) {
			ctx.Abort()
			resp.HandleError(ctx, http.StatusForbidden, 1, "无操作权限", nil)
			return
		}
		InjectDataScope(ctx)
		ctx.Next()
	}
}

type SystemDeptHandler struct {
	*Handler
	systemDeptService service.SystemDeptService
}

func NewSystemDeptHandler(handler *Handler, svc service.SystemDeptService) *SystemDeptHandler {
	return &SystemDeptHandler{Handler: handler, systemDeptService: svc}
}

// RegisterRoutes 显式接入应用权限判断；未配置时拒绝注册，避免产生公开写接口。
func (h *SystemDeptHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
	if router == nil || authorize == nil {
		return errors.New("注册业务路由需要路由器和权限判断函数")
	}
	router.GET(SystemDeptAPIPath, scopeRequire(authorize, SystemDeptPermissionQuery), h.ListSystemDept)
	router.GET(SystemDeptTreeAPIPath, scopeRequire(authorize, SystemDeptPermissionQuery), h.TreeSystemDept)
	router.GET(SystemDeptAPIPath+"/:id", scopeRequire(authorize, SystemDeptPermissionQuery), h.GetSystemDept)
	router.POST(SystemDeptAPIPath, scopeRequire(authorize, SystemDeptPermissionCreate), h.CreateSystemDept)
	router.PUT(SystemDeptAPIPath+"/:id", scopeRequire(authorize, SystemDeptPermissionUpdate), h.UpdateSystemDept)
	router.DELETE(SystemDeptAPIPath+"/:id", scopeRequire(authorize, SystemDeptPermissionDelete), h.DeleteSystemDept)
	return nil
}

func (h *SystemDeptHandler) ListSystemDept(ctx *gin.Context) {
	query := model.SystemDeptQuery{}
	if err := ctx.ShouldBindQuery(&query); err != nil {
		h.handleSystemDeptError(ctx, fmt.Errorf("%w: 查询参数格式错误", model.ErrSystemDeptInvalid))
		return
	}
	result, err := h.systemDeptService.ListSystemDept(ctx.Request.Context(), query)
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *SystemDeptHandler) TreeSystemDept(ctx *gin.Context) {
	result, err := h.systemDeptService.TreeSystemDept(ctx.Request.Context())
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *SystemDeptHandler) GetSystemDept(ctx *gin.Context) {
	id, err := h.systemDeptID(ctx)
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	item, err := h.systemDeptService.GetSystemDept(ctx.Request.Context(), id)
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

func (h *SystemDeptHandler) CreateSystemDept(ctx *gin.Context) {
	payload, err := h.decodeSystemDeptPayload(ctx)
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	item, err := h.systemDeptService.CreateSystemDept(ctx.Request.Context(), payload)
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("新增业务记录", zap.String("resource", "system-dept"), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())), zap.Any("id", item.ID))
	resp.HandleSuccess(ctx, item)
}

func (h *SystemDeptHandler) UpdateSystemDept(ctx *gin.Context) {
	id, err := h.systemDeptID(ctx)
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	payload, err := h.decodeSystemDeptPayload(ctx)
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	item, err := h.systemDeptService.UpdateSystemDept(ctx.Request.Context(), id, payload)
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("编辑业务记录", zap.String("resource", "system-dept"), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())), zap.Any("id", id))
	resp.HandleSuccess(ctx, item)
}

func (h *SystemDeptHandler) DeleteSystemDept(ctx *gin.Context) {
	id, err := h.systemDeptID(ctx)
	if err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	if err := h.systemDeptService.DeleteSystemDept(ctx.Request.Context(), id); err != nil {
		h.handleSystemDeptError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("删除业务记录", zap.String("resource", "system-dept"), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())), zap.Any("id", id))
	resp.HandleSuccess(ctx, nil)
}

func (h *SystemDeptHandler) systemDeptID(ctx *gin.Context) (uint64, error) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: ID 无效", model.ErrSystemDeptInvalid)
	}
	return id, model.ValidateSystemDeptID(id)
}

func (h *SystemDeptHandler) decodeSystemDeptPayload(ctx *gin.Context) (model.SystemDeptPayload, error) {
	var fields map[string]json.RawMessage
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.ErrSystemDeptInvalid)
	if ctx.ContentType() != "application/json" {
		return model.SystemDeptPayload{}, invalid
	}
	decoder := json.NewDecoder(http.MaxBytesReader(ctx.Writer, ctx.Request.Body, systemDeptMaxBodyBytes))
	if err := decoder.Decode(&fields); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return model.SystemDeptPayload{}, err
		}
		return model.SystemDeptPayload{}, invalid
	}
	if fields == nil {
		return model.SystemDeptPayload{}, invalid
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return model.SystemDeptPayload{}, err
		}
		return model.SystemDeptPayload{}, invalid
	}
	var payload model.SystemDeptPayload
	for name, value := range fields {
		switch name {
		case "parentId":
			if err := json.Unmarshal(value, &payload.ParentID); err != nil || payload.ParentID == nil {
				return model.SystemDeptPayload{}, invalid
			}
		case "name":
			if err := json.Unmarshal(value, &payload.Name); err != nil || payload.Name == nil {
				return model.SystemDeptPayload{}, invalid
			}
		case "sort":
			if err := json.Unmarshal(value, &payload.Sort); err != nil || payload.Sort == nil {
				return model.SystemDeptPayload{}, invalid
			}
		case "leader":
			if err := json.Unmarshal(value, &payload.Leader); err != nil {
				return model.SystemDeptPayload{}, invalid
			}
		case "enabled":
			if err := json.Unmarshal(value, &payload.Enabled); err != nil || payload.Enabled == nil {
				return model.SystemDeptPayload{}, invalid
			}
		case "remark":
			if err := json.Unmarshal(value, &payload.Remark); err != nil {
				return model.SystemDeptPayload{}, invalid
			}
		default:
			return model.SystemDeptPayload{}, invalid
		}
	}
	return payload, nil
}

func (h *SystemDeptHandler) handleSystemDeptError(ctx *gin.Context, err error) {
	var limit *http.MaxBytesError
	if h.handleIAMError(ctx, err) {
		return
	}
	switch {
	case errors.As(err, &limit):
		resp.HandleError(ctx, http.StatusRequestEntityTooLarge, 1, "请求体过大", nil)
	case errors.Is(err, model.ErrSystemDeptInvalid):
		resp.HandleError(ctx, http.StatusBadRequest, 1, err.Error(), nil)
	case errors.Is(err, model.ErrSystemDeptNotFound):
		resp.HandleError(ctx, http.StatusNotFound, 1, "记录不存在", nil)
	default:
		h.logger.WithContext(ctx).Error("业务接口失败", zap.String("resource", "system-dept"), zap.String("method", ctx.Request.Method), zap.Error(err))
		resp.HandleError(ctx, http.StatusInternalServerError, 1, "操作失败，请稍后重试", nil)
	}
}
