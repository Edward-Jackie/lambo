package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 就绪探针由并行实现以 resp 包装格式返回；本文件按实际契约验证，
// 与 readyz_test.go 的角度互补（重点在存活探针不受依赖影响、ping 实时执行）。
func assertProbeStatus(t *testing.T, w *httptest.ResponseRecorder, code int, status string) {
	t.Helper()
	if w.Code != code {
		t.Fatalf("状态码 = %d，期望 %d，响应体：%s", w.Code, code, w.Body.String())
	}
	var body struct {
		Code int `json:"code"`
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.Status != status {
		t.Errorf("data.status = %q，期望 %q，响应体：%s", body.Data.Status, status, w.Body.String())
	}
}

func TestProbeHealthzAlwaysOK(t *testing.T) {
	// 存活探针不执行依赖检查：即使 ping 失败也必须返回 200。
	r := NewEngineWithChecks(func() error { return errors.New("db down") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	assertProbeStatus(t, w, http.StatusOK, "ok")
}

func TestProbeReadyzSuccess(t *testing.T) {
	called := false
	r := NewEngineWithChecks(func() error {
		called = true
		return nil
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	assertProbeStatus(t, w, http.StatusOK, "ready")
	if !called {
		t.Error("就绪探针应调用 ping")
	}
}

func TestProbeReadyzFailure(t *testing.T) {
	r := NewEngineWithChecks(func() error { return errors.New("db down") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	assertProbeStatus(t, w, http.StatusServiceUnavailable, "degraded")
}

func TestProbeReadyzWithoutPing(t *testing.T) {
	r := NewEngineWithChecks(nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	assertProbeStatus(t, w, http.StatusServiceUnavailable, "degraded")
}
