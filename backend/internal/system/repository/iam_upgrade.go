package repository

import (
	"context"
	"fmt"
	"math"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"gorm.io/gorm"
)

const iamSequenceUpgradeKey = "rbac-sequences-v2"

// UpgradeIAM 在同一 IAM 锁内升级序列与内置侧栏结构。
func (r *AuthRepository) UpgradeIAM(ctx context.Context) error {
	hasMarkers, err := iamSchemaExists(r.db.WithContext(ctx), (model.IAMMigration{}).TableName(), "")
	if err != nil || !hasMarkers {
		return err
	}
	return r.withIAMLock(ctx, func(tx *gorm.DB) error {
		initialized, err := iamMarked(tx, iamBootstrapKey)
		if err != nil || !initialized {
			return err
		}
		if err := upgradeIAMSequences(tx); err != nil {
			return err
		}
		return r.upgradeSidebar(tx)
	})
}

func upgradeIAMSequences(tx *gorm.DB) error {
	// SQLite 和 MySQL 在插入显式主键时由数据库同步提高自增值。
	if tx.Dialector.Name() != config.Postgres {
		return nil
	}
	upgraded, err := iamMarked(tx, iamSequenceUpgradeKey)
	if err != nil || upgraded {
		return err
	}
	for _, table := range []interface{ TableName() string }{&model.SystemRole{}, &model.SystemMenu{}} {
		if err := advanceIAMSequence(tx, table); err != nil {
			return fmt.Errorf("升级 %s 的自增序列：%w", table.TableName(), err)
		}
	}
	return tx.Create(&model.IAMMigration{Key: iamSequenceUpgradeKey}).Error
}

func advanceIAMSequence(tx *gorm.DB, table interface{ TableName() string }) error {
	var sequence *string
	if err := tx.Raw("SELECT pg_get_serial_sequence(?, 'id')", table.TableName()).Scan(&sequence).Error; err != nil {
		return err
	}
	if sequence == nil {
		return fmt.Errorf("缺少与主键关联的 PostgreSQL 序列")
	}
	var largestID int64
	if err := tx.Model(table).Select("COALESCE(MAX(id), 0)").Scan(&largestID).Error; err != nil {
		return err
	}
	var state struct {
		LastValue int64
		IsCalled  bool
	}
	// pg_get_serial_sequence 返回按 PostgreSQL 规则引用的限定名称。
	if err := tx.Raw("SELECT last_value, is_called FROM " + *sequence).Scan(&state).Error; err != nil {
		return err
	}
	if state.LastValue > largestID || (state.IsCalled && state.LastValue == largestID) {
		return nil
	}
	if largestID == math.MaxInt64 {
		return fmt.Errorf("已用尽 PostgreSQL 主键序列")
	}
	return tx.Exec(fmt.Sprintf("ALTER SEQUENCE %s RESTART WITH %d", *sequence, largestID+1)).Error
}

// CheckAccountUpgrade 分别检查两个唯一索引，旧库遇到重复数据时保留原记录并停止升级。
func CheckAccountUpgrade(ctx context.Context, db *gorm.DB) error {
	db = db.WithContext(ctx)
	table := (&model.SystemUser{}).TableName()
	hasTable, err := iamSchemaExists(db, table, "")
	if err != nil || !hasTable {
		return err
	}
	for _, field := range []struct{ index, column, label string }{
		{model.AccountUsernameIndex, "username", "登录账号"},
		{model.AccountRealNameIndex, "real_name", "姓名"},
	} {
		indexed, err := iamSchemaExists(db, table, field.index)
		if err != nil {
			return err
		}
		if indexed {
			continue
		}
		var duplicate bool
		groups := db.Model(&model.SystemUser{}).Select(field.column).Group(field.column).Having("count(*) > 1")
		if err := db.Raw("SELECT EXISTS (?)", groups).Scan(&duplicate).Error; err != nil {
			return err
		}
		if duplicate {
			return iamConflict("旧库存在重复的" + field.label + "，请核对账号归属并处理重名后重试迁移")
		}
	}
	return nil
}

// 空索引名检查表本身。目录查询失败必须中断升级，不能当作目标尚未创建。
func iamSchemaExists(db *gorm.DB, table, index string) (bool, error) {
	name := table
	if index != "" {
		name = index
	}
	var query *gorm.DB
	switch db.Dialector.Name() {
	case config.Postgres:
		query = db.Raw("SELECT to_regclass(?) IS NOT NULL", name)
	case config.SQLite:
		query = db.Raw("SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE tbl_name=? AND name=?)", table, name)
	case config.MySQL:
		if index == "" {
			query = db.Raw("SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?)", table)
		} else {
			query = db.Raw("SELECT EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_schema=DATABASE() AND table_name=? AND index_name=?)", table, index)
		}
	default:
		return false, fmt.Errorf("不支持的数据源 %q", db.Dialector.Name())
	}
	var exists bool
	err := query.Scan(&exists).Error
	return exists, err
}
