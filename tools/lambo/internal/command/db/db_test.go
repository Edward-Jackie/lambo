package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocateSeedRejectsAmbiguousModule(t *testing.T) {
	root := t.TempDir()
	for _, domain := range []string{"business", "system"} {
		dir := filepath.Join(root, "backend", "internal", domain, "seed")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "course.sql"), []byte("-- 教务种子"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := locateSeed(root, "course"); err == nil {
		t.Fatal("同名模块必须在连接前拒绝")
	}
}
