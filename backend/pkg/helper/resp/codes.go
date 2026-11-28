package resp

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 统一业务错误码。成功固定为 0，错误按 HTTP 语义分段编号，便于前端按区间归类处理。
const (
	CodeOK           = 0
	CodeInvalid      = 40001
	CodeUnauthorized = 40101
	CodeForbidden    = 40301
	CodeNotFound     = 40401
	CodeConflict     = 40901
	CodeTooLarge     = 41301
	CodeInternal     = 50001
)

// HTTPStatus 返回业务错误码对应的 HTTP 状态码；未知错误码按 500 处理。
func HTTPStatus(code int) int {
	switch code {
	case CodeOK:
		return http.StatusOK
	case CodeInvalid:
		return http.StatusBadRequest
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeNotFound:
		return http.StatusNotFound
	case CodeConflict:
		return http.StatusConflict
	case CodeTooLarge:
		return http.StatusRequestEntityTooLarge
	case CodeInternal:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// OK 是 HandleSuccess 的便捷封装，保持 code:0 成功语义。
func OK(ctx *gin.Context, data interface{}) {
	HandleSuccess(ctx, data)
}

// Fail 依据业务错误码返回错误响应，自动填充对应的 HTTP 状态码。
func Fail(ctx *gin.Context, code int, message string) {
	HandleError(ctx, HTTPStatus(code), code, message, nil)
}

// FailWithData 与 Fail 相同，但允许附带额外数据。
func FailWithData(ctx *gin.Context, code int, message string, data interface{}) {
	HandleError(ctx, HTTPStatus(code), code, message, data)
}
