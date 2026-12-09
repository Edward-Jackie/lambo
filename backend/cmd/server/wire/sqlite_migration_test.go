package wire

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"maps"
	"path/filepath"
	"testing"

	"github.com/Edward-Jackie/lambo/backend/internal/platform/database"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// 每张内置表添加独立索引，覆盖从版本迁移切换到 HTTP 自动迁移的真实装配入口。
func TestSQLiteAutoMigratePreservesCustomIndexes(t *testing.T) {
	conf := viper.New()
	conf.Set("data.driver", "sqlite")
	conf.Set("data.sqlite.dsn", filepath.Join(t.TempDir(), "versioned.sqlite"))
	logger := &log.Logger{Logger: zap.NewNop()}
	db, closeDB, err := database.NewScriptDb(conf, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	if err := database.RunMigrations(context.Background(), db, filepath.Join("..", "..", "..", "migrations")); err != nil {
		t.Fatal(err)
	}
	var indexes []struct{ TableName, FirstColumn string }
	if err := db.Raw("SELECT m.name AS table_name,(SELECT p.name FROM pragma_table_info(m.name) p ORDER BY p.cid LIMIT 1) AS first_column FROM sqlite_master m WHERE type='table' AND name NOT IN ('sqlite_sequence','schema_migrations') ORDER BY m.name").Scan(&indexes).Error; err != nil {
		t.Fatal(err)
	}
	for _, i := range indexes {
		columns := i.FirstColumn
		if i.TableName == "category" {
			columns = "status,id"
		}
		sql := fmt.Sprintf("CREATE INDEX custom_%s ON %s(%s)", i.TableName, i.TableName, columns)
		if err := db.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Exec("INSERT INTO category(name,status,sort) VALUES ('迁移前的数据',1,0)").Error; err != nil {
		t.Fatal(err)
	}
	for pass := 0; pass < 2; pass++ {
		conf.Set("data.auto_migrate", true)
		_, cleanup, err := provideDb(conf, logger)
		if err != nil {
			t.Fatal(err)
		}
		cleanup()
		for _, i := range indexes {
			var count int
			if err := db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?", "custom_"+i.TableName).Scan(&count).Error; err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Errorf("第 %d 次自动迁移覆盖了 %s 的自定义索引", pass+1, i.TableName)
			}
		}
		var records int
		if err := db.Raw("SELECT COUNT(*) FROM category WHERE name='迁移前的数据'").Scan(&records).Error; err != nil || records != 1 {
			t.Fatalf("第 %d 次自动迁移后原有分类数 = %d，错误 = %v", pass+1, records, err)
		}
		if t.Failed() {
			break
		}
	}
}

// 对照两种建表入口的每一列，并实际校验关联表和文本主键的非空约束。
func TestSQLiteVersionedAndAutomaticSchemasMatch(t *testing.T) {
	conf := viper.New()
	conf.Set("data.driver", "sqlite")
	conf.Set("data.sqlite.dsn", filepath.Join(t.TempDir(), "automatic.sqlite"))
	conf.Set("data.auto_migrate", true)
	logger := &log.Logger{Logger: zap.NewNop()}
	auto, closeAuto, err := provideDb(conf, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAuto()
	conf.Set("data.sqlite.dsn", filepath.Join(t.TempDir(), "versioned.sqlite"))
	versioned, closeVersioned, err := database.NewScriptDb(conf, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer closeVersioned()
	if err := database.RunMigrations(context.Background(), versioned, filepath.Join("..", "..", "..", "migrations")); err != nil {
		t.Fatal(err)
	}
	type column struct {
		FullName, Type, DefaultValue string
		PK, NotNull                  int
	}
	schema := func(db *gorm.DB) map[string]column {
		var cols []column
		query := `SELECT m.name||'.'||p.name AS full_name,lower(p.type) AS type,coalesce(p.dflt_value,'') AS default_value,p.pk AS pk, p."notnull" AS not_null
			FROM sqlite_master m JOIN pragma_table_info(m.name) p WHERE m.type='table' AND m.name NOT IN ('schema_migrations','sqlite_sequence')`
		if err := db.Raw(query).Scan(&cols).Error; err != nil {
			t.Fatal(err)
		}
		result := make(map[string]column)
		for _, col := range cols {
			result[col.FullName] = col
		}
		return result
	}
	got, want := schema(versioned), schema(auto)
	if !maps.Equal(got, want) {
		for name, col := range want {
			if got[name] != col {
				t.Errorf("列 %s 两条入口不一致：版本迁移 %+v，自动迁移 %+v", name, got[name], col)
			}
		}
		if len(got) != len(want) {
			t.Errorf("版本迁移 %d 列，自动迁移 %d 列", len(got), len(want))
		}
	}
	keys := map[string][]string{
		"lambo_account_roles": {"account_id", "role_id"}, "lambo_role_menus": {"role_id", "menu_id"},
		"lambo_role_delegable_menus": {"role_id", "menu_id"}, "lambo_account_credential_holders": {"account_id", "holder_id"},
		"system_role_depts": {"role_id", "dept_id"}, "system_account_posts": {"account_id", "post_id"},
		"lambo_iam_migrations": {"key"}, "lambo_sessions": {"token_hash"},
	}
	for _, db := range []*gorm.DB{versioned, auto} {
		for table, columns := range keys {
			for _, name := range columns {
				if got[table+"."+name].NotNull != 1 {
					t.Errorf("%s.%s 缺少非空约束", table, name)
				}
				var err error
				switch table {
				case "lambo_sessions":
					err = db.Exec("INSERT INTO lambo_sessions(token_hash,account_id,expires_at) VALUES (NULL,1,CURRENT_TIMESTAMP)").Error
				case "lambo_iam_migrations":
					err = db.Exec("INSERT INTO lambo_iam_migrations(key) VALUES(NULL)").Error
				default:
					sql := fmt.Sprintf("INSERT INTO %s(%s,%s) VALUES(?,?)", table, columns[0], columns[1])
					if name == columns[0] {
						err = db.Exec(sql, nil, 1).Error
					} else {
						err = db.Exec(sql, 1, nil).Error
					}
				}
				if err == nil {
					t.Errorf("%s.%s 错误接受了 NULL", table, name)
				}
			}
		}
	}
}
