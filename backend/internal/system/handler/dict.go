package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/request"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	DictAPIPath = "/api/system/dict"
	// p1MaxBodyBytes 统一 JSON 请求体上限 1MiB。
	p1MaxBodyBytes = 1 << 20
)

type DictHandler struct {
	*Handler
	dictService service.DictService
}

func NewDictHandler(handler *Handler, svc service.DictService) *DictHandler {
	return &DictHandler{Handler: handler, dictService: svc}
}

// RegisterRoutes 显式接入应用权限判断；未配置时拒绝注册，避免产生公开写接口。
func (h *DictHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
	if router == nil || authorize == nil {
		return errors.New("注册业务路由需要路由器和权限判断函数")
	}
	require := p1Require(authorize)
	router.GET(DictAPIPath+"/types", require(model.PermissionDictQuery), h.ListDictTypes)
	router.GET(DictAPIPath+"/types/:id", require(model.PermissionDictQuery), h.GetDictType)
	router.POST(DictAPIPath+"/types", require(model.PermissionDictCreate), h.CreateDictType)
	router.PUT(DictAPIPath+"/types/:id", require(model.PermissionDictUpdate), h.UpdateDictType)
	router.DELETE(DictAPIPath+"/types/:id", require(model.PermissionDictDelete), h.DeleteDictType)
	router.GET(DictAPIPath+"/items", require(model.PermissionDictQuery), h.ListDictItems)
	router.GET(DictAPIPath+"/items/:id", require(model.PermissionDictQuery), h.GetDictItem)
	router.POST(DictAPIPath+"/items", require(model.PermissionDictCreate), h.CreateDictItem)
	router.PUT(DictAPIPath+"/items/:id", require(model.PermissionDictUpdate), h.UpdateDictItem)
	router.DELETE(DictAPIPath+"/items/:id", require(model.PermissionDictDelete), h.DeleteDictItem)
	router.GET(DictAPIPath+"/options", func(ctx *gin.Context) {
		h.dictOptions(ctx, authorize)
	})
	router.POST(DictAPIPath+"/resolve", require(model.PermissionDictQuery), h.DictResolve)
	return nil
}

