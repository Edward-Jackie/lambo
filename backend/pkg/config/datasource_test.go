package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDataSourceSelection(t *testing.T) {
	for _, key := range []string{"APP_CONF", "LAMBO_DB_DRIVER", "LAMBO_DB_DSN", "LAMBO_MYSQL_DSN", "LAMBO_SQLITE_DSN", "LAMBO_POSTGRES_DSN"} {
		t.Setenv(key, "")
	}
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte("data:\n  driver: sqlite\n  sqlite:\n    dsn: file.db\n  postgres:\n    dsn: pg\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check := func(driver, dsn, wantError string) {
		t.Helper()
		conf, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ReadDataSource(conf)
		if wantError != "" {
			if err == nil || !strings.Contains(err.Error(), wantError) {
				t.Fatalf("预期错误包含 %s，得到 %v", wantError, err)
			}
			return
		}
		if err != nil || got != (DataSource{Driver: driver, DSN: dsn}) {
			t.Fatalf("数据源选择错误：%v %v", got, err)
		}
	}
	check(SQLite, "file.db", "")
	t.Setenv("LAMBO_DB_DRIVER", "mysql")
	check("", "", "data.mysql.dsn")
	t.Setenv("LAMBO_MYSQL_DSN", "driver")
	check(MySQL, "driver", "")
	t.Setenv("LAMBO_DB_DSN", "override")
	check(MySQL, "override", "")
	t.Setenv("LAMBO_DB_DRIVER", "bogus")
	check("", "", "data.driver")
}
