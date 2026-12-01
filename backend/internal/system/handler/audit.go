package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/request"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const AuditAPIPath = "/api/system/audit-logs"

type AuditHandler struct {
	*Handler
	auditService service.AuditService
}

func NewAuditHandler(handler *Handler, svc service.AuditService) *AuditHandler {
	return &AuditHandler{Handler: handler, auditService: svc}
}

func (h *AuditHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
	if router == nil || authorize == nil {
		return errors.New("注册业务路由需要路由器和权限判断函数")
	}
	require := p1Require(authorize)
	router.GET(AuditAPIPath, require(model.PermissionAuditQuery), h.ListAuditLog)
	router.GET(AuditAPIPath+"/:id", require(model.PermissionAuditQuery), h.GetAuditLog)
	router.POST(AuditAPIPath, require(model.PermissionAuditCreate), h.CreateAuditLog)
	router.DELETE(AuditAPIPath+"/:id", require(model.PermissionAuditDelete), h.DeleteAuditLog)
	return nil
}

func (h *AuditHandler) ListAuditLog(ctx *gin.Context) {
	query := model.AuditLogQuery{Page: 1, PageSize: model.AuditDefaultPageSize}
	if err := ctx.ShouldBindQuery(&query); err != nil {
		h.handleAuditError(ctx, fmt.Errorf("%w: 查询参数格式错误", model.ErrAuditInvalid))
		return
	}
	result, err := h.auditService.ListAuditLog(ctx.Request.Context(), query)
	if err != nil {
		h.handleAuditError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *AuditHandler) GetAuditLog(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrAuditInvalid, model.ValidateAuditID)
	if err != nil {
		h.handleAuditError(ctx, err)
		return
	}
	item, err := h.auditService.GetAuditLog(ctx.Request.Context(), id)
	if err != nil {
		h.handleAuditError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

// CreateAuditLog 登记日志。请求 ID 从 gin 上下文取（取不到用空串），
// 操作者、IP、时间由服务端补全；摘要在写入前脱敏。
func (h *AuditHandler) CreateAuditLog(ctx *gin.Context) {
	payload, err := h.decodeAuditLogPayload(ctx)
	if err != nil {
		h.handleAuditError(ctx, err)
		return
	}
	if err := payload.Validate(); err != nil {
		h.handleAuditError(ctx, err)
		return
	}
	// 摘要 = 明文摘要 + 结构化明细（逐键脱敏），写入前由 service 再做一次文本脱敏。
	parts := make([]string, 0, 2)
	if text := strings.TrimSpace(*payload.Summary); text != "" {
		parts = append(parts, text)
	}
	if len(payload.Fields) > 0 {
		parts = append(parts, model.RedactSensitiveMap(payload.Fields))
	}
	item := &model.AuditLog{
		RequestID:  auditRequestID(ctx),
		Category:   *payload.Category,
		ActorID:    model.ActorID(ctx.Request.Context()),
		ActorName:  auditActorName(ctx),
		Module:     *payload.Module,
		Action:     *payload.Action,
		Result:     *payload.Result,
		DurationMs: *payload.DurationMs,
		Summary:    strings.Join(parts, " "),
		IP:         ctx.ClientIP(),
	}
	created, err := h.auditService.CreateAuditLog(ctx.Request.Context(), item)
	if err != nil {
		h.handleAuditError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, created)
}

func (h *AuditHandler) DeleteAuditLog(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrAuditInvalid, model.ValidateAuditID)
	if err != nil {
		h.handleAuditError(ctx, err)
		return
	}
	if err := h.auditService.DeleteAuditLog(ctx.Request.Context(), id); err != nil {
		h.handleAuditError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("清理审计日志", zap.Any("id", id), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, nil)
}

func (h *AuditHandler) decodeAuditLogPayload(ctx *gin.Context) (model.AuditLogPayload, error) {
	var payload model.AuditLogPayload
	payload.ApplyDefaults()
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.ErrAuditInvalid)
	err := p1DecodeFields(ctx, invalid, map[string]func(json.RawMessage) error{
		"category":   p1Assign(&payload.Category),
		"module":     p1Assign(&payload.Module),
		"action":     p1Assign(&payload.Action),
		"result":     p1Assign(&payload.Result),
		"durationMs": p1Assign(&payload.DurationMs),
		"summary":    p1Assign(&payload.Summary),
		"fields":     p1Assign(&payload.Fields),
	})
	return payload, err
}

func (h *AuditHandler) handleAuditError(ctx *gin.Context, err error) {
	p1HandleError(h.Handler, ctx, "system-audit", model.ErrAuditInvalid, model.ErrAuditNotFound, nil, err)
}

// auditRequestID 从 gin.Context 取请求 ID；另一个 agent 提供 httpserver.RequestID 后可平滑替换。
func auditRequestID(ctx *gin.Context) string {
	return ctx.GetString("request_id")
}

// auditActorName 从会话账号读取操作者名称，取不到时留空。
func auditActorName(ctx *gin.Context) string {
	account := currentAccount(ctx)
	if account == nil {
		return ""
	}
	if account.RealName != "" {
		return account.RealName
	}
	return account.Username
}
