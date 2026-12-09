package blueprint

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type publishTestWriter func([]byte) (int, error)

func (f publishTestWriter) Write(p []byte) (int, error) { return f(p) }

func TestPublishContractOutputsRecoversHandwrittenFiles(t *testing.T) {
	const old = "// 自定义开头\n// #region lambo:generated\n旧值\n// #endregion lambo:generated\n// 手写结尾\n"
	const generated = "// #region lambo:generated\n新值\n// #endregion lambo:generated\n"

	for _, phase := range []string{"暂存失败", "部分发布后失败", "成功和重试"} {
		t.Run(phase, func(t *testing.T) {
			root := t.TempDir()
			existing := filepath.Join(root, "old.ts")
			if err := os.WriteFile(existing, []byte(old), 0600); err != nil {
				t.Fatal(err)
			}
			unchanged := filepath.Join(root, "stable.ts")
			if err := os.WriteFile(unchanged, []byte("一致"), 0644); err != nil {
				t.Fatal(err)
			}
			target := "later.ts"
			if phase == "暂存失败" {
				target = "future/later.ts"
			}
			outputs := []generatedOutput{
				{Path: "old.ts", Data: []byte(generated)},
				{Path: "added.ts", Data: []byte("新增")},
				{Path: target, Data: []byte("本批内容")},
				{Path: "stable.ts", Data: []byte("一致")},
			}
			var out io.Writer = io.Discard
			if phase != "成功和重试" {
				// 所有目标已完成初检时，模拟外部进程占用某个路径。
				out = publishTestWriter(func(p []byte) (int, error) {
					if strings.Contains(string(p), "一致 stable.ts") {
						conflict := target
						if phase == "暂存失败" {
							conflict = "future"
						}
						if err := os.WriteFile(filepath.Join(root, conflict), []byte("外部内容"), 0644); err != nil {
							t.Fatal(err)
						}
					}
					return len(p), nil
				})
			}
			err := publishContractOutputs(root, outputs, out)
			want := old
			if phase == "成功和重试" {
				if err != nil {
					t.Fatal(err)
				}
				if err := publishContractOutputs(root, outputs, io.Discard); err != nil {
					t.Fatalf("重复生成：%v", err)
				}
				want = strings.Replace(old, "旧值", "新值", 1)
			} else {
				if err == nil {
					t.Fatal("预期生成失败")
				}
				if _, err := os.Stat(filepath.Join(root, "added.ts")); !os.IsNotExist(err) {
					t.Fatalf("残留本批新文件：%v", err)
				}
				if phase == "部分发布后失败" {
					data, err := os.ReadFile(filepath.Join(root, target))
					if err != nil || string(data) != "外部内容" {
						t.Fatalf("外部写入遭覆盖：%q，%v", data, err)
					}
				}
			}
			data, err := os.ReadFile(existing)
			if err != nil || string(data) != want {
				t.Fatalf("原文件或手写内容不符：%q，%v", data, err)
			}
			info, err := os.Stat(existing)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != 0600 {
				t.Errorf("原文件权限发生变化：%v", info.Mode())
			}
			workDirs, err := filepath.Glob(filepath.Join(root, ".lambo-generate-*"))
			if err != nil || len(workDirs) != 0 {
				t.Fatalf("暂存未清理：%v，%v", workDirs, err)
			}
		})
	}
}
