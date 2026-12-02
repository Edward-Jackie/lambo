package database

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"github.com/glebarez/sqlite"
	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	ormlog "gorm.io/gorm/logger"
)

// NewDb 只负责连接、连接池与就绪检查；迁移表清单由装配层传入，底座不依赖 system 与 business。
func NewDb(conf *viper.Viper, logger *log.Logger) (*gorm.DB, func(), error) {
	return openDatabase(conf, logger, false)
}

// NewScriptDb 仅在处理运维脚本的短命令中允许 MySQL 执行多语句。
func NewScriptDb(conf *viper.Viper, logger *log.Logger) (*gorm.DB, func(), error) {
	return openDatabase(conf, logger, true)
}

func openDatabase(conf *viper.Viper, logger *log.Logger, scripts bool) (*gorm.DB, func(), error) {
	source, err := config.ReadDataSource(conf)
	if err != nil {
		return nil, nil, err
	}
	dialector, err := driverFor(source, conf.ConfigFileUsed(), scripts)
	if err != nil {
		return nil, nil, err
	}
	dbLogger := ormlog.New(zap.NewStdLog(logger.Logger), ormlog.Config{
		LogLevel: ormlog.Warn, SlowThreshold: 200 * time.Millisecond,
		IgnoreRecordNotFoundError: true, ParameterizedQueries: true,
	})
	db, err := gorm.Open(dialector, &gorm.Config{Logger: dbLogger})
	if err != nil {
		return nil, nil, fmt.Errorf("连接 %s 失败：%w", source.Driver, err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { _ = pool.Close() }
	if source.Driver == config.SQLite {
		// 进程内串行复用同一连接，也保住内存库的整个生命周期。
		pool.SetMaxOpenConns(1)
		pool.SetMaxIdleConns(1)
	} else {
		pool.SetMaxOpenConns(10)
		pool.SetMaxIdleConns(5)
		pool.SetConnMaxLifetime(30 * time.Minute)
		if source.Driver == config.Postgres && conf.GetBool("data.postgres.disable_idle_reuse") {
			pool.SetMaxIdleConns(0)
			logger.Info("已禁用 PostgreSQL 空闲连接复用")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := pool.PingContext(ctx); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("%s 就绪检查失败：%w", source.Driver, err)
	}
	logger.Info("数据库已连接", zap.String("driver", source.Driver), zap.Bool("autoMigrate", conf.GetBool("data.auto_migrate")))
	return db, cleanup, nil
}

func driverFor(source config.DataSource, configFile string, scripts bool) (gorm.Dialector, error) {
	switch source.Driver {
	case config.Postgres:
		return postgres.Open(source.DSN), nil
	case config.MySQL:
		settings, err := mysqldriver.ParseDSN(source.DSN)
		if err != nil || settings.DBName == "" {
			return nil, fmt.Errorf("data.mysql.dsn 无效，请填写包含数据库名的 MySQL DSN")
		}
		settings.ParseTime = true
		settings.ClientFoundRows = true
		settings.MultiStatements = scripts
		if settings.Timeout == 0 {
			settings.Timeout = 10 * time.Second
		}
		return mysql.New(mysql.Config{DSNConfig: settings}), nil
	case config.SQLite:
		dsn, err := sqliteDSN(source.DSN, configFile)
		if err != nil {
			return nil, err
		}
		return sqlite.Open(dsn), nil
	default:
		return nil, fmt.Errorf("未知数据源 %q", source.Driver)
	}
}

// 相对文件路径以配置文件为基准，CLI 和 HTTP 从不同工作目录启动也使用同一份数据。
func sqliteDSN(dsn, configFile string) (string, error) {
	name, rawQuery, _ := strings.Cut(dsn, "?")
	options, err := url.ParseQuery(rawQuery)
	if err != nil || name == "" {
		return "", fmt.Errorf("data.sqlite.dsn 中的路径或查询参数无效")
	}
	if options.Get("mode") != "memory" && name != ":memory:" && name != "file::memory:" && configFile != "" {
		path, uri := strings.CutPrefix(name, "file:")
		if uri {
			path, err = url.PathUnescape(path)
			if err != nil {
				return "", fmt.Errorf("data.sqlite.dsn 中的文件路径无效")
			}
		}
		if !filepath.IsAbs(path) {
			path, err = filepath.Abs(filepath.Join(filepath.Dir(configFile), path))
			if err != nil {
				return "", err
			}
			name = (&url.URL{Scheme: "file", Path: path}).String()
		}
	}
	options.Set("_txlock", "immediate")
	options.Add("_pragma", "foreign_keys(1)")
	// 列表搜索与 PostgreSQL LIKE 和 MySQL 二进制排序规则的大小写行为一致。
	options.Add("_pragma", "case_sensitive_like(1)")
	return name + "?" + options.Encode(), nil
}

// Migrate 由装配层给出表清单，按传入顺序初始化表结构。
func Migrate(ctx context.Context, db *gorm.DB, models ...interface{}) error {
	if db.Dialector.Name() == config.MySQL {
		// 新表采用同版本迁移一致的大小写比较和事务语义。
		db = db.Set("gorm:table_options", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin")
	}
	return db.WithContext(ctx).AutoMigrate(models...)
}
