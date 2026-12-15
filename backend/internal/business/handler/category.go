// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/Edward-Jackie/lambo/backend/internal/business/model"
	"github.com/Edward-Jackie/lambo/backend/internal/business/service"
	sysmodel "github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/excel"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/request"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CategoryMenuRegistration 提供 IAM 校验和后台管理所需的模块元数据。
func CategoryMenuRegistration() sysmodel.MenuRegistration {
	return sysmodel.MenuRegistration{
		Component: "/business/category/index",
		Title:     "分类管理",
		Permissions: map[string]string{
			CategoryPermissionQuery:  "查询分类管理",
			CategoryPermissionCreate: "新增分类管理",
			CategoryPermissionUpdate: "编辑分类管理",
			CategoryPermissionImport: "导入分类管理",
			CategoryPermissionExport: "导出分类管理",
			CategoryPermissionDelete: "删除分类管理",
		},
	}
}

const (
	CategoryAPIPath          = "/api/categories"
	CategoryPermissionQuery  = "catalog:category:query"
	CategoryPermissionCreate = "catalog:category:create"
	CategoryPermissionUpdate = "catalog:category:update"
	CategoryPermissionImport = "catalog:category:import"
	CategoryPermissionExport = "catalog:category:export"
	CategoryPermissionDelete = "catalog:category:delete"
	categoryMaxBodyBytes     = 1 << 20
)

type CategoryHandler struct {
	*Handler
	categoryService service.CategoryService
}

func NewCategoryHandler(handler *Handler, svc service.CategoryService) *CategoryHandler {
	return &CategoryHandler{Handler: handler, categoryService: svc}
}

// RegisterRoutes 显式接入应用权限判断；未配置时拒绝注册，避免产生公开写接口。
func (h *CategoryHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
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
	router.GET(CategoryAPIPath, require(CategoryPermissionQuery), h.ListCategory)
	router.GET(CategoryAPIPath+"/export", require(CategoryPermissionExport), h.ExportCategory)
	router.GET(CategoryAPIPath+"/import-template", require(CategoryPermissionImport), h.CategoryImportTemplate)
	router.POST(CategoryAPIPath+"/import", require(CategoryPermissionImport), h.ImportCategory)
	router.POST(CategoryAPIPath+"/batch-delete", require(CategoryPermissionDelete), h.BatchDeleteCategory)
	router.GET(CategoryAPIPath+"/:id", require(CategoryPermissionQuery), h.GetCategory)
	router.POST(CategoryAPIPath, require(CategoryPermissionCreate), h.CreateCategory)
	router.PUT(CategoryAPIPath+"/:id", require(CategoryPermissionUpdate), h.UpdateCategory)
	router.DELETE(CategoryAPIPath+"/:id", require(CategoryPermissionDelete), h.DeleteCategory)
	return nil
}

