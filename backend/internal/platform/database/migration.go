package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Edward-Jackie/lambo/backend/pkg/config"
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

// 根目录定义版本序列。同名的方言脚本只覆盖该版本的 SQL，通用版本和自定义目录使用同一规则。
func (r *MigrationRunner) collectForDialect(dialect string) ([]Migration, error) {
	all, err := r.Collect()
	if err != nil || dialect == config.Postgres {
		return all, err
	}
	for i, migration := range all {
		path := filepath.Join(r.Dir, dialect, migration.File)
		content, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("读取方言迁移 %s：%w", path, err)
		}
		if strings.TrimSpace(string(content)) == "" {
			return nil, fmt.Errorf("方言迁移 %s 为空", path)
		}
		all[i].SQL = string(content)
	}
	return all, nil
}

// Run 按版本执行并返回新应用的文件名。MySQL 的 DDL 会隐式提交，其脚本须可在中断后重跑。
func (r *MigrationRunner) Run(ctx context.Context, db *gorm.DB) (executed []string, err error) {
	if db == nil {
		return nil, fmt.Errorf("数据库连接为空")
	}
	dialect := db.Dialector.Name()
	all, err := r.collectForDialect(dialect)
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	conn, err := pool.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if dialect == config.MySQL {
		if err := acquireMySQLMigrationLock(ctx, conn); err != nil {
			return nil, err
		}
		defer func() { err = errors.Join(err, releaseMySQLMigrationLock(conn)) }()
		// 提前建表，避免 MySQL 的隐式提交拆开后续纯数据迁移及其版本记录。
		if _, err := conn.ExecContext(ctx, portableSchemaMigrationsSQL+" ENGINE=InnoDB"); err != nil {
			return nil, fmt.Errorf("创建版本表：%w", err)
		}
	}
	for {
		file, err := r.applyNext(ctx, conn, dialect, all)
		if err != nil {
			return executed, err
		}
		if file == "" {
			return executed, nil
		}
		executed = append(executed, file)
	}
}

// MySQL 命名锁属于连接；以库名计算锁名，迁移期间始终使用同一连接。
const mysqlMigrationLockName = `SHA2(CONCAT(DATABASE(), '.lambo.database.migrate'), 256)`

func acquireMySQLMigrationLock(ctx context.Context, conn *sql.Conn) error {
	var got sql.NullInt64
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK("+mysqlMigrationLockName+", 60)").Scan(&got); err != nil {
		// 服务器可能已授予锁但客户端未收到结果，此连接不能再复用。
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		return fmt.Errorf("获取迁移锁：%w", err)
	}
	if !got.Valid || got.Int64 != 1 {
		return fmt.Errorf("获取 MySQL 数据库迁移锁失败")
	}
	return nil
}

func releaseMySQLMigrationLock(conn *sql.Conn) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var released sql.NullInt64
	err := conn.QueryRowContext(ctx, "SELECT RELEASE_LOCK("+mysqlMigrationLockName+")").Scan(&released)
	if err == nil && released.Valid && released.Int64 == 1 {
		return nil
	}
	// 连接关闭会释放会话锁，不能把锁状态未知的连接归还连接池。
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	if err != nil {
		return fmt.Errorf("释放迁移锁：%w", err)
	}
	return fmt.Errorf("MySQL 迁移连接未持有预期的数据库锁")
}

// 在事务内重新读取版本。SQLite 创建版本表时获取写锁；PostgreSQL 沿用原事务锁。
func (r *MigrationRunner) applyNext(ctx context.Context, conn *sql.Conn, dialect string, all []Migration) (string, error) {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	versionParam := "?"
	switch dialect {
	case config.Postgres:
		versionParam = "$1"
		if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext('lambo.database.migrate'))"); err == nil {
			_, err = tx.ExecContext(ctx, createSchemaMigrationsSQL)
		}
	case config.SQLite:
		_, err = tx.ExecContext(ctx, portableSchemaMigrationsSQL)
	case config.MySQL:
		// 版本表已由同一连接在命名锁内创建。
	default:
		return "", fmt.Errorf("迁移不支持数据库 %q", dialect)
	}
	if err != nil {
		return "", fmt.Errorf("准备迁移版本表：%w", err)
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
	if err := executeMigration(ctx, tx, m.SQL); err != nil {
		return "", fmt.Errorf("迁移 %s 执行失败：%w", m.File, err)
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations(version,applied_at) VALUES ("+versionParam+",CURRENT_TIMESTAMP)", m.Version); err != nil {
		return "", fmt.Errorf("记录迁移版本 %d：%w", m.Version, err)
	}
	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("提交迁移 %s：%w", m.File, err)
	}
	return m.File, nil
}

// 普通脚本原样执行，保留字符串、触发器等语句中的分号。以条件注释开头的脚本按段执行，
// 条件必须返回一个布尔值，用于缺少 ADD COLUMN / CREATE INDEX IF NOT EXISTS 的数据库。
func executeMigration(ctx context.Context, tx *sql.Tx, script string) error {
	const marker = "-- lambo:when "
	body, conditional := strings.CutPrefix(strings.TrimSpace(script), marker)
	if !conditional {
		_, err := tx.ExecContext(ctx, script)
		return err
	}
	for _, block := range strings.Split(body, "\n"+marker) {
		check, statements, ok := strings.Cut(block, "\n")
		if !ok || strings.TrimSpace(statements) == "" {
			return fmt.Errorf("条件迁移缺少 SQL 语句")
		}
		var run bool
		if err := tx.QueryRowContext(ctx, check).Scan(&run); err != nil {
			return fmt.Errorf("检查迁移条件：%w", err)
		}
		if run {
			if _, err := tx.ExecContext(ctx, statements); err != nil {
				return err
			}
		}
	}
	return nil
}

const createSchemaMigrationsSQL = `CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`

const portableSchemaMigrationsSQL = `CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT NOT NULL PRIMARY KEY,
    applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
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
