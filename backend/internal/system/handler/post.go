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
	SystemPostAPIPath          = "/api/system/posts"
	SystemPostPermissionQuery  = model.PermissionPostQuery
	SystemPostPermissionCreate = model.PermissionPostCreate
	SystemPostPermissionUpdate = model.PermissionPostUpdate
	SystemPostPermissionDelete = model.PermissionPostDelete
	systemPostMaxBodyBytes     = 1 << 20
)

type SystemPostHandler struct {
	*Handler
	systemPostService service.SystemPostService
}

func NewSystemPostHandler(handler *Handler, svc service.SystemPostService) *SystemPostHandler {
	return &SystemPostHandler{Handler: handler, systemPostService: svc}
}

// RegisterRoutes 显式接入应用权限判断；未配置时拒绝注册，避免产生公开写接口。
func (h *SystemPostHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
	if router == nil || authorize == nil {
		return errors.New("注册业务路由需要路由器和权限判断函数")
	}
	router.GET(SystemPostAPIPath, scopeRequire(authorize, SystemPostPermissionQuery), h.ListSystemPost)
	router.GET(SystemPostAPIPath+"/:id", scopeRequire(authorize, SystemPostPermissionQuery), h.GetSystemPost)
	router.POST(SystemPostAPIPath, scopeRequire(authorize, SystemPostPermissionCreate), h.CreateSystemPost)
	router.PUT(SystemPostAPIPath+"/:id", scopeRequire(authorize, SystemPostPermissionUpdate), h.UpdateSystemPost)
	router.DELETE(SystemPostAPIPath+"/:id", scopeRequire(authorize, SystemPostPermissionDelete), h.DeleteSystemPost)
	return nil
}

func (h *SystemPostHandler) ListSystemPost(ctx *gin.Context) {
	query := model.SystemPostQuery{Page: 1, PageSize: model.SystemPostDefaultPageSize}
	if err := ctx.ShouldBindQuery(&query); err != nil {
		h.handleSystemPostError(ctx, fmt.Errorf("%w: 查询参数格式错误", model.ErrSystemPostInvalid))
		return
	}
	result, err := h.systemPostService.ListSystemPost(ctx.Request.Context(), query)
	if err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *SystemPostHandler) GetSystemPost(ctx *gin.Context) {
	id, err := h.systemPostID(ctx)
	if err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	item, err := h.systemPostService.GetSystemPost(ctx.Request.Context(), id)
	if err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

func (h *SystemPostHandler) CreateSystemPost(ctx *gin.Context) {
	payload, err := h.decodeSystemPostPayload(ctx)
	if err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	item, err := h.systemPostService.CreateSystemPost(ctx.Request.Context(), payload)
	if err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("新增业务记录", zap.String("resource", "system-post"), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())), zap.Any("id", item.ID))
	resp.HandleSuccess(ctx, item)
}

func (h *SystemPostHandler) UpdateSystemPost(ctx *gin.Context) {
	id, err := h.systemPostID(ctx)
	if err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	payload, err := h.decodeSystemPostPayload(ctx)
	if err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	item, err := h.systemPostService.UpdateSystemPost(ctx.Request.Context(), id, payload)
	if err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("编辑业务记录", zap.String("resource", "system-post"), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())), zap.Any("id", id))
	resp.HandleSuccess(ctx, item)
}

func (h *SystemPostHandler) DeleteSystemPost(ctx *gin.Context) {
	id, err := h.systemPostID(ctx)
	if err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	if err := h.systemPostService.DeleteSystemPost(ctx.Request.Context(), id); err != nil {
		h.handleSystemPostError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("删除业务记录", zap.String("resource", "system-post"), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())), zap.Any("id", id))
	resp.HandleSuccess(ctx, nil)
}

func (h *SystemPostHandler) systemPostID(ctx *gin.Context) (uint64, error) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: ID 无效", model.ErrSystemPostInvalid)
	}
	return id, model.ValidateSystemPostID(id)
}

func (h *SystemPostHandler) decodeSystemPostPayload(ctx *gin.Context) (model.SystemPostPayload, error) {
	var fields map[string]json.RawMessage
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.ErrSystemPostInvalid)
	if ctx.ContentType() != "application/json" {
		return model.SystemPostPayload{}, invalid
	}
	decoder := json.NewDecoder(http.MaxBytesReader(ctx.Writer, ctx.Request.Body, systemPostMaxBodyBytes))
	if err := decoder.Decode(&fields); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return model.SystemPostPayload{}, err
		}
		return model.SystemPostPayload{}, invalid
	}
	if fields == nil {
		return model.SystemPostPayload{}, invalid
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return model.SystemPostPayload{}, err
		}
		return model.SystemPostPayload{}, invalid
	}
	var payload model.SystemPostPayload
	for name, value := range fields {
		switch name {
		case "code":
			if err := json.Unmarshal(value, &payload.Code); err != nil || payload.Code == nil {
				return model.SystemPostPayload{}, invalid
			}
		case "name":
			if err := json.Unmarshal(value, &payload.Name); err != nil || payload.Name == nil {
				return model.SystemPostPayload{}, invalid
			}
		case "sort":
			if err := json.Unmarshal(value, &payload.Sort); err != nil || payload.Sort == nil {
				return model.SystemPostPayload{}, invalid
			}
		case "enabled":
			if err := json.Unmarshal(value, &payload.Enabled); err != nil || payload.Enabled == nil {
				return model.SystemPostPayload{}, invalid
			}
		case "remark":
			if err := json.Unmarshal(value, &payload.Remark); err != nil {
				return model.SystemPostPayload{}, invalid
			}
		default:
			return model.SystemPostPayload{}, invalid
		}
	}
	return payload, nil
}

func (h *SystemPostHandler) handleSystemPostError(ctx *gin.Context, err error) {
	var limit *http.MaxBytesError
	if h.handleIAMError(ctx, err) {
		return
	}
	switch {
	case errors.As(err, &limit):
		resp.HandleError(ctx, http.StatusRequestEntityTooLarge, 1, "请求体过大", nil)
	case errors.Is(err, model.ErrSystemPostInvalid):
		resp.HandleError(ctx, http.StatusBadRequest, 1, err.Error(), nil)
	case errors.Is(err, model.ErrSystemPostNotFound):
		resp.HandleError(ctx, http.StatusNotFound, 1, "记录不存在", nil)
	default:
		h.logger.WithContext(ctx).Error("业务接口失败", zap.String("resource", "system-post"), zap.String("method", ctx.Request.Method), zap.Error(err))
		resp.HandleError(ctx, http.StatusInternalServerError, 1, "操作失败，请稍后重试", nil)
	}
}
