package model

import (
	"strings"
	"testing"
)

func TestSanitizeSummaryMasksSensitiveText(t *testing.T) {
	cases := []struct {
		input   string
		absent  []string // 脱敏后不应再出现的明文片段
		present []string // 脱敏后应保留的标注
	}{
		{"登录失败 手机 13812345678", []string{"13812345678"}, []string{"138****5678"}},
		{"Authorization Bearer abcdefghijklmnopqrstuvwxyz0123456789", []string{"abcdefghijklmnopqrstuvwxyz0123456789"}, []string{"[已隐藏]"}},
	}
	for _, tc := range cases {
		got := SanitizeSummary(tc.input)
		for _, plain := range tc.absent {
			if strings.Contains(got, plain) {
				t.Fatalf("敏感明文未脱敏：%q -> %q（仍含 %q）", tc.input, got, plain)
			}
		}
		for _, mark := range tc.present {
			if !strings.Contains(got, mark) {
				t.Fatalf("缺少脱敏标注：%q -> %q（应含 %q）", tc.input, got, mark)
			}
		}
	}
}

func TestRedactSensitiveMapMasksKeysAndValues(t *testing.T) {
	fields := map[string]interface{}{
		"password":    "p@ssw0rd",
		"accessToken": "abcdefghijklmnopqrstuvwxyz0123456789",
		"phone":       "13900001111",
		"username":    "zhangsan",
		"note":        "请联系 13712345678",
		"attempt":     3,
	}
	got := RedactSensitiveMap(fields)
	for _, plain := range []string{"p@ssw0rd", "abcdefghijklmnopqrstuvwxyz0123456789", "13900001111", "13712345678"} {
		if strings.Contains(got, plain) {
			t.Fatalf("敏感字段仍以明文写入摘要：%q（摘要 %q）", plain, got)
		}
	}
	for _, keep := range []string{"zhangsan", "***", "137****5678"} {
		// 非敏感用户名与脱敏标注应保留；手机号中间四位被打码。
		if !strings.Contains(got, keep) {
			t.Fatalf("摘要应保留 %q，实际 %q", keep, got)
		}
	}
	if !strings.Contains(got, `"attempt":3`) {
		t.Fatalf("非敏感数值字段不应被改写，实际 %q", got)
	}
}

func TestAuditLogQueryValidateTimeRange(t *testing.T) {
	valid := AuditLogQuery{Page: 1, PageSize: 20}
	start, end := "2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"
	valid.StartTime, valid.EndTime = &start, &end
	parsed, err := valid.Validate()
	if err != nil {
		t.Fatalf("合法时间范围应通过：%v", err)
	}
	if parsed.StartTime == nil || parsed.EndTime == nil {
		t.Fatal("应返回解析后的时间边界")
	}
	reversed := AuditLogQuery{Page: 1, PageSize: 20}
	reversed.StartTime, reversed.EndTime = &end, &start
	if _, err := reversed.Validate(); err == nil {
		t.Fatal("开始时间晚于结束时间应被拒绝")
	}
	bad := AuditLogQuery{Page: 1, PageSize: 20}
	badTime := "not-a-time"
	bad.StartTime = &badTime
	if _, err := bad.Validate(); err == nil {
		t.Fatal("非法时间格式应被拒绝")
	}
}
