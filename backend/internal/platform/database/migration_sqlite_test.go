package database

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func sqliteMigrationDB(t *testing.T, path string) *gorm.DB {
	t.Helper()
	conf := viper.New()
	conf.Set("data.driver", config.SQLite)
	conf.Set("data.sqlite.dsn", path)
	db, closeDB, err := NewScriptDb(conf, &log.Logger{Logger: zap.NewNop()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeDB)
	return db
}

func TestSQLiteMigrationUpgradeAndRollback(t *testing.T) {
	db := sqliteMigrationDB(t, filepath.Join(t.TempDir(), "db.sqlite"))
	source := filepath.Join("..", "..", "..", "migrations")
	dir := t.TempDir()
	target := filepath.Join(dir, "sqlite")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	copyVersion := func(name string) {
		t.Helper()
		for _, folder := range []string{"", "sqlite"} {
			data, err := os.ReadFile(filepath.Join(source, folder, name))
			if folder == "sqlite" && os.IsNotExist(err) {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, folder, name), data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	copyVersion("000001_init.up.sql")
	copyVersion("000002_iam_delegation.up.sql")
	runner := NewMigrationRunner(dir)
	if files, err := runner.Run(context.Background(), db); err != nil || len(files) != 2 {
		t.Fatalf("首次迁移 = %v，错误 = %v", files, err)
	}
	// 模拟旧库只有部分归属字段，已有记录的值应在升级后保留。
	for _, statement := range []string{
		"ALTER TABLE category ADD COLUMN created_by BIGINT",
		"INSERT INTO category(name, status, sort, created_by) VALUES ('保留记录', 1, 0, 42)",
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	copyVersion("000003_category_scope.up.sql")
	if files, err := runner.Run(context.Background(), db); err != nil || !slices.Equal(files, []string{"000003_category_scope.up.sql"}) {
		t.Fatalf("升级迁移 = %v，错误 = %v", files, err)
	}
	var count int
	if err := db.Raw("SELECT COUNT(*) FROM category WHERE created_by=42 AND dept_id IS NULL").Scan(&count).Error; err != nil || count != 1 {
		t.Fatalf("升级后原记录数 = %d，错误 = %v", count, err)
	}
	if err := db.Raw("SELECT COUNT(*) FROM pragma_index_list('category') WHERE name IN ('idx_category_created_by','idx_category_dept_id')").Scan(&count).Error; err != nil || count != 2 {
		t.Fatalf("归属索引数 = %d，错误 = %v", count, err)
	}
	if files, err := runner.Run(context.Background(), db); err != nil || len(files) != 0 {
		t.Fatalf("重复迁移 = %v，错误 = %v", files, err)
	}

	bad := "INSERT INTO category(name, status, sort) VALUES ('回滚;测试',1,0); INSERT INTO missing_table VALUES(1);"
	path := filepath.Join(dir, "000004_custom.up.sql")
	if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runner.Run(context.Background(), db); err == nil || !strings.Contains(err.Error(), "000004_custom") {
		t.Fatalf("自定义迁移应失败并注明文件名，实际 %v", err)
	}
	if err := db.Raw("SELECT COUNT(*) FROM category").Scan(&count).Error; err != nil || count != 1 {
		t.Fatalf("回滚后分类数 = %d，错误 = %v", count, err)
	}
	if err := os.WriteFile(path, []byte("INSERT INTO category(name, status, sort) VALUES ('重试;成功',1,0);"), 0o600); err != nil {
		t.Fatal(err)
	}
	if files, err := runner.Run(context.Background(), db); err != nil || !slices.Equal(files, []string{"000004_custom.up.sql"}) {
		t.Fatalf("修复后重跑 = %v，错误 = %v", files, err)
	}
}

func TestSQLiteConcurrentMigrations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared.sqlite")
	databases := []*gorm.DB{sqliteMigrationDB(t, path), sqliteMigrationDB(t, path)}
	runner := NewMigrationRunner(filepath.Join("..", "..", "..", "migrations"))
	type result struct {
		files []string
		err   error
	}
	start := make(chan struct{})
	results := make(chan result, len(databases))
	for _, db := range databases {
		go func(db *gorm.DB) {
			<-start
			files, err := runner.Run(context.Background(), db)
			results <- result{files, err}
		}(db)
	}
	close(start)
	var files []string
	for range databases {
		r := <-results
		if r.err != nil {
			t.Fatal(r.err)
		}
		files = append(files, r.files...)
	}
	slices.Sort(files)
	versions, err := runner.Collect()
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, version := range versions {
		want = append(want, version.File)
	}
	if !slices.Equal(files, want) {
		t.Fatalf("两个独立连接合计执行 %v，预期每版只执行一次", files)
	}
}
