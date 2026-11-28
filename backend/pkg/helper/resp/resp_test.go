package resp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBusinessCodes(t *testing.T) {
	// 错误码常量由同包 codes.go 统一定义；此处校验其语义契约而非硬编码编号，
	// 保证常量存在、非零、互不重复，且 HTTPStatus 映射与语义一致。
	if CodeOK != 0 {
		t.Errorf("CodeOK = %d，成功码必须为 0", CodeOK)
	}
	cases := []struct {
		name     string
		code     int
		httpCode int
	}{
		{"CodeInvalid", CodeInvalid, http.StatusBadRequest},
		{"CodeUnauthorized", CodeUnauthorized, http.StatusUnauthorized},
		{"CodeForbidden", CodeForbidden, http.StatusForbidden},
		{"CodeNotFound", CodeNotFound, http.StatusNotFound},
		{"CodeConflict", CodeConflict, http.StatusConflict},
		{"CodeInternal", CodeInternal, http.StatusInternalServerError},
	}
	seen := map[int]string{}
	for _, tc := range cases {
		if tc.code == 0 {
			t.Errorf("%s 不应与成功码 0 相同", tc.name)
		}
		if previous, exists := seen[tc.code]; exists {
			t.Errorf("%s 与 %s 使用了相同的业务码 %d", tc.name, previous, tc.code)
		}
		seen[tc.code] = tc.name
		if got := HTTPStatus(tc.code); got != tc.httpCode {
			t.Errorf("HTTPStatus(%s) = %d，期望 %d", tc.name, got, tc.httpCode)
		}
	}
}

func TestHandleHelpers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name     string
		call     func(*gin.Context)
		httpCode int
		code     int
	}{
		{"invalid", func(c *gin.Context) { HandleInvalid(c, "参数错误") }, http.StatusBadRequest, CodeInvalid},
		{"unauthorized", func(c *gin.Context) { HandleUnauthorized(c, "请登录") }, http.StatusUnauthorized, CodeUnauthorized},
		{"forbidden", func(c *gin.Context) { HandleForbidden(c, "无权限") }, http.StatusForbidden, CodeForbidden},
		{"notFound", func(c *gin.Context) { HandleNotFound(c, "不存在") }, http.StatusNotFound, CodeNotFound},
		{"conflict", func(c *gin.Context) { HandleConflict(c, "版本冲突") }, http.StatusConflict, CodeConflict},
		{"internal", func(c *gin.Context) { HandleInternal(c, "服务异常") }, http.StatusInternalServerError, CodeInternal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(w)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			tc.call(ctx)
			if w.Code != tc.httpCode {
				t.Fatalf("HTTP 状态码 = %d，期望 %d", w.Code, tc.httpCode)
			}
			var body struct {
				Code    int                    `json:"code"`
				Message string                 `json:"message"`
				Data    map[string]interface{} `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Code != tc.code {
				t.Errorf("业务码 = %d，期望 %d", body.Code, tc.code)
			}
			if body.Message == "" {
				t.Error("响应缺少 message")
			}
			if body.Data == nil {
				t.Error("data 应为空对象而不是 null，保持与 HandleError 一致的语义")
			}
		})
	}
}

func TestHandleSuccessUnchanged(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	HandleSuccess(ctx, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("HTTP 状态码 = %d，期望 200", w.Code)
	}
	var body struct {
		Code    int                    `json:"code"`
		Message string                 `json:"message"`
		Data    map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != CodeOK || body.Message != "success" || body.Data == nil {
		t.Fatalf("HandleSuccess 行为发生变化：%s", w.Body.String())
	}
}
