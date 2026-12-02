package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

const (
	Postgres = "postgres"
	MySQL    = "mysql"
	SQLite   = "sqlite"
)

type DataSource struct {
	Driver string
	DSN    string
}

// ReadDataSource 只校验选中的数据源。旧配置省略 driver 时沿用 PostgreSQL。
func ReadDataSource(conf *viper.Viper) (DataSource, error) {
	driver := Postgres
	if conf.IsSet("data.driver") {
		driver = strings.ToLower(strings.TrimSpace(conf.GetString("data.driver")))
	}
	switch driver {
	case Postgres, MySQL, SQLite:
	default:
		return DataSource{}, fmt.Errorf("配置项 data.driver 非法：%q，可选 sqlite、mysql、postgres", driver)
	}
	key := "data." + driver + ".dsn"
	dsn := strings.TrimSpace(conf.GetString(key))
	if dsn == "" {
		return DataSource{}, fmt.Errorf("缺少必要配置项 %s（可设置 LAMBO_%s_DSN）", key, strings.ToUpper(driver))
	}
	return DataSource{Driver: driver, DSN: dsn}, nil
}