func (h *DictHandler) ListDictTypes(ctx *gin.Context) {
	query := model.DictTypeQuery{Page: 1, PageSize: model.DictDefaultPageSize}
	if err := ctx.ShouldBindQuery(&query); err != nil {
		p1HandleError(h.Handler, ctx, "system-dict", model.ErrDictInvalid, model.ErrDictNotFound, model.ErrDictItemProtected,
			fmt.Errorf("%w: 查询参数格式错误", model.ErrDictInvalid))
		return
	}
	result, err := h.dictService.ListDictTypes(ctx.Request.Context(), query)
	if err != nil {
		p1HandleError(h.Handler, ctx, "system-dict", model.ErrDictInvalid, model.ErrDictNotFound, model.ErrDictItemProtected, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *DictHandler) GetDictType(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrDictInvalid, model.ValidateDictID)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	item, err := h.dictService.GetDictType(ctx.Request.Context(), id)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

func (h *DictHandler) CreateDictType(ctx *gin.Context) {
	payload, err := h.decodeDictTypePayload(ctx)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	item, err := h.dictService.CreateDictType(ctx.Request.Context(), payload)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("新增字典类型", zap.Any("id", item.ID), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, item)
}

func (h *DictHandler) UpdateDictType(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrDictInvalid, model.ValidateDictID)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	payload, err := h.decodeDictTypePayload(ctx)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	item, err := h.dictService.UpdateDictType(ctx.Request.Context(), id, payload)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("编辑字典类型", zap.Any("id", id), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, item)
}

func (h *DictHandler) DeleteDictType(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrDictInvalid, model.ValidateDictID)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	if err := h.dictService.DeleteDictType(ctx.Request.Context(), id); err != nil {
		h.handleDictError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("删除字典类型", zap.Any("id", id), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, nil)
}

func (h *DictHandler) ListDictItems(ctx *gin.Context) {
	query := model.DictItemQuery{Page: 1, PageSize: model.DictDefaultPageSize}
	if err := ctx.ShouldBindQuery(&query); err != nil {
		p1HandleError(h.Handler, ctx, "system-dict", model.ErrDictInvalid, model.ErrDictNotFound, model.ErrDictItemProtected,
			fmt.Errorf("%w: 查询参数格式错误", model.ErrDictInvalid))
		return
	}
	result, err := h.dictService.ListDictItems(ctx.Request.Context(), query)
	if err != nil {
		p1HandleError(h.Handler, ctx, "system-dict", model.ErrDictInvalid, model.ErrDictNotFound, model.ErrDictItemProtected, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *DictHandler) GetDictItem(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrDictInvalid, model.ValidateDictID)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	item, err := h.dictService.GetDictItem(ctx.Request.Context(), id)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

func (h *DictHandler) CreateDictItem(ctx *gin.Context) {
	payload, err := h.decodeDictItemPayload(ctx)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	item, err := h.dictService.CreateDictItem(ctx.Request.Context(), payload)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("新增字典成员", zap.Any("id", item.ID), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, item)
}

func (h *DictHandler) UpdateDictItem(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrDictInvalid, model.ValidateDictID)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	payload, err := h.decodeDictItemPayload(ctx)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	item, err := h.dictService.UpdateDictItem(ctx.Request.Context(), id, payload)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("编辑字典成员", zap.Any("id", id), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, item)
}

func (h *DictHandler) DeleteDictItem(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrDictInvalid, model.ValidateDictID)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	if err := h.dictService.DeleteDictItem(ctx.Request.Context(), id); err != nil {
		h.handleDictError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("删除字典成员", zap.Any("id", id), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, nil)
}

// 系统工具可按页面查询权限读取本页的选项。批量请求必须逐项授权，不能混入其他字典。
func canReadToolOptions(ctx *gin.Context, codes []string, authorize func(*gin.Context, string) bool) bool {
	for _, code := range codes {
		var permission string
		switch code {
		case "sys.config.kind", "sys.config.value_type":
			permission = model.PermissionConfigQuery
		case "sys.audit.category", "sys.audit.result":
			permission = model.PermissionAuditQuery
		default:
			return false
		}
		if !authorize(ctx, permission) {
			return false
		}
	}
	return len(codes) > 0
}

func (h *DictHandler) dictOptions(ctx *gin.Context, authorize func(*gin.Context, string) bool) {
	codes, err := model.ParseDictCodes(ctx.Query("codes"))
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	fullAccess := authorize(ctx, model.PermissionDictQuery)
	if !fullAccess && !canReadToolOptions(ctx, codes, authorize) {
		ctx.Abort()
		resp.HandleError(ctx, http.StatusForbidden, 1, "无操作权限", nil)
		return
	}
	result, err := h.dictService.Options(ctx.Request.Context(), codes)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	// 停用成员仅供有字典查询权限的用户回显和维护。
	if !fullAccess {
		for code, options := range result.Types {
			if !slices.Contains(codes, code) {
				delete(result.Types, code)
				continue
			}
			result.Types[code] = slices.DeleteFunc(options, func(item model.DictOption) bool { return !item.Enabled })
		}
	}
	resp.HandleSuccess(ctx, result)
}

// DictResolve 历史值回显，返回带中文标注的可诊断结果。
func (h *DictHandler) DictResolve(ctx *gin.Context) {
	payload, err := h.decodeDictResolvePayload(ctx)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	result, err := h.dictService.Resolve(ctx.Request.Context(), payload)
	if err != nil {
		h.handleDictError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *DictHandler) decodeDictTypePayload(ctx *gin.Context) (model.DictTypePayload, error) {
	var payload model.DictTypePayload
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.ErrDictInvalid)
	err := p1DecodeFields(ctx, invalid, map[string]func(json.RawMessage) error{
		"code":    p1Assign(&payload.Code),
		"name":    p1Assign(&payload.Name),
		"enabled": p1Assign(&payload.Enabled),
		"remark":  p1Assign(&payload.Remark),
	})
	return payload, err
}

func (h *DictHandler) decodeDictItemPayload(ctx *gin.Context) (model.DictItemPayload, error) {
	var payload model.DictItemPayload
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.ErrDictInvalid)
	err := p1DecodeFields(ctx, invalid, map[string]func(json.RawMessage) error{
		"typeCode":  p1Assign(&payload.TypeCode),
		"itemKey":   p1Assign(&payload.ItemKey),
		"value":     p1Assign(&payload.Value),
		"label":     p1Assign(&payload.Label),
		"valueType": p1Assign(&payload.ValueType),
		"tone":      p1Assign(&payload.Tone),
		"sort":      p1Assign(&payload.Sort),
		"enabled":   p1Assign(&payload.Enabled),
		"remark":    p1Assign(&payload.Remark),
	})
	return payload, err
}

func (h *DictHandler) decodeDictResolvePayload(ctx *gin.Context) (model.DictResolvePayload, error) {
	var payload model.DictResolvePayload
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.ErrDictInvalid)
	err := p1DecodeFields(ctx, invalid, map[string]func(json.RawMessage) error{
		"typeCode": p1Assign(&payload.TypeCode),
		"values":   p1Assign(&payload.Values),
	})
	return payload, err
}

