package config

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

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
		// 原有运维命令允许只注入 DSN；显式指定的配置有误必须立刻报告。
		if explicit || !os.IsNotExist(err) || os.Getenv("LAMBO_POSTGRES_DSN") == "" {
			return nil, fmt.Errorf("读取配置 %s 失败：%w", path, err)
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
		for _, key := range []string{"bootstrap.admin_username", "bootstrap.admin_password", "bootstrap.reader_username", "bootstrap.reader_password"} {
			if strings.TrimSpace(conf.GetString(key)) == "" {
				return fmt.Errorf("bootstrap.enabled 为 true 时，配置项 %s 必填", key)
			}
		}
	}
	return nil
}

// ValidateBootstrap 同步检查两种角色的初始凭据，拒绝重名和无效密码后再建账号。
func ValidateBootstrap(conf *viper.Viper) error {
	for _, role := range []string{"admin", "reader"} {
		u, p := "bootstrap."+role+"_username", "bootstrap."+role+"_password"
		name, secret := strings.TrimSpace(conf.GetString(u)), conf.GetString(p)
		if name == "" || len(name) > 64 {
			return fmt.Errorf("配置项 %s 需为 1 至 64 字节", u)
		}
		if strings.TrimSpace(secret) == "" || len(secret) < 12 || len(secret) > 72 {
			return fmt.Errorf("配置项 %s 需为 12 至 72 字节", p)
		}
	}
	if strings.TrimSpace(conf.GetString("bootstrap.admin_username")) == strings.TrimSpace(conf.GetString("bootstrap.reader_username")) {
		return fmt.Errorf("bootstrap.admin_username 和 bootstrap.reader_username 必须不同")
	}
	return nil
}
