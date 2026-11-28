package db

import (
	"os"
	"path/filepath"
	"testing"
)

// writeSeed 在临时根目录下创建占位种子文件，用于验证种子发现顺序。
func writeSeed(t *testing.T, root, rel string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("创建目录失败：%v", err)
	}
	if err := os.WriteFile(path, []byte("-- seed\n"), 0o644); err != nil {
		t.Fatalf("写入种子失败：%v", err)
	}
}

// TestCollectSeedPlan 锁住「先部门岗位/字典、再模块菜单」的顺序，
// 并确保契约生成的 *_dict.sql 只进 SQL 段、不会被当成 v3 菜单种子重复安装。
func TestCollectSeedPlan(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{
		"backend/internal/system/repository/seed/dept_post.sql",
		"backend/internal/system/repository/seed/dict_seed.sql",
		"backend/internal/business/seed/category_dict.sql",
		"backend/internal/business/seed/leave_request_dict.sql",
		"backend/internal/business/seed/category.sql",
		"backend/internal/business/seed/leave_request.sql",
		"backend/internal/system/seed/audit.sql",
		"backend/internal/system/seed/config.sql",
		"backend/internal/system/seed/dict.sql",
		"backend/internal/system/seed/file.sql",
	} {
		writeSeed(t, root, rel)
	}

	sqlSeeds, menus := collectSeedPlan(root)

	wantSQL := []string{
		filepath.Join("backend", "internal", "system", "repository", "seed", "dept_post.sql"),
		filepath.Join("backend", "internal", "system", "repository", "seed", "dict_seed.sql"),
		filepath.Join("backend", "internal", "business", "seed", "category_dict.sql"),
		filepath.Join("backend", "internal", "business", "seed", "leave_request_dict.sql"),
	}
	if len(sqlSeeds) != len(wantSQL) {
		t.Fatalf("SQL 种子数量应为 %d，得到 %v", len(wantSQL), sqlSeeds)
	}
	for i, want := range wantSQL {
		if sqlSeeds[i] != want {
			t.Fatalf("SQL 种子第 %d 项应为 %s，得到 %s", i, want, sqlSeeds[i])
		}
	}

	wantMenus := []string{"audit", "category", "config", "dict", "file", "leave_request"}
	if len(menus) != len(wantMenus) {
		t.Fatalf("菜单种子应为 %v，得到 %v", wantMenus, menus)
	}
	for i, want := range wantMenus {
		if menus[i] != want {
			t.Fatalf("菜单第 %d 项应为 %s，得到 %s", i, want, menus[i])
		}
	}
	for _, name := range menus {
		// *_dict.sql 已归入 SQL 段，不能再作为菜单模块出现。
		if name == "category_dict" || name == "leave_request_dict" {
			t.Fatalf("契约字典不应出现在菜单段：%s", name)
		}
	}
}

// TestCollectSeedPlanMissingDirs 确保目录不存在时不 panic，返回固定 SQL 前缀和空菜单。
func TestCollectSeedPlanMissingDirs(t *testing.T) {
	root := t.TempDir()
	sqlSeeds, menus := collectSeedPlan(root)
	if len(sqlSeeds) != 2 {
		t.Fatalf("缺少目录时仍应返回两条固定 SQL 种子，得到 %v", sqlSeeds)
	}
	if len(menus) != 0 {
		t.Fatalf("缺少目录时不应发现菜单，得到 %v", menus)
	}
}

// TestResolveDSNForPrecedence 明确显式参数优先于环境变量。
func TestResolveDSNForPrecedence(t *testing.T) {
	t.Setenv("LAMBO_POSTGRES_DSN", "postgres://env/db")
	got, err := resolveDSNFor(t.TempDir(), "postgres://flag/db")
	if err != nil {
		t.Fatalf("显式 DSN 不应报错：%v", err)
	}
	if got != "postgres://flag/db" {
		t.Fatalf("显式 DSN 应优先，得到 %s", got)
	}
	got, err = resolveDSNFor(t.TempDir(), "")
	if err != nil || got != "postgres://env/db" {
		t.Fatalf("无显式 DSN 时应回退环境变量，得到 %s / %v", got, err)
	}
}
