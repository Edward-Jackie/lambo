package handler

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/request"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	ConfigAPIPath = "/api/system/configs"
	// ConfigReadAPIPath 使用独立前缀，避免与 /configs/:id 通配路径产生歧义。
	ConfigReadAPIPath = "/api/system/config"
)

type ConfigHandler struct {
	*Handler
	configService service.ConfigService
}

func NewConfigHandler(handler *Handler, svc service.ConfigService) *ConfigHandler {
	return &ConfigHandler{Handler: handler, configService: svc}
}

func (h *ConfigHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
	if router == nil || authorize == nil {
		return errors.New("注册业务路由需要路由器和权限判断函数")
	}
	require := p1Require(authorize)
	router.GET(ConfigAPIPath, require(model.PermissionConfigQuery), h.ListConfig)
	router.GET(ConfigAPIPath+"/:id", require(model.PermissionConfigQuery), h.GetConfig)
	router.POST(ConfigAPIPath, require(model.PermissionConfigCreate), h.CreateConfig)
	router.PUT(ConfigAPIPath+"/:id", require(model.PermissionConfigUpdate), h.UpdateConfig)
	router.DELETE(ConfigAPIPath+"/:id", require(model.PermissionConfigDelete), h.DeleteConfig)
	// 按 key 读取、按前缀批量读取、可下发前端参数（均只要求查询权限）。
	router.GET(ConfigReadAPIPath+"/by-key", require(model.PermissionConfigQuery), h.GetConfigByKey)
	router.GET(ConfigReadAPIPath+"/prefix", require(model.PermissionConfigQuery), h.ListConfigByPrefix)
	router.GET(ConfigReadAPIPath+"/public", require(model.PermissionConfigQuery), h.PublicConfig)
	return nil
}

func (h *ConfigHandler) ListConfig(ctx *gin.Context) {
	query := model.ConfigQuery{Page: 1, PageSize: model.ConfigDefaultPageSize}
	if err := ctx.ShouldBindQuery(&query); err != nil {
		h.handleConfigError(ctx, fmt.Errorf("%w: 查询参数格式错误", model.ErrConfigInvalid))
		return
	}
	result, err := h.configService.ListConfig(ctx.Request.Context(), query)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *ConfigHandler) GetConfig(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrConfigInvalid, model.ValidateConfigID)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	item, err := h.configService.GetConfig(ctx.Request.Context(), id)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

func (h *ConfigHandler) CreateConfig(ctx *gin.Context) {
	payload, err := h.decodeConfigPayload(ctx)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	item, err := h.configService.CreateConfig(ctx.Request.Context(), payload)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("新增参数配置", zap.Any("id", item.ID), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, item)
}

func (h *ConfigHandler) UpdateConfig(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrConfigInvalid, model.ValidateConfigID)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	payload, err := h.decodeConfigPayload(ctx)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	item, err := h.configService.UpdateConfig(ctx.Request.Context(), id, payload)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("编辑参数配置", zap.Any("id", id), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, item)
}

func (h *ConfigHandler) DeleteConfig(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrConfigInvalid, model.ValidateConfigID)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	if err := h.configService.DeleteConfig(ctx.Request.Context(), id); err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("删除参数配置", zap.Any("id", id), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, nil)
}

func (h *ConfigHandler) GetConfigByKey(ctx *gin.Context) {
	query := model.ConfigReadQuery{Key: ctx.Query("key")}
	item, err := h.configService.GetByKey(ctx.Request.Context(), query)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

func (h *ConfigHandler) ListConfigByPrefix(ctx *gin.Context) {
	query := model.ConfigReadQuery{Prefix: ctx.Query("prefix")}
	items, err := h.configService.ListByPrefix(ctx.Request.Context(), query)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, items)
}

// PublicConfig 可下发前端参数；运行密钥在 service 层被强制剔除。
func (h *ConfigHandler) PublicConfig(ctx *gin.Context) {
	query := model.ConfigReadQuery{Prefix: ctx.Query("prefix")}
	items, err := h.configService.Public(ctx.Request.Context(), query)
	if err != nil {
		h.handleConfigError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, items)
}

func (h *ConfigHandler) decodeConfigPayload(ctx *gin.Context) (model.ConfigPayload, error) {
	var payload model.ConfigPayload
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.ErrConfigInvalid)
	err := p1DecodeFields(ctx, invalid, map[string]func(json.RawMessage) error{
		"key":          p1Assign(&payload.Key),
		"value":        p1Assign(&payload.Value),
		"defaultValue": p1Assign(&payload.DefaultValue),
		"valueType":    p1Assign(&payload.ValueType),
		"kind":         p1Assign(&payload.Kind),
		"remark":       p1Assign(&payload.Remark),
	})
	return payload, err
}

func (h *ConfigHandler) handleConfigError(ctx *gin.Context, err error) {
	p1HandleError(h.Handler, ctx, "system-config", model.ErrConfigInvalid, model.ErrConfigNotFound, nil, err)
}
