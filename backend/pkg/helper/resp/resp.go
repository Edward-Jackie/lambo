package resp

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func HandleSuccess(ctx *gin.Context, data interface{}) {
	if data == nil {
		data = map[string]string{}
	}
	resp := response{Code: CodeOK, Message: "success", Data: data}
	ctx.JSON(http.StatusOK, resp)
}

func HandleError(ctx *gin.Context, httpCode, code int, message string, data interface{}) {
	if data == nil {
		data = map[string]string{}
	}
	resp := response{Code: code, Message: message, Data: data}
	ctx.JSON(httpCode, resp)
}

// 以下便捷封装固定常见错误的语义，复用同包 codes.go 定义的业务码与
// HTTPStatus 映射，只暴露 message；data 沿用 HandleError 的空对象语义。
// 错误码常量由 codes.go 统一声明，此处不重复定义，避免同名冲突。
func HandleInvalid(ctx *gin.Context, message string) {
	Fail(ctx, CodeInvalid, message)
}

func HandleUnauthorized(ctx *gin.Context, message string) {
	Fail(ctx, CodeUnauthorized, message)
}

func HandleForbidden(ctx *gin.Context, message string) {
	Fail(ctx, CodeForbidden, message)
}

func HandleNotFound(ctx *gin.Context, message string) {
	Fail(ctx, CodeNotFound, message)
}

func HandleConflict(ctx *gin.Context, message string) {
	Fail(ctx, CodeConflict, message)
}

func HandleInternal(ctx *gin.Context, message string) {
	Fail(ctx, CodeInternal, message)
}
