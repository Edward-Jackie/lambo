package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

var migrationFilePattern = regexp.MustCompile(`^(\d+)_([A-Za-z0-9_.-]+)\.up\.sql$`)

// Migration 是一个版本化的升级脚本。
type Migration struct {
	Version int64
	Name    string
	File    string
	SQL     string
}

// MigrationRunner 从目录读取版本化 .up.sql，按版本升序执行，
// 用 schema_migrations(version, applied_at) 记录已应用版本，重复执行幂等。
// 不引入第三方迁移库，仅依赖当前工程已有的 GORM。
type MigrationRunner struct {
	Dir string
}

func NewMigrationRunner(dir string) *MigrationRunner {
	return &MigrationRunner{Dir: dir}
}

// RunMigrations 是便捷入口；需要「本次应用了哪些版本」时用 MigrationRunner.Run。
func RunMigrations(ctx context.Context, db *gorm.DB, dir string) error {
	_, err := NewMigrationRunner(dir).Run(ctx, db)
	return err
}

// Collect 读取目录下所有 .up.sql，解析版本号并按版本升序排列。
// 空目录、非法命名与重复版本号都会返回含文件名的错误。
func (r *MigrationRunner) Collect() ([]Migration, error) {
	dir := strings.TrimSpace(r.Dir)
	if dir == "" {
		return nil, fmt.Errorf("迁移目录为空")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读取迁移目录 %s 失败：%w", dir, err)
	}
	var migrations []Migration
	seen := map[int64]string{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			// .down.sql 与说明文件属于运维回滚资料，不参与升级。
			continue
		}
		match := migrationFilePattern.FindStringSubmatch(entry.Name())
		if match == nil {
			return nil, fmt.Errorf("迁移文件 %s 命名非法，需为 <数字>_<名称>.up.sql", entry.Name())
		}
		version, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil || version <= 0 {
			return nil, fmt.Errorf("迁移文件 %s 的版本号非法", entry.Name())
		}
		if previous, exists := seen[version]; exists {
			return nil, fmt.Errorf("迁移版本 %d 重复：%s 与 %s", version, previous, entry.Name())
		}
		seen[version] = entry.Name()
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("读取迁移文件 %s 失败：%w", path, err)
		}
		if len(strings.TrimSpace(string(data))) == 0 {
			return nil, fmt.Errorf("迁移文件 %s 为空", entry.Name())
		}
		migrations = append(migrations, Migration{
			Version: version, Name: match[2], File: entry.Name(), SQL: string(data),
		})
	}
	if len(migrations) == 0 {
		return nil, fmt.Errorf("迁移目录 %s 中没有合法的 .up.sql 文件", dir)
	}
	sort.Slice(migrations, func(i, j int) bool { return migrations[i].Version < migrations[j].Version })
	return migrations, nil
}

// Plan 是纯函数：根据已应用版本集合计算待执行迁移，不访问数据库。
// 未知版本（数据库有记录但目录无对应 SQL）与乱序（跳过中间版本）都会报错。
func (r *MigrationRunner) Plan(applied map[int64]bool) ([]Migration, error) {
	all, err := r.Collect()
	if err != nil {
		return nil, err
	}
	return pendingMigrations(all, applied, r.Dir)
}
func pendingMigrations(all []Migration, applied map[int64]bool, dir string) ([]Migration, error) {
	known := make(map[int64]bool, len(all))
	for _, m := range all {
		known[m.Version] = true
	}
	for version := range applied {
		if !known[version] {
			return nil, fmt.Errorf("数据库存在未知迁移版本 %d（目录 %s 中没有对应 .up.sql）", version, dir)
		}
	}
	// 已应用版本必须构成「从最小版本起的连续前缀」：
	// 若某个版本未应用，其后仍有已应用版本，则说明执行顺序被跳过。
	for i, m := range all {
		if applied[m.Version] {
			continue
		}
		for _, later := range all[i+1:] {
			if applied[later.Version] {
				return nil, fmt.Errorf("迁移版本乱序：版本 %d 未应用，但更高版本 %d 已应用", m.Version, later.Version)
			}
		}
		break
	}
	plan := make([]Migration, 0, len(all))
	for _, m := range all {
		if !applied[m.Version] {
			plan = append(plan, m)
		}
	}
	return plan, nil
}

// Run 执行全部未应用迁移，返回本次新应用的文件名列表。
// 每个版本在自己的事务内执行并记录，失败时不会留下半应用状态。
func (r *MigrationRunner) Run(ctx context.Context, db *gorm.DB) ([]string, error) {
	if db == nil {
		return nil, fmt.Errorf("数据库连接为空")
	}
	all, err := r.Collect()
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	var executed []string
	for {
		file, err := r.applyNext(ctx, pool, all)
		if err != nil {
			return executed, err
		}
		if file == "" {
			return executed, nil
		}
		executed = append(executed, file)
	}
}

// 版本读取、脚本执行和记录共用一个原生事务；并发迁移者拿锁后重新制定计划。
func (r *MigrationRunner) applyNext(ctx context.Context, pool *sql.DB, all []Migration) (string, error) {
	tx, err := pool.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext('lambo.database.migrate'))"); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, createSchemaMigrationsSQL); err != nil {
		return "", fmt.Errorf("创建版本表：%w", err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return "", err
	}
	applied := map[int64]bool{}
	for rows.Next() {
		var version int64
		if err = rows.Scan(&version); err != nil {
			rows.Close()
			return "", err
		}
		applied[version] = true
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return "", err
	}
	rows.Close()
	plan, err := pendingMigrations(all, applied, r.Dir)
	if err != nil {
		return "", err
	}
	if len(plan) == 0 {
		return "", tx.Commit()
	}
	m := plan[0]
	if _, err = tx.ExecContext(ctx, m.SQL); err != nil {
		return "", fmt.Errorf("迁移 %s 执行失败：%w", m.File, err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES ($1,$2)`, m.Version, time.Now().UTC()); err != nil {
		return "", fmt.Errorf("记录迁移版本 %d：%w", m.Version, err)
	}
	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("提交迁移 %s：%w", m.File, err)
	}
	return m.File, nil
}

const createSchemaMigrationsSQL = `CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`

// splitStatements 把 DDL 脚本拆成可逐条执行的语句：去掉 -- 注释，按分号切分。
// 基线 SQL 只含 DDL，不含函数体或字符串内分号，故该拆分足够且不依赖多语句协议。
func splitStatements(script string) []string {
	var builder strings.Builder
	for _, line := range strings.Split(script, "\n") {
		if idx := strings.Index(line, "--"); idx >= 0 {
			line = line[:idx]
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		builder.WriteString(line)
		builder.WriteByte('\n')
	}
	var statements []string
	for _, part := range strings.Split(builder.String(), ";") {
		if statement := strings.TrimSpace(part); statement != "" {
			statements = append(statements, statement)
		}
	}
	return statements
}
