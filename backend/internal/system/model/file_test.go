package model

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAllowedExtensionWhitelist(t *testing.T) {
	for _, name := range []string{"report.PDF", "photo.JPG", "data.csv", "archive.zip"} {
		ext, contentType, ok := AllowedExtension(name)
		if !ok || ext == "" || contentType == "" {
			t.Fatalf("白名单类型 %q 应被允许", name)
		}
		if !strings.HasPrefix(ext, ".") {
			t.Fatalf("扩展名应规范化为小写带点形式，实际 %q", ext)
		}
	}
	for _, name := range []string{"virus.exe", "script.sh", "page.php", "run.bat", "noext"} {
		if _, _, ok := AllowedExtension(name); ok {
			t.Fatalf("非白名单类型 %q 应被拒绝", name)
		}
	}
}

func TestNormalizeFileNameBlocksTraversal(t *testing.T) {
	for _, raw := range []string{
		"../../etc/passwd.txt", "..\\..\\secret.pdf", "a/b/../report.csv",
		"/etc/hosts.txt", ".env.json", "..", ".", "",
	} {
		if got, err := NormalizeFileName(raw); err == nil {
			t.Fatalf("危险文件名 %q 应被拒绝，却被规范化为 %q", raw, got)
		}
	}
	for raw, want := range map[string]string{
		"报表 2024.pdf":         "报表_2024.pdf",
		"my report@2024.xlsx": "my_report_2024.xlsx",
	} {
		got, err := NormalizeFileName(raw)
		if err != nil {
			t.Fatalf("合法文件名 %q 应被接受：%v", raw, err)
		}
		if got != want {
			t.Fatalf("规范化结果 %q -> %q，期望 %q", raw, got, want)
		}
		if strings.ContainsAny(got, "/\\") || strings.Contains(got, "..") {
			t.Fatalf("规范化结果仍含路径片段：%q", got)
		}
	}
}

func TestValidateFileSize(t *testing.T) {
	if err := ValidateFileSize(0); err == nil {
		t.Fatal("空文件应被拒绝")
	}
	if err := ValidateFileSize(-1); err == nil {
		t.Fatal("负大小应被拒绝")
	}
	if err := ValidateFileSize(MaxFileSize); err != nil {
		t.Fatalf("等于上限应被允许：%v", err)
	}
	if err := ValidateFileSize(MaxFileSize + 1); err == nil {
		t.Fatal("超过 10MiB 应被拒绝")
	}
}

func TestSafeStoredPathBlocksEscape(t *testing.T) {
	root := t.TempDir()
	// 合法相对路径
	full, err := SafeStoredPath(root, filepath.Join("2026/01", "abc.png"))
	if err != nil {
		t.Fatalf("合法路径应通过：%v", err)
	}
	if !strings.HasPrefix(full, root) {
		t.Fatalf("解析结果应位于根目录内，实际 %q", full)
	}
	// 各种越界尝试
	for _, relative := range []string{
		"../outside.txt", "../../etc/passwd", "/etc/passwd",
		"2026/../../../escape.png", "..",
	} {
		if _, err := SafeStoredPath(root, relative); err == nil {
			t.Fatalf("越界路径 %q 应被拒绝", relative)
		}
	}
}
