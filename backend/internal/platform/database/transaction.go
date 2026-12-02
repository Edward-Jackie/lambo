package database

import (
	"context"
	"fmt"

	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"gorm.io/gorm"
)

// LockIAM 在调用方事务内串行化 IAM 修改，锁一直持有到最外层提交或回滚。
func LockIAM(ctx context.Context, tx *gorm.DB) error {
	switch tx.Dialector.Name() {
	case config.Postgres:
		// 沿用既有锁键，兼容滚动升级期间的旧进程。
		return tx.WithContext(ctx).Exec("SELECT pg_advisory_xact_lock(?)", int64(1279345218)).Error
	case config.MySQL:
		// InnoDB 对同一主键的插入或更新持排他锁，首次初始化也能串行执行。
		return tx.WithContext(ctx).Exec("INSERT INTO lambo_iam_migrations (`key`) VALUES ('iam-write-lock') ON DUPLICATE KEY UPDATE `key`='iam-write-lock'").Error
	case config.SQLite:
		// 连接以 BEGIN IMMEDIATE 开启事务，跨进程写锁已在此之前取得。
		return nil
	default:
		return fmt.Errorf("当前数据源不支持 IAM 事务锁")
	}
}

// ExecScript 将受信的完整 SQL 交给驱动，保留字符串、注释和过程块里的分号。
func ExecScript(ctx context.Context, db *gorm.DB, script string) error {
	_, err := db.Statement.ConnPool.ExecContext(ctx, script)
	return err
}