func (h *DictHandler) handleDictError(ctx *gin.Context, err error) {
	p1HandleError(h.Handler, ctx, "system-dict", model.ErrDictInvalid, model.ErrDictNotFound, model.ErrDictItemProtected, err)
}

// ---------------------------------------------------------------------------
// P1 四个模块共用的 handler 辅助函数（严格 JSON 白名单、1MiB、权限闭包、统一错误）。
// ---------------------------------------------------------------------------

// p1Require 生成 require(permission) 闭包，内部调用 authorize(ctx, code)。
func p1Require(authorize func(*gin.Context, string) bool) func(string) gin.HandlerFunc {
	return func(permission string) gin.HandlerFunc {
		return func(ctx *gin.Context) {
			if !authorize(ctx, permission) {
				ctx.Abort()
				resp.HandleError(ctx, http.StatusForbidden, 1, "无操作权限", nil)
				return
			}
			ctx.Next()
		}
	}
}

// p1DecodeFields 严格按白名单解码 JSON 对象：限定 Content-Type、1MiB、
// 拒绝未知字段、拒绝多余内容；MaxBytesError 原样返回以便映射为 413。
func p1DecodeFields(ctx *gin.Context, invalid error, allowed map[string]func(json.RawMessage) error) error {
	fields, err := request.JSONFields(ctx, p1MaxBodyBytes, invalid)
	if err != nil {
		return err
	}
	for name, value := range fields {
		assign, ok := allowed[name]
		if !ok {
			return invalid
		}
		if err := assign(value); err != nil {
			return invalid
		}
	}
	return nil
}

// p1Assign 生成一个字段解码器；target 必须是对应字段的指针。
func p1Assign(target interface{}) func(json.RawMessage) error {
	return func(value json.RawMessage) error {
		return json.Unmarshal(value, target)
	}
}

// p1HandleError 统一错误处理：请求体过大 413、参数无效 400、不存在 404、
// 冲突 409、其余 500；同时兼容 IAM 错误。conflict 传 nil 表示该模块无冲突码。
func p1HandleError(h *Handler, ctx *gin.Context, resource string, invalid, notFound, conflict error, err error) {
	var limit *http.MaxBytesError
	if h.handleIAMError(ctx, err) {
		return
	}
	switch {
	case errors.As(err, &limit):
		resp.HandleError(ctx, http.StatusRequestEntityTooLarge, 1, "请求体过大", nil)
	case errors.Is(err, invalid):
		resp.HandleError(ctx, http.StatusBadRequest, 1, err.Error(), nil)
	case errors.Is(err, notFound):
		resp.HandleError(ctx, http.StatusNotFound, 1, "记录不存在", nil)
	case conflict != nil && errors.Is(err, conflict):
		resp.HandleError(ctx, http.StatusConflict, 1, err.Error(), nil)
	default:
		h.logger.WithContext(ctx).Error("业务接口失败", zap.String("resource", resource), zap.String("method", ctx.Request.Method), zap.Error(err))
		resp.HandleError(ctx, http.StatusInternalServerError, 1, "操作失败，请稍后重试", nil)
	}
}
