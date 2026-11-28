package model

import (
	"errors"
	"testing"
)

func TestIsSecretConfigKey(t *testing.T) {
	secrets := []string{
		"data.postgres.dsn", "jwt.secret", "app.password", "redis.passwd",
		"oauth.access_key", "sms.api_key", "auth.privateKey", "db_password",
		"service.token", "密钥", "登录密码",
	}
	for _, key := range secrets {
		if !IsSecretConfigKey(key) {
			t.Fatalf("运行密钥 %q 应被识别", key)
		}
	}
	safe := []string{"app.title", "page.size", "feature.enabled", "site.theme"}
	for _, key := range safe {
		if IsSecretConfigKey(key) {
			t.Fatalf("普通参数 %q 不应被误判为密钥", key)
		}
	}
}

func TestFilterPublicConfigsDropsSecretsAndSystem(t *testing.T) {
	configs := []SystemConfig{
		{Key: "app.title", Value: "管理后台", Kind: ConfigKindPublic, ValueType: ConfigValueTypeString},
		// 误标为 public 的运行密钥，必须被强制剔除
		{Key: "jwt.secret", Value: "supersecret", Kind: ConfigKindPublic, ValueType: ConfigValueTypeString},
		{Key: "data.postgres.dsn", Value: "postgres://u:p@h/db", Kind: ConfigKindPublic, ValueType: ConfigValueTypeString},
		// 系统参数不应下发
		{Key: "internal.worker", Value: "4", Kind: ConfigKindSystem, ValueType: ConfigValueTypeNumber},
		// 当前值为空时用默认值回退
		{Key: "page.size", Value: "", DefaultValue: "20", Kind: ConfigKindPublic, ValueType: ConfigValueTypeNumber},
	}
	got := FilterPublicConfigs(configs, "")
	if len(got) != 2 {
		t.Fatalf("只应下发 2 个非密钥 public 参数，实际 %d：%+v", len(got), got)
	}
	for _, item := range got {
		if IsSecretConfigKey(item.Key) {
			t.Fatalf("运行密钥 %q 泄漏到可下发接口", item.Key)
		}
	}
	if got[0].Key != "app.title" || got[1].Key != "page.size" {
		t.Fatalf("结果应按 key 稳定排序，实际 %+v", got)
	}
	if got[1].Value != "20" {
		t.Fatalf("空当前值应回退默认值，实际 %+v", got[1])
	}
	// 前缀过滤
	prefixed := FilterPublicConfigs(configs, "app.")
	if len(prefixed) != 1 || prefixed[0].Key != "app.title" {
		t.Fatalf("前缀过滤应只保留 app.title，实际 %+v", prefixed)
	}
}

func TestConfigPayloadRejectsPublicSecret(t *testing.T) {
	key, value, defaultValue := "jwt.secret", "abc", "abc"
	valueType, kind := ConfigValueTypeString, ConfigKindPublic
	payload := ConfigPayload{Key: &key, Value: &value, DefaultValue: &defaultValue, ValueType: &valueType, Kind: &kind}
	if err := payload.Validate(); !errors.Is(err, ErrConfigInvalid) {
		t.Fatal("运行密钥不允许标记为可下发前端参数")
	}
	// 系统参数允许密钥类命名
	systemKind := ConfigKindSystem
	payload.Kind = &systemKind
	if err := payload.Validate(); err != nil {
		t.Fatalf("系统参数允许保存密钥：%v", err)
	}
}

func TestValidateConfigValue(t *testing.T) {
	for _, tc := range []struct {
		valueType string
		value     string
		valid     bool
	}{
		{ConfigValueTypeString, "任意", true},
		{ConfigValueTypeNumber, "42", true},
		{ConfigValueTypeNumber, "x", false},
		{ConfigValueTypeBoolean, "false", true},
		{ConfigValueTypeBoolean, "0", false},
		{ConfigValueTypeJSON, `{"a":1}`, true},
		{ConfigValueTypeJSON, `{bad`, false},
	} {
		err := ValidateConfigValue(tc.valueType, tc.value)
		if tc.valid && err != nil {
			t.Fatalf("%s/%s 应合法：%v", tc.valueType, tc.value, err)
		}
		if !tc.valid && err == nil {
			t.Fatalf("%s/%s 应非法", tc.valueType, tc.value)
		}
	}
}

func TestExtraCatalogAndPagesAreComplete(t *testing.T) {
	catalog := ExtraPermissionCatalog()
	for _, code := range []string{
		PermissionDictQuery, PermissionDictCreate, PermissionDictUpdate, PermissionDictDelete,
		PermissionConfigQuery, PermissionConfigCreate, PermissionConfigUpdate, PermissionConfigDelete,
		PermissionAuditQuery, PermissionAuditCreate, PermissionAuditDelete,
		PermissionFileQuery, PermissionFileUpload, PermissionFileDownload, PermissionFileDelete,
	} {
		if _, ok := catalog[code]; !ok {
			t.Fatalf("ExtraPermissionCatalog 缺少权限码 %s", code)
		}
	}
	pages := ExtraPageComponents()
	for _, component := range []string{"/business/dict/index", "/business/config/index", "/business/audit/index", "/business/file/index"} {
		if _, ok := pages[component]; !ok {
			t.Fatalf("ExtraPageComponents 缺少页面 %s", component)
		}
	}
	if len(ExtraMenuRegistrations()) != 4 {
		t.Fatal("ExtraMenuRegistrations 应包含 4 个模块")
	}
}
