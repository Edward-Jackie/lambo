package blueprint

import (
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
)

// TestDictSeedColumnAlignment 锁住生成 SQL 与 system_dict_item 真实列名的一致性。
// 契约里的成员是 Disabled，字典表存的是 Enabled；列名曾误写为 member_key/item_value，
// 在真实 PostgreSQL 执行会直接报错，因此用单测固定住这套映射。
func TestDictSeedColumnAlignment(t *testing.T) {
	c := &contract.Contract{
		Name:    "category",
		Version: "1.0.0",
		Enums: []contract.EnumDef{
			{
				Name:        "CategoryStatus",
				StorageType: "number",
				Description: "分类启停状态",
				Members: []contract.EnumMember{
					{Key: "Enabled", Value: float64(1), Label: "启用", Description: "正常展示", Tone: "success", Sort: 1},
					{Key: "Disabled", Value: float64(0), Label: "停用", Description: "不再可选", Tone: "info", Sort: 2, Disabled: true},
				},
			},
		},
	}
	out, err := renderDictSeed(c)
	if err != nil {
		t.Fatalf("生成字典种子失败：%v", err)
	}
	sql := string(out)
	for _, want := range []string{
		"INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)",
		"existing.type_code = 'category_categorystatus' AND existing.item_key = 'Enabled'",
		"UPDATE system_dict_item SET label = '停用', tone = 'info', sort = 2, enabled = false",
		"'Enabled', '1', '启用'",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("字典种子缺少 %q\n%s", want, sql)
		}
	}
	for _, unwanted := range []string{"member_key", "item_value", ", disabled", "ON CONFLICT", "SET value ="} {
		if strings.Contains(sql, unwanted) {
			t.Errorf("字典种子仍包含与真实表不符的列 %q\n%s", unwanted, sql)
		}
	}
	// 停用成员应写成 enabled=false，而不是把契约的 Disabled 原样落库。
	if !strings.Contains(sql, "'Disabled', '0', '停用', 'number', 'info', 2, false") {
		t.Errorf("停用成员未正确映射为 enabled=false\n%s", sql)
	}
}
