package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// 本文件补充验证「请求 ID 注入标准 context」与驼峰 gin 键，
// 与 requestid_test.go 的中间件基础行为测试互为补充。
type requestIDContextSnapshot struct {
	header  string
	legacy  string
	camel   string
	fromCtx string
}

func contextCaptureRouter(s *requestIDContextSnapshot) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestIDMiddleware())
	r.GET("/", func(c *gin.Context) {
		s.header = c.Writer.Header().Get(RequestIDHeader)
		s.legacy = c.GetString(RequestIDKey)
		s.camel = c.GetString("requestId")
		s.fromCtx = RequestIDFromContext(c.Request.Context())
		c.Status(http.StatusOK)
	})
	return r
}

func TestRequestIDContextPropagation(t *testing.T) {
	const id = "abc-123_XYZ"
	s := &requestIDContextSnapshot{}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(RequestIDHeader, id)
	contextCaptureRouter(s).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("状态码 = %d", w.Code)
	}
	if s.header != id || s.legacy != id || s.camel != id || s.fromCtx != id {
		t.Errorf("请求 ID 未在各处一致透传：header=%q legacy=%q camel=%q ctx=%q",
			s.header, s.legacy, s.camel, s.fromCtx)
	}
}

func TestRequestIDInvalidReplacedForContext(t *testing.T) {
	invalid := []string{
		strings.Repeat("a", maxRequestIDLength+1),
		"has space",
		"line\nbreak",
		"crlf\r\ninject",
		"colon:value",
		"中文ID",
		"a.b",
		"a/b",
	}
	for _, raw := range invalid {
		t.Run(strings.ReplaceAll(strings.ReplaceAll(raw, "\n", "\\n"), "\r", "\\r"), func(t *testing.T) {
			s := &requestIDContextSnapshot{}
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set(RequestIDHeader, raw)
			contextCaptureRouter(s).ServeHTTP(w, req)
			if !validRequestID(s.header) {
				t.Fatalf("非法 ID 应被替换为合法 ID，实际响应头 = %q", s.header)
			}
			if s.header == raw {
				t.Fatalf("非法 ID %q 未被替换", raw)
			}
			if s.legacy != s.header || s.camel != s.header || s.fromCtx != s.header {
				t.Errorf("各处 ID 不一致：header=%q legacy=%q camel=%q ctx=%q",
					s.header, s.legacy, s.camel, s.fromCtx)
			}
		})
	}
}

func TestRequestIDGeneratedAndHeaderPresent(t *testing.T) {
	s := &requestIDContextSnapshot{}
	w := httptest.NewRecorder()
	contextCaptureRouter(s).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if s.header == "" {
		t.Fatal("无请求头时应自动生成 ID，且响应头 X-Request-ID 必须存在")
	}
	if !validRequestID(s.header) || len(s.header) != 32 {
		t.Fatalf("自动生成的 ID 应为 32 位十六进制，实际：%q", s.header)
	}
	if s.legacy != s.header || s.camel != s.header || s.fromCtx != s.header {
		t.Errorf("各处 ID 不一致：header=%q legacy=%q camel=%q ctx=%q",
			s.header, s.legacy, s.camel, s.fromCtx)
	}
}

func TestRequestIDFromContextFallback(t *testing.T) {
	if got := RequestIDFromContext(context.Background()); got != "" {
		t.Errorf("空 context 应返回空串，实际 %q", got)
	}
	if got := RequestIDFromContext(nil); got != "" {
		t.Errorf("nil context 应返回空串，实际 %q", got)
	}
}
