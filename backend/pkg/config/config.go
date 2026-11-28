package config

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

func NewConfig() *viper.Viper {
	envConf := os.Getenv("APP_CONF")
	if envConf == "" {
		flag.StringVar(&envConf, "conf", "config/local.yml", "config path, eg: -conf config/local.yml")
		flag.Parse()
	}
	if envConf == "" {
		envConf = "config/local.yml"
	}
	fmt.Println("load conf file:", envConf)
	return getConfig(envConf)

}
func getConfig(path string) *viper.Viper {
	conf := viper.New()
	for key, env := range map[string]string{
		"data.postgres.dsn":                "LAMBO_POSTGRES_DSN",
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
	conf.SetConfigFile(path)
	err := conf.ReadInConfig()
	if err != nil {
		panic(err)
	}
	return conf
}

// 合法日志级别与编码，取值与 pkg/log.initZap 的分支保持一致。
var (
	validLogLevels    = map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	validLogEncodings = map[string]bool{"console": true, "json": true}
)

// Validate 校验运行必需的配置项，错误一律包含具体键名，便于定位。
// 校验依据 backend/config/*.yml 与 deploy/backend.yml 中的真实键：
// http.port、data.postgres.dsn、log.log_level、log.encoding、bootstrap.*。
// 本项目数据库连接以单个 DSN 提供（可由 LAMBO_POSTGRES_DSN 注入），
// 不存在 host/port/user/dbname 这类独立键。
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
	if strings.TrimSpace(conf.GetString("data.postgres.dsn")) == "" {
		return fmt.Errorf("缺少必要配置项 data.postgres.dsn（可设置环境变量 LAMBO_POSTGRES_DSN）")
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
	// 启用账号初始化时必须同时提供两个账号的用户名与密码。
	if conf.GetBool("bootstrap.enabled") {
		for _, key := range []string{
			"bootstrap.admin_username", "bootstrap.admin_password",
			"bootstrap.reader_username", "bootstrap.reader_password",
		} {
			if strings.TrimSpace(conf.GetString(key)) == "" {
				return fmt.Errorf("bootstrap.enabled 为 true 时，配置项 %s 必填", key)
			}
		}
	}
	return nil
}
