package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func readyzBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestNewEngineKeepsHealthz(t *testing.T) {
	r := NewEngine()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("/healthz 状态码 = %d，期望 200", w.Code)
	}
	body := readyzBody(t, w)
	if body["code"] != float64(0) {
		t.Fatalf("/healthz code = %v，期望 0", body["code"])
	}
}

func TestNewEngineReadyzDegradedWithoutCheck(t *testing.T) {
	r := NewEngine()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("未注入检查时 /readyz 状态码 = %d，期望 503", w.Code)
	}
	body := readyzBody(t, w)
	data, _ := body["data"].(map[string]interface{})
	if data["status"] != "degraded" {
		t.Fatalf("未注入检查时 /readyz 状态 = %v，期望 degraded", data["status"])
	}
}

func TestNewEngineWithChecksReady(t *testing.T) {
	r := NewEngineWithChecks(func() error { return nil })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("检查通过时 /readyz 状态码 = %d，期望 200", w.Code)
	}
	body := readyzBody(t, w)
	data, _ := body["data"].(map[string]interface{})
	if data["status"] != "ready" {
		t.Fatalf("检查通过时 /readyz 状态 = %v，期望 ready", data["status"])
	}
}

func TestNewEngineWithChecksFailedPing(t *testing.T) {
	r := NewEngineWithChecks(func() error { return errors.New("连接被拒绝") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("检查失败时 /readyz 状态码 = %d，期望 503", w.Code)
	}
	body := readyzBody(t, w)
	data, _ := body["data"].(map[string]interface{})
	if data["status"] != "degraded" || data["reason"] != "连接被拒绝" {
		t.Fatalf("检查失败时 /readyz 内容异常：%v", data)
	}
}

func TestNewEngineWithChecksLivePing(t *testing.T) {
	ready := false
	r := NewEngineWithChecks(func() error {
		if !ready {
			return errors.New("尚未就绪")
		}
		return nil
	})
	first := httptest.NewRecorder()
	r.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if first.Code != http.StatusServiceUnavailable {
		t.Fatalf("首次检查状态码 = %d，期望 503", first.Code)
	}
	ready = true
	second := httptest.NewRecorder()
	r.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if second.Code != http.StatusOK {
		t.Fatalf("恢复后检查状态码 = %d，期望 200", second.Code)
	}
}

func TestPingFromDBNil(t *testing.T) {
	if err := PingFromDB(nil)(); err == nil {
		t.Fatal("nil 数据库连接应返回错误")
	}
}

func TestRequestIDHeaderOnEngine(t *testing.T) {
	r := NewEngine()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if got := w.Header().Get(RequestIDHeader); !validRequestID(got) {
		t.Fatalf("引擎响应缺少合法请求 ID 头：%q", got)
	}
}
