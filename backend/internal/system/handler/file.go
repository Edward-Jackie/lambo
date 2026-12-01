package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/request"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	FileAPIPath = "/api/system/files"
	// fileMaxBodyBytes  multipart 请求体上限：文件上限 + 1MiB 表单开销。
	fileMaxBodyBytes = model.MaxFileSize + (1 << 20)
)

type FileHandler struct {
	*Handler
	fileService service.FileService
}

func NewFileHandler(handler *Handler, svc service.FileService) *FileHandler {
	return &FileHandler{Handler: handler, fileService: svc}
}

func (h *FileHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
	if router == nil || authorize == nil {
		return errors.New("注册业务路由需要路由器和权限判断函数")
	}
	require := p1Require(authorize)
	router.GET(FileAPIPath, require(model.PermissionFileQuery), h.ListFile)
	router.GET(FileAPIPath+"/:id", require(model.PermissionFileQuery), h.GetFile)
	router.POST(FileAPIPath, require(model.PermissionFileUpload), h.UploadFile)
	router.DELETE(FileAPIPath+"/:id", require(model.PermissionFileDelete), h.DeleteFile)
	// 下载需要会话（由外层 group 保证）与独立权限码校验。
	router.GET(FileAPIPath+"/:id/download", require(model.PermissionFileDownload), h.DownloadFile)
	return nil
}

func (h *FileHandler) ListFile(ctx *gin.Context) {
	query := model.FileQuery{Page: 1, PageSize: model.FileDefaultPageSize}
	if err := ctx.ShouldBindQuery(&query); err != nil {
		h.handleFileError(ctx, fmt.Errorf("%w: 查询参数格式错误", model.ErrFileInvalid))
		return
	}
	result, err := h.fileService.ListFile(ctx.Request.Context(), query)
	if err != nil {
		h.handleFileError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, result)
}

func (h *FileHandler) GetFile(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrFileInvalid, model.ValidateFileID)
	if err != nil {
		h.handleFileError(ctx, err)
		return
	}
	item, err := h.fileService.GetFile(ctx.Request.Context(), id)
	if err != nil {
		h.handleFileError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, item)
}

// UploadFile 接收 multipart/form-data 的 file 字段；先做请求体大小限制，
// 再交由 service 完成类型白名单、文件名规范化、大小校验与落盘。
func (h *FileHandler) UploadFile(ctx *gin.Context) {
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, fileMaxBodyBytes)
	header, err := ctx.FormFile("file")
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			h.handleFileError(ctx, err)
			return
		}
		h.handleFileError(ctx, fmt.Errorf("%w: 请提供合法的上传文件", model.ErrFileInvalid))
		return
	}
	if err := model.ValidateFileSize(header.Size); err != nil {
		h.handleFileError(ctx, err)
		return
	}
	source, err := header.Open()
	if err != nil {
		h.handleFileError(ctx, err)
		return
	}
	defer source.Close()

	item, err := h.fileService.Upload(ctx.Request.Context(), header.Filename, header.Size, source,
		model.ActorID(ctx.Request.Context()), fileActorName(ctx))
	if err != nil {
		h.handleFileError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("上传文件", zap.Any("id", item.ID), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, item)
}

// DownloadFile 只按 ID 读取元数据，路径由 service 还原并校验，不提供目录遍历。
func (h *FileHandler) DownloadFile(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrFileInvalid, model.ValidateFileID)
	if err != nil {
		h.handleFileError(ctx, err)
		return
	}
	item, absolute, err := h.fileService.Download(ctx.Request.Context(), id)
	if err != nil {
		h.handleFileError(ctx, err)
		return
	}
	ctx.Header("Content-Type", item.ContentType)
	ctx.Header("X-Content-Type-Options", "nosniff")
	ctx.FileAttachment(absolute, item.Name)
}

func (h *FileHandler) DeleteFile(ctx *gin.Context) {
	id, err := request.UintID(ctx.Param("id"), model.ErrFileInvalid, model.ValidateFileID)
	if err != nil {
		h.handleFileError(ctx, err)
		return
	}
	if err := h.fileService.DeleteFile(ctx.Request.Context(), id); err != nil {
		h.handleFileError(ctx, err)
		return
	}
	h.logger.WithContext(ctx).Info("删除文件", zap.Any("id", id), zap.Uint64("actorID", model.ActorID(ctx.Request.Context())))
	resp.HandleSuccess(ctx, nil)
}

func (h *FileHandler) handleFileError(ctx *gin.Context, err error) {
	p1HandleError(h.Handler, ctx, "system-file", model.ErrFileInvalid, model.ErrFileNotFound, nil, err)
}

func fileActorName(ctx *gin.Context) string {
	account := currentAccount(ctx)
	if account == nil {
		return ""
	}
	if account.RealName != "" {
		return account.RealName
	}
	return account.Username
}