func (h *CategoryHandler) ListCategory(ctx *gin.Context) {
	query := model.CategoryQuery{Page: 1, PageSize: model.CategoryDefaultPageSize}
	if err := ctx.ShouldBindQuery(&query); err != nil {
		h.handleCategoryError(ctx, fmt.Errorf("%w: 查询参数格式错误", model.ErrCategoryInvalid))
		return
	}
	result, err := h.categoryService.ListCategory(ctx.Request.Context(), query)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *CategoryHandler) GetCategory(ctx *gin.Context) {
	id, err := h.categoryID(ctx)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	item, err := h.categoryService.GetCategory(ctx.Request.Context(), id)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

func (h *CategoryHandler) CreateCategory(ctx *gin.Context) {
	payload, err := h.decodeCategoryPayload(ctx)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	item, err := h.categoryService.CreateCategory(ctx.Request.Context(), payload)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("新增业务记录", zap.String("resource", "category"), zap.Any("id", item.ID))
	resp.HandleSuccess(ctx, item)
}

func (h *CategoryHandler) UpdateCategory(ctx *gin.Context) {
	id, err := h.categoryID(ctx)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	payload, err := h.decodeCategoryPayload(ctx)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	item, err := h.categoryService.UpdateCategory(ctx.Request.Context(), id, payload)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("编辑业务记录", zap.String("resource", "category"), zap.Any("id", id))
	resp.HandleSuccess(ctx, item)
}

func (h *CategoryHandler) DeleteCategory(ctx *gin.Context) {
	id, err := h.categoryID(ctx)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	if err := h.categoryService.DeleteCategory(ctx.Request.Context(), id); err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("删除业务记录", zap.String("resource", "category"), zap.Any("id", id))
	resp.HandleSuccess(ctx, nil)
}

func (h *CategoryHandler) BatchDeleteCategory(ctx *gin.Context) {
	invalid := fmt.Errorf("%w: 请提供唯一的 ids 数组", model.ErrCategoryInvalid)
	fields, err := request.JSONFields(ctx, categoryMaxBodyBytes, invalid)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	var ids []uint64
	if len(fields) != 1 || json.Unmarshal(fields["ids"], &ids) != nil {
		h.handleCategoryError(ctx, invalid)
		return
	}
	if err = h.categoryService.BatchDeleteCategory(ctx.Request.Context(), ids); err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("批量删除业务记录", zap.String("resource", "category"), zap.Any("ids", ids))
	resp.HandleSuccess(ctx, gin.H{"count": len(ids)})
}

func (h *CategoryHandler) CategoryImportTemplate(ctx *gin.Context) {
	data, err := h.categoryService.CategoryImportTemplate()
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	if err = excel.Download(ctx.Writer, "分类管理导入模板", data); err != nil {
		h.logger.WithContext(ctx).Error("下载导入模板失败", zap.String("resource", "category"), zap.Error(err))
		return
	}
	h.logger.WithContext(ctx).Info("下载导入模板", zap.String("resource", "category"))
}

func (h *CategoryHandler) ImportCategory(ctx *gin.Context) {
	data, err := excel.Upload(ctx.Writer, ctx.Request)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	count, err := h.categoryService.ImportCategory(ctx.Request.Context(), data)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("导入业务记录", zap.String("resource", "category"), zap.Int("count", count))
	resp.HandleSuccess(ctx, gin.H{"count": count})
}

func (h *CategoryHandler) ExportCategory(ctx *gin.Context) {
	var query model.CategoryQuery
	var selected struct {
		IDs []uint64 `form:"selectedId"`
	}
	// 严格拒绝错误的查询串，避免勾选参数被忽略后扩大导出范围。
	if _, err := url.ParseQuery(ctx.Request.URL.RawQuery); err != nil || ctx.ShouldBindQuery(&query) != nil || ctx.ShouldBindQuery(&selected) != nil {
		h.handleCategoryError(ctx, fmt.Errorf("%w: 查询参数格式错误", model.ErrCategoryInvalid))
		return
	}
	data, count, err := h.categoryService.ExportCategory(ctx.Request.Context(), query, selected.IDs)
	if err != nil {
		h.handleCategoryError(ctx, err)
		return
	}
	if err = excel.Download(ctx.Writer, "分类管理导出", data); err != nil {
		h.logger.WithContext(ctx).Error("下载导出文件失败", zap.String("resource", "category"), zap.Error(err))
		return
	}
	h.logger.WithContext(ctx).Info("导出业务记录", zap.String("resource", "category"), zap.Int("count", count))
}

func (h *CategoryHandler) categoryID(ctx *gin.Context) (uint64, error) {
	return request.UintID(ctx.Param("id"), model.ErrCategoryInvalid, model.ValidateCategoryID)
}

func (h *CategoryHandler) decodeCategoryPayload(ctx *gin.Context) (model.CategoryPayload, error) {
	invalid := fmt.Errorf("%w: 请求体必须是合法的 JSON 对象，且只能包含可编辑字段", model.ErrCategoryInvalid)
	fields, err := request.JSONFields(ctx, categoryMaxBodyBytes, invalid)
	if err != nil {
		return model.CategoryPayload{}, err
	}
	var payload model.CategoryPayload
	for name, value := range fields {
		switch name {
		case "name":
			if err := json.Unmarshal(value, &payload.Name); err != nil {
				return model.CategoryPayload{}, invalid
			}
			if payload.Name == nil {
				return model.CategoryPayload{}, invalid
			}
		case "status":
			if err := json.Unmarshal(value, &payload.Status); err != nil {
				return model.CategoryPayload{}, invalid
			}
			if payload.Status == nil {
				return model.CategoryPayload{}, invalid
			}
		case "sort":
			if err := json.Unmarshal(value, &payload.Sort); err != nil {
				return model.CategoryPayload{}, invalid
			}
			if payload.Sort == nil {
				return model.CategoryPayload{}, invalid
			}
		case "remark":
			if err := json.Unmarshal(value, &payload.Remark); err != nil {
				return model.CategoryPayload{}, invalid
			}

		default:
			return model.CategoryPayload{}, invalid
		}
	}
	return payload, nil
}

func (h *CategoryHandler) handleCategoryError(ctx *gin.Context, err error) {
	var limit *http.MaxBytesError
	switch {
	case errors.As(err, &limit):
		resp.HandleError(ctx, http.StatusRequestEntityTooLarge, 1, "请求体过大", nil)
	case errors.Is(err, sysmodel.ErrIAMForbidden):
		resp.HandleError(ctx, http.StatusForbidden, 1, "无权操作该数据", nil)
	case errors.Is(err, model.ErrCategoryInvalid), errors.Is(err, excel.ErrInvalid):
		resp.HandleError(ctx, http.StatusBadRequest, 1, err.Error(), nil)
	case errors.Is(err, model.ErrCategoryNotFound):
		resp.HandleError(ctx, http.StatusNotFound, 1, "记录不存在", nil)
	default:
		h.logger.WithContext(ctx).Error("业务接口失败", zap.String("resource", "category"), zap.String("method", ctx.Request.Method), zap.Error(err))
		resp.HandleError(ctx, http.StatusInternalServerError, 1, "操作失败，请稍后重试", nil)
	}
}
