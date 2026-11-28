package blueprint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
)

func writeTestFile(t *testing.T, root, path string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("package placeholder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestHandwrittenAnchors 保证 Codemap 只把「四层 + service 单测齐全」标为已实现，
// 避免把仅有生成骨架的流程契约误报成业务闭环已完成。
func TestHandwrittenAnchors(t *testing.T) {
	root := t.TempDir()
	crud := &contract.Contract{Name: "category", Domain: "business"}
	if _, ok := handwrittenAnchors(root, crud); ok {
		t.Fatal("普通 CRUD 契约不应判定为流程手写实现")
	}
	flow := &contract.Contract{
		Name: "leave-request", Domain: "business",
		Actions: []contract.ActionDef{{Name: "submit"}},
	}
	if _, ok := handwrittenAnchors(root, flow); ok {
		t.Fatal("没有任何手写文件时不应判定为已实现")
	}
	required := []string{
		"backend/internal/business/model/leave_request.go",
		"backend/internal/business/repository/leave_request.go",
		"backend/internal/business/service/leave_request.go",
		"backend/internal/business/service/leave_request_test.go",
		"backend/internal/business/handler/leave_request.go",
	}
	for _, path := range required[:len(required)-1] {
		writeTestFile(t, root, path)
	}
	if _, ok := handwrittenAnchors(root, flow); ok {
		t.Fatal("缺少 handler 层时不应判定为已实现")
	}
	writeTestFile(t, root, required[len(required)-1])
	writeTestFile(t, root, "frontend/apps/web-ele/src/views/business/leave-request/index.vue")
	anchors, ok := handwrittenAnchors(root, flow)
	if !ok {
		t.Fatal("四层与 service 单测齐全后应判定为已实现")
	}
	joined := strings.Join(anchors, "|")
	for _, want := range append(required, "frontend/apps/web-ele/src/views/business/leave-request/index.vue") {
		if !strings.Contains(joined, want) {
			t.Errorf("实现锚点缺少 %s：%s", want, joined)
		}
	}
}
