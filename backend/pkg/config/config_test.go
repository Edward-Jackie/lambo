package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

// confWithout 构造一份合法配置，按需省略某个键以模拟缺项。
func confWithout(omit string) *viper.Viper {
	values := map[string]interface{}{
		"http.port":         8000,
		"data.postgres.dsn": "postgres://user:pass@127.0.0.1:5432/lambo?sslmode=disable",
		"log.log_level":     "info",
		"log.encoding":      "json",
		"bootstrap.enabled": false,
	}
	conf := viper.New()
	for key, value := range values {
		if key != omit {
			conf.Set(key, value)
		}
	}
	return conf
}

func TestValidateOK(t *testing.T) {
	if err := Validate(confWithout("")); err != nil {
		t.Fatalf("合法配置应通过校验，实际：%v", err)
	}
}

func TestValidateMissingKeys(t *testing.T) {
	cases := []string{
		"http.port",
		"data.postgres.dsn",
		"log.log_level",
		"log.encoding",
	}
	for _, key := range cases {
		t.Run(key, func(t *testing.T) {
			err := Validate(confWithout(key))
			if err == nil {
				t.Fatalf("缺少 %s 时应返回错误", key)
			}
			if !strings.Contains(err.Error(), key) {
				t.Errorf("错误信息应包含具体键名 %s，实际：%v", key, err)
			}
		})
	}
}

func TestValidateInvalidPort(t *testing.T) {
	for _, port := range []int{0, -1, 65536, 70000} {
		conf := confWithout("")
		conf.Set("http.port", port)
		err := Validate(conf)
		if err == nil {
			t.Fatalf("端口 %d 应被拒绝", port)
		}
		if !strings.Contains(err.Error(), "http.port") {
			t.Errorf("端口 %d 的错误信息应包含键名 http.port，实际：%v", port, err)
		}
	}
}

func TestValidateInvalidLogLevelAndEncoding(t *testing.T) {
	conf := confWithout("")
	conf.Set("log.log_level", "trace")
	if err := Validate(conf); err == nil || !strings.Contains(err.Error(), "log.log_level") {
		t.Fatalf("非法日志级别应报出 log.log_level，实际：%v", err)
	}
	conf = confWithout("")
	conf.Set("log.encoding", "xml")
	if err := Validate(conf); err == nil || !strings.Contains(err.Error(), "log.encoding") {
		t.Fatalf("非法日志编码应报出 log.encoding，实际：%v", err)
	}
}

func TestValidateBlankDSN(t *testing.T) {
	conf := confWithout("")
	conf.Set("data.postgres.dsn", "   ")
	if err := Validate(conf); err == nil || !strings.Contains(err.Error(), "data.postgres.dsn") {
		t.Fatalf("空白 DSN 应报出 data.postgres.dsn，实际：%v", err)
	}
}

func TestValidateBootstrapNeedsPasswords(t *testing.T) {
	conf := confWithout("")
	conf.Set("bootstrap.enabled", true)
	conf.Set("bootstrap.admin_username", "admin")
	conf.Set("bootstrap.reader_username", "reader")
	if err := Validate(conf); err == nil || !strings.Contains(err.Error(), "bootstrap.admin_password") {
		t.Fatalf("启用初始化且缺少密码时应报出具体键名，实际：%v", err)
	}
	conf.Set("bootstrap.admin_password", "placeholder")
	conf.Set("bootstrap.reader_password", "placeholder")
	if err := Validate(conf); err != nil {
		t.Fatalf("补齐四项后应通过校验，实际：%v", err)
	}
}

func TestValidateNil(t *testing.T) {
	if err := Validate(nil); err == nil {
		t.Fatal("nil 配置应返回错误")
	}
}
