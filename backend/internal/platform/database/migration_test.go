package database

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeMigrationFiles 在临时目录里构造迁移文件，全程不接触真实数据库。
func writeMigrationFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func threeVersionFiles() map[string]string {
	return map[string]string{
		"000001_init.up.sql":    "CREATE TABLE a (id BIGINT);",
		"000002_seed.up.sql":    "INSERT INTO a (id) VALUES (1);",
		"000003_indexes.up.sql": "CREATE INDEX idx_a_id ON a (id);",
	}
}

func TestCollectOrdersByVersionAndIgnoresNonUp(t *testing.T) {
	files := threeVersionFiles()
	files["000001_init.down.sql"] = "DROP TABLE a;"
	files["README.md"] = "迁移说明"
	files["000003_indexes.up.sql.bak"] = "备份"
	runner := NewMigrationRunner(writeMigrationFiles(t, files))
	migrations, err := runner.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(migrations) != 3 {
		t.Fatalf("应收集 3 个升级脚本，实际 %d", len(migrations))
	}
	wantVersions := []int64{1, 2, 3}
	wantNames := []string{"init", "seed", "indexes"}
	for i, m := range migrations {
		if m.Version != wantVersions[i] || m.Name != wantNames[i] {
			t.Errorf("第 %d 个迁移 = %d/%s，期望 %d/%s", i, m.Version, m.Name, wantVersions[i], wantNames[i])
		}
	}
}

func TestCollectRejectsDuplicateVersion(t *testing.T) {
	dir := writeMigrationFiles(t, map[string]string{
		"000001_a.up.sql": "SELECT 1;",
		"000001_b.up.sql": "SELECT 2;",
	})
	if _, err := NewMigrationRunner(dir).Collect(); err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("重复版本号应报错，实际：%v", err)
	}
}

func TestCollectRejectsBadNameAndEmptyDir(t *testing.T) {
	badNameDir := writeMigrationFiles(t, map[string]string{"bad.up.sql": "SELECT 1;"})
	if _, err := NewMigrationRunner(badNameDir).Collect(); err == nil || !strings.Contains(err.Error(), "命名非法") {
		t.Fatalf("非法文件命名应报错，实际：%v", err)
	}
	emptyDir := t.TempDir()
	if _, err := NewMigrationRunner(emptyDir).Collect(); err == nil || !strings.Contains(err.Error(), "没有合法") {
		t.Fatalf("空迁移目录应报错，实际：%v", err)
	}
	if _, err := NewMigrationRunner("  ").Collect(); err == nil {
		t.Fatal("空目录路径应报错")
	}
}

func TestCollectRejectsBlankFile(t *testing.T) {
	dir := writeMigrationFiles(t, map[string]string{"000001_empty.up.sql": "  \n"})
	if _, err := NewMigrationRunner(dir).Collect(); err == nil {
		t.Fatal("空白迁移文件应报错")
	}
}

func TestPlanIsIdempotent(t *testing.T) {
	runner := NewMigrationRunner(writeMigrationFiles(t, threeVersionFiles()))
	cases := []struct {
		name        string
		applied     map[int64]bool
		wantVersion []int64
	}{
		{"全新库", nil, []int64{1, 2, 3}},
		{"已应用第一个版本", map[int64]bool{1: true}, []int64{2, 3}},
		{"全部已应用（幂等）", map[int64]bool{1: true, 2: true, 3: true}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := runner.Plan(tc.applied)
			if err != nil {
				t.Fatal(err)
			}
			if len(plan) != len(tc.wantVersion) {
				t.Fatalf("计划长度 = %d，期望 %d", len(plan), len(tc.wantVersion))
			}
			for i, m := range plan {
				if m.Version != tc.wantVersion[i] {
					t.Errorf("第 %d 个待执行版本 = %d，期望 %d", i, m.Version, tc.wantVersion[i])
				}
			}
		})
	}
}

func TestPlanRejectsUnknownVersion(t *testing.T) {
	runner := NewMigrationRunner(writeMigrationFiles(t, threeVersionFiles()))
	if _, err := runner.Plan(map[int64]bool{99: true}); err == nil || !strings.Contains(err.Error(), "未知迁移版本") {
		t.Fatalf("数据库出现未知版本应报错，实际：%v", err)
	}
}

func TestPlanRejectsOutOfOrder(t *testing.T) {
	runner := NewMigrationRunner(writeMigrationFiles(t, threeVersionFiles()))
	// 版本 2 未应用但版本 3 已应用，属于跳过中间版本的乱序状态。
	if _, err := runner.Plan(map[int64]bool{1: true, 3: true}); err == nil || !strings.Contains(err.Error(), "乱序") {
		t.Fatalf("跳版本应报乱序错误，实际：%v", err)
	}
}

func TestSplitStatements(t *testing.T) {
	script := `-- 整行注释
CREATE TABLE a (id BIGINT); -- 行内注释

CREATE INDEX idx_a_id ON a (id);
`
	statements := splitStatements(script)
	if len(statements) != 2 {
		t.Fatalf("应拆出 2 条语句，实际 %d：%#v", len(statements), statements)
	}
	if !strings.HasPrefix(statements[0], "CREATE TABLE") || !strings.HasPrefix(statements[1], "CREATE INDEX") {
		t.Fatalf("语句内容不正确：%#v", statements)
	}
	for _, statement := range statements {
		if strings.Contains(statement, "--") || strings.Contains(statement, ";") {
			t.Errorf("语句仍含注释或分号：%q", statement)
		}
	}
	if len(splitStatements("-- 只有注释\n")) != 0 {
		t.Error("纯注释脚本不应产生可执行语句")
	}
}

func TestRunMigrationsRejectsNilDB(t *testing.T) {
	// nil 数据库在访问连接前即返回错误，因此无需真实 PostgreSQL。
	dir := writeMigrationFiles(t, threeVersionFiles())
	if err := RunMigrations(context.Background(), nil, dir); err == nil || !strings.Contains(err.Error(), "数据库连接为空") {
		t.Fatalf("空数据库应返回明确错误，实际：%v", err)
	}
}

func TestBaselineMigrationScriptIsParsable(t *testing.T) {
	// 不连数据库，只验证仓库里的基线 SQL 能被版本收集与语句拆分正确处理。
	dir := filepath.Join("..", "..", "..", "migrations")
	migrations, err := NewMigrationRunner(dir).Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(migrations) != 1 || migrations[0].Version != 1 || migrations[0].Name != "init" {
		t.Fatalf("基线应只有 000001_init.up.sql，实际：%#v", migrations)
	}
	statements := splitStatements(migrations[0].SQL)
	if len(statements) < 18 {
		t.Fatalf("基线应至少覆盖 18 张表，实际拆出 %d 条语句", len(statements))
	}
	for _, statement := range statements {
		if strings.Contains(statement, "--") || strings.Contains(statement, ";") {
			t.Errorf("拆分后语句仍含注释或分号：%q", statement)
		}
		if !strings.HasPrefix(statement, "CREATE ") {
			t.Errorf("基线迁移应只含 CREATE 语句，实际：%q", statement)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "000001_init.down.sql")); err != nil {
		t.Errorf("基线回滚脚本应存在：%v", err)
	}
}
