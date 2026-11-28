package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newRequestIDRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestIDMiddleware())
	r.GET("/echo", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, RequestID(ctx))
	})
	return r
}

func TestRequestIDReusesValidHeader(t *testing.T) {
	r := newRequestIDRouter()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/echo", nil)
	req.Header.Set(RequestIDHeader, "abc-123_XYZ")
	r.ServeHTTP(w, req)

	if got := w.Header().Get(RequestIDHeader); got != "abc-123_XYZ" {
		t.Fatalf("响应头请求 ID = %q，期望复用客户端值", got)
	}
	if got := w.Body.String(); got != "abc-123_XYZ" {
		t.Fatalf("上下文请求 ID = %q，期望复用客户端值", got)
	}
}

func TestRequestIDRejectsInvalidHeader(t *testing.T) {
	cases := []struct {
		name string
		id   string
	}{
		{"超长", strings.Repeat("a", maxRequestIDLength+1)},
		{"含非法字符", "abc/def"},
		{"含空格", "abc def"},
		{"含点号", "abc.def"},
		{"空值", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRequestIDRouter()
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/echo", nil)
			req.Header.Set(RequestIDHeader, c.id)
			r.ServeHTTP(w, req)

			got := w.Header().Get(RequestIDHeader)
			if got == c.id && c.id != "" {
				t.Fatalf("非法请求 ID %q 被原样回显", c.id)
			}
			if !validRequestID(got) {
				t.Fatalf("生成的请求 ID %q 不合法", got)
			}
			if got != w.Body.String() {
				t.Fatalf("响应头 %q 与上下文 %q 不一致", got, w.Body.String())
			}
		})
	}
}

func TestRequestIDBoundaryLength(t *testing.T) {
	valid := strings.Repeat("a", maxRequestIDLength)
	if !validRequestID(valid) {
		t.Fatal("长度恰为 64 的合法字符应通过校验")
	}
	if validRequestID(valid + "a") {
		t.Fatal("长度超过 64 应被拒绝")
	}
}

func TestGeneratedRequestIDFormat(t *testing.T) {
	first := generateRequestID()
	second := generateRequestID()
	if !validRequestID(first) || !validRequestID(second) {
		t.Fatalf("生成的请求 ID 不合法：%q / %q", first, second)
	}
	if len(first) != 32 {
		t.Fatalf("生成的请求 ID 长度 = %d，期望 32", len(first))
	}
	if first == second {
		t.Fatal("连续两次生成的请求 ID 不应相同")
	}
}

func TestRequestIDWithoutMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	if got := RequestID(ctx); got != "" {
		t.Fatalf("未经过中间件时应返回空字符串，实际 %q", got)
	}
	if got := RequestID(nil); got != "" {
		t.Fatalf("nil 上下文应返回空字符串，实际 %q", got)
	}
}

func TestValidRequestIDCharacterSet(t *testing.T) {
	allowed := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_"
	if !validRequestID(allowed) {
		t.Fatal("字母数字与 - _ 都应允许")
	}
	for _, bad := range []string{"a.b", "a/b", "a:b", "a b", "a\tb", "a@b"} {
		if validRequestID(bad) {
			t.Fatalf("%q 含非法字符，应被拒绝", bad)
		}
	}
}
