package resp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCodeConstants(t *testing.T) {
	cases := []struct {
		name string
		got  int
		want int
	}{
		{"CodeOK", CodeOK, 0},
		{"CodeInvalid", CodeInvalid, 40001},
		{"CodeUnauthorized", CodeUnauthorized, 40101},
		{"CodeForbidden", CodeForbidden, 40301},
		{"CodeNotFound", CodeNotFound, 40401},
		{"CodeConflict", CodeConflict, 40901},
		{"CodeTooLarge", CodeTooLarge, 41301},
		{"CodeInternal", CodeInternal, 50001},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %d，期望 %d", c.name, c.got, c.want)
		}
	}
}

func TestHTTPStatus(t *testing.T) {
	cases := []struct {
		code int
		want int
	}{
		{CodeOK, http.StatusOK},
		{CodeInvalid, http.StatusBadRequest},
		{CodeUnauthorized, http.StatusUnauthorized},
		{CodeForbidden, http.StatusForbidden},
		{CodeNotFound, http.StatusNotFound},
		{CodeConflict, http.StatusConflict},
		{CodeTooLarge, http.StatusRequestEntityTooLarge},
		{CodeInternal, http.StatusInternalServerError},
		{999999, http.StatusInternalServerError},
	}
	for _, c := range cases {
		if got := HTTPStatus(c.code); got != c.want {
			t.Errorf("HTTPStatus(%d) = %d，期望 %d", c.code, got, c.want)
		}
	}
}

func TestHandleSuccessKeepsCodeZero(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	HandleSuccess(ctx, map[string]string{"k": "v"})
	if w.Code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", w.Code)
	}
	var body struct {
		Code    int               `json:"code"`
		Message string            `json:"message"`
		Data    map[string]string `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != CodeOK || body.Message != "success" || body.Data["k"] != "v" {
		t.Fatalf("响应内容异常：%s", w.Body.String())
	}
}

func TestConvenienceWrappers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("OK", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		OK(ctx, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("OK 状态码 = %d", w.Code)
		}
		var body struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Code != CodeOK {
			t.Fatalf("OK code = %d，期望 0", body.Code)
		}
	})

	t.Run("Fail", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		Fail(ctx, CodeNotFound, "资源不存在")
		if w.Code != http.StatusNotFound {
			t.Fatalf("Fail 状态码 = %d，期望 404", w.Code)
		}
		var body struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Code != CodeNotFound || body.Message != "资源不存在" {
			t.Fatalf("Fail 响应内容异常：%s", w.Body.String())
		}
	})

	t.Run("FailWithData", func(t *testing.T) {
		w := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(w)
		FailWithData(ctx, CodeTooLarge, "请求体过大", map[string]string{"limit": "1MiB"})
		if w.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("FailWithData 状态码 = %d，期望 413", w.Code)
		}
		var body struct {
			Code int               `json:"code"`
			Data map[string]string `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Code != CodeTooLarge || body.Data["limit"] != "1MiB" {
			t.Fatalf("FailWithData 响应内容异常：%s", w.Body.String())
		}
	})
}
