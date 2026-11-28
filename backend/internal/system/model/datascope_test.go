package model

import (
	"errors"
	"testing"
)

func TestMergeDataScopesPrefersBroadest(t *testing.T) {
	cases := []struct {
		name  string
		input []DataScope
		want  DataScope
	}{
		{"单档", []DataScope{DataScopeDept}, DataScopeDept},
		{"Self 与 Dept", []DataScope{DataScopeSelf, DataScopeDept}, DataScopeDept},
		{"顺序无关", []DataScope{DataScopeDeptAndChild, DataScopeDept}, DataScopeDeptAndChild},
		{"本部门及以下比本部门宽", []DataScope{DataScopeDept, DataScopeDeptAndChild}, DataScopeDeptAndChild},
		{"自定义覆盖子树", []DataScope{DataScopeDeptAndChild, DataScopeCustom, DataScopeDept}, DataScopeCustom},
		{"全部最宽", []DataScope{DataScopeCustom, DataScopeAll, DataScopeSelf}, DataScopeAll},
		{"重复档位", []DataScope{DataScopeDept, DataScopeDept}, DataScopeDept},
	}
	for _, c := range cases {
		got, err := MergeDataScopes(c.input)
		if err != nil {
			t.Fatalf("%s: 意外错误 %v", c.name, err)
		}
		if got != c.want {
			t.Fatalf("%s: 得到 %s，期望 %s", c.name, got, c.want)
		}
	}
}

func TestMergeDataScopesEmptyDefaultsToSelf(t *testing.T) {
	got, err := MergeDataScopes(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != DataScopeSelf {
		t.Fatalf("空集合应默认拒绝，得到 %s", got)
	}
}

func TestMergeDataScopesRejectsUnknown(t *testing.T) {
	for _, input := range [][]DataScope{
		{DataScope("bogus")},
		{DataScopeAll, DataScope("SUPER")},
		{DataScope("")},
		{DataScopeDept, DataScope("dept_and_child_typo")},
	} {
		if _, err := MergeDataScopes(input); !errors.Is(err, ErrDataScopeUnknown) {
			t.Fatalf("未知值 %v 应返回 ErrDataScopeUnknown，实际 %v", input, err)
		}
	}
}

func TestParseDataScopeEmptyAndUnknown(t *testing.T) {
	if got, err := ParseDataScope(""); err != nil || got != DataScopeSelf {
		t.Fatalf("空值应按默认拒绝解析为 self，得到 %s, %v", got, err)
	}
	for _, value := range []string{"all", "custom", "dept_and_child", "dept", "self"} {
		got, err := ParseDataScope(value)
		if err != nil || string(got) != value {
			t.Fatalf("%s 解析失败：%s, %v", value, got, err)
		}
	}
	if _, err := ParseDataScope("wildcard"); !errors.Is(err, ErrDataScopeUnknown) {
		t.Fatal("未登记值应返回 ErrDataScopeUnknown 而不是静默降级")
	}
}

func TestDataScopeMetaAndOptions(t *testing.T) {
	if DataScopeAll.Label() != "全部数据" || DataScopeSelf.Description() == "" {
		t.Fatal("枚举应提供中文名称与业务说明")
	}
	if rank, err := DataScopeAll.Rank(); err != nil || rank != 5 {
		t.Fatalf("All 宽松度应为 5，得到 %d, %v", rank, err)
	}
	if rank, err := DataScopeDeptAndChild.Rank(); err != nil || rank <= 2 {
		t.Fatal("本部门及以下必须比本部门更宽松")
	}
	if _, err := DataScope("x").Rank(); !errors.Is(err, ErrDataScopeUnknown) {
		t.Fatal("未知值的 Rank 应返回错误")
	}
	all := AllDataScopes()
	if len(all) != 5 {
		t.Fatalf("枚举应恰好 5 档，得到 %d", len(all))
	}
	for i := 1; i < len(all); i++ {
		prev, _ := all[i-1].Rank()
		cur, _ := all[i].Rank()
		if prev >= cur {
			t.Fatalf("AllDataScopes 应按宽松度升序，%s 不该排在 %s 前", all[i-1], all[i])
		}
	}
	options := DataScopeOptions()
	if len(options) != 5 || options[0].Value != DataScopeSelf || options[4].Value != DataScopeAll {
		t.Fatal("选项应复用同一真源并保持宽松度顺序")
	}
}

func TestDataScopeConfigPayloadValidate(t *testing.T) {
	value := DataScopeCustom
	if err := (&DataScopeConfigPayload{DataScope: &value, DeptIDs: []uint64{1, 2}}).Validate(); err != nil {
		t.Fatalf("合法自定义配置应通过：%v", err)
	}
	bad := DataScope("nope")
	if err := (&DataScopeConfigPayload{DataScope: &bad}).Validate(); !errors.Is(err, ErrDataScopeInvalid) {
		t.Fatal("未知档位应返回参数无效")
	}
	only := DataScopeDept
	if err := (&DataScopeConfigPayload{DataScope: &only, DeptIDs: []uint64{1}}).Validate(); err == nil {
		t.Fatal("非自定义档位不得配置部门")
	}
	if err := (&DataScopeConfigPayload{DataScope: &value, DeptIDs: []uint64{1, 1}}).Validate(); err == nil {
		t.Fatal("重复部门 ID 应被拒绝")
	}
}
