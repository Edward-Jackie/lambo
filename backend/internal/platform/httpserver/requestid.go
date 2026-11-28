package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

const (
	// RequestIDHeader 是请求 ID 使用的 HTTP 头名。
	RequestIDHeader = "X-Request-ID"
	// RequestIDKey 是请求 ID 写入 gin.Context 时使用的键名。
	RequestIDKey = "request_id"
	// ginRequestIDKey 兼容驼峰命名约定，供按 requestId 读取的调用方使用。
	ginRequestIDKey = "requestId"

	maxRequestIDLength = 64
	requestIDBytes     = 16
)

// requestIDContextKey 是标准 context 中保存链路 ID 的私有键类型。
type requestIDContextKey struct{}

// RequestIDMiddleware 为每个请求绑定一个可追踪的请求 ID：
// 优先复用客户端传入的 X-Request-ID，非法或缺失时用 crypto/rand 生成。
// ID 同时写入 gin.Context（request_id 与 requestId）、响应头与 Request.Context，
// 供日志与审计从标准 context 读取。
//
// 说明：本包已将 RequestID 用作「读取当前请求 ID」的函数，因此中间件构造函数
// 统一使用 RequestIDMiddleware 名称，不重复声明同名的 RequestID()。
func RequestIDMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		id := ctx.GetHeader(RequestIDHeader)
		if !validRequestID(id) {
			id = generateRequestID()
		}
		ctx.Set(RequestIDKey, id)
		ctx.Set(ginRequestIDKey, id)
		ctx.Header(RequestIDHeader, id)
		ctx.Request = ctx.Request.WithContext(context.WithValue(ctx.Request.Context(), requestIDContextKey{}, id))
		ctx.Next()
	}
}

// RequestID 返回当前请求绑定的请求 ID；未经过中间件时返回空字符串。
func RequestID(ctx *gin.Context) string {
	if ctx == nil {
		return ""
	}
	value, _ := ctx.Get(RequestIDKey)
	id, _ := value.(string)
	return id
}

// RequestIDFromContext 从标准 context 读取链路 ID，供日志字段使用；取不到时返回空串。
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(requestIDContextKey{}).(string)
	return id
}

// validRequestID 限制请求 ID 长度不超过 64，且只含字母、数字、- 与 _，
// 避免把任意客户端输入直接回显到响应头或日志中。
func validRequestID(id string) bool {
	if len(id) == 0 || len(id) > maxRequestIDLength {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			continue
		}
		return false
	}
	return true
}

// generateRequestID 使用 crypto/rand 生成 32 位十六进制请求 ID。
// crypto/rand.Read 在当前 Go 版本保证填满且不返回错误；极端失败时退回固定占位符，
// 保证响应头始终有值，不会因随机数源问题导致请求失败。
func generateRequestID() string {
	var buf [requestIDBytes]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "unavailable-request-id"
	}
	return hex.EncodeToString(buf[:])
}
