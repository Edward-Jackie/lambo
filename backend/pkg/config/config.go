package config

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/pkg/helper/loginname"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/password"
	"github.com/spf13/viper"
)

const defaultBootstrapPassword = "12345678"

// NewConfig 保留服务调用方原有入口，新命令用 Load 返回配置错误。
func NewConfig() *viper.Viper {
	var path string
	if os.Getenv("APP_CONF") == "" {
		if flag.Lookup("conf") == nil {
			flag.String("conf", "", "配置文件路径")
		}
		if !flag.Parsed() {
			flag.Parse()
		}
		path = flag.Lookup("conf").Value.String()
	}
	conf, err := Load(path)
	if err != nil {
		panic(err)
	}
	return conf
}

// Load 统一解析 HTTP 服务和数据库命令的配置。显式路径优先，其次 APP_CONF，最后是后端开发配置。
func Load(path string) (*viper.Viper, error) {
	if path == "" {
		path = os.Getenv("APP_CONF")
	}
	explicit := path != ""
	if !explicit {
		path = "config/local.yml"
	}
	conf := viper.New()
	conf.SetConfigFile(path)
	readErr := conf.ReadInConfig()
	if readErr != nil {
		if explicit || !os.IsNotExist(readErr) {
			return nil, fmt.Errorf("读取配置 %s 失败：%w", path, readErr)
		}
		// 仅依靠环境变量运行时没有配置文件，SQLite 相对路径从工作目录解析。
		conf = viper.New()
	}
	for key, env := range map[string]string{
		"data.driver":                      "LAMBO_DB_DRIVER",
		"data.postgres.disable_idle_reuse": "LAMBO_POSTGRES_DISABLE_IDLE_REUSE",
		"data.auto_migrate":                "LAMBO_AUTO_MIGRATE",
		"bootstrap.enabled":                "LAMBO_BOOTSTRAP_ENABLED",
		"bootstrap.admin_username":         "LAMBO_ADMIN_USERNAME",
		"bootstrap.admin_password":         "LAMBO_ADMIN_PASSWORD",
		"bootstrap.reader_username":        "LAMBO_READER_USERNAME",
		"bootstrap.reader_password":        "LAMBO_READER_PASSWORD",
	} {
		_ = conf.BindEnv(key, env)
	}
	for _, driver := range []string{Postgres, MySQL, SQLite} {
		_ = conf.BindEnv("data."+driver+".dsn", "LAMBO_DB_DSN", "LAMBO_"+strings.ToUpper(driver)+"_DSN")
	}
	// 兼容只提供数据源的配置和旧模板里的空密码，保留显式设置的私有凭据。
	for _, role := range []string{"admin", "reader"} {
		conf.SetDefault("bootstrap."+role+"_username", role)
		key := "bootstrap." + role + "_password"
		if conf.GetString(key) == "" {
			conf.Set(key, defaultBootstrapPassword)
		}
	}
	if readErr != nil {
		if _, err := ReadDataSource(conf); err != nil {
			return nil, err
		}
	}
	return conf, nil
}

// 合法日志级别与编码，取值与 pkg/log.initZap 的分支保持一致。
var (
	validLogLevels    = map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	validLogEncodings = map[string]bool{"console": true, "json": true}
)

// Validate 校验运行必需的配置项，错误一律包含具体键名，便于定位。
func Validate(conf *viper.Viper) error {
	if conf == nil {
		return fmt.Errorf("配置对象为空，无法校验")
	}
	if !conf.IsSet("http.port") {
		return fmt.Errorf("缺少必要配置项 http.port")
	}
	port := conf.GetInt("http.port")
	if port < 1 || port > 65535 {
		return fmt.Errorf("配置项 http.port 非法：%d，需在 1..65535", port)
	}
	if _, err := ReadDataSource(conf); err != nil {
		return err
	}
	if !conf.IsSet("log.log_level") {
		return fmt.Errorf("缺少必要配置项 log.log_level")
	}
	level := strings.TrimSpace(conf.GetString("log.log_level"))
	if !validLogLevels[level] {
		return fmt.Errorf("配置项 log.log_level 非法：%q，可选 debug/info/warn/error", level)
	}
	if !conf.IsSet("log.encoding") {
		return fmt.Errorf("缺少必要配置项 log.encoding")
	}
	encoding := strings.TrimSpace(conf.GetString("log.encoding"))
	if !validLogEncodings[encoding] {
		return fmt.Errorf("配置项 log.encoding 非法：%q，可选 console/json", encoding)
	}
	if conf.GetBool("bootstrap.enabled") {
		return ValidateBootstrap(conf)
	}
	return nil
}

// ValidateBootstrap 同步检查两种角色的初始凭据，拒绝重名和无效密码后再建账号。
func ValidateBootstrap(conf *viper.Viper) error {
	for _, role := range []string{"admin", "reader"} {
		u, p := "bootstrap."+role+"_username", "bootstrap."+role+"_password"
		name, secret := strings.TrimSpace(conf.GetString(u)), conf.GetString(p)
		if err := loginname.Validate(name); err != nil {
			return fmt.Errorf("配置项 %s 无效：%w", u, err)
		}
		if err := password.Validate(secret); err != nil {
			return fmt.Errorf("配置项 %s 无效：%w", p, err)
		}
	}
	if strings.TrimSpace(conf.GetString("bootstrap.admin_username")) == strings.TrimSpace(conf.GetString("bootstrap.reader_username")) {
		return fmt.Errorf("bootstrap.admin_username 和 bootstrap.reader_username 必须不同")
	}
	return nil
}
