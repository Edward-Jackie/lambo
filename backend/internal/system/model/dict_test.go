package model

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateDictItemUniqueness(t *testing.T) {
	existing := []DictItem{
		{ID: 1, TypeCode: "order.status", ItemKey: "created", Value: "0"},
		{ID: 2, TypeCode: "order.status", ItemKey: "paid", Value: "1"},
	}
	// 同类型内成员稳定标识重复
	if err := ValidateDictItemUniqueness(existing, DictItem{TypeCode: "order.status", ItemKey: "created", Value: "9"}, 0); err == nil {
		t.Fatal("成员稳定标识重复应被拒绝")
	}
	// 同类型内存储值重复
	if err := ValidateDictItemUniqueness(existing, DictItem{TypeCode: "order.status", ItemKey: "other", Value: "1"}, 0); err == nil {
		t.Fatal("存储值重复应被拒绝")
	}
	// 编辑时排除自身后应允许原值
	if err := ValidateDictItemUniqueness(existing, DictItem{TypeCode: "order.status", ItemKey: "created", Value: "0"}, 1); err != nil {
		t.Fatalf("编辑自身不应与自身冲突：%v", err)
	}
	// 全新成员应通过
	if err := ValidateDictItemUniqueness(existing, DictItem{TypeCode: "order.status", ItemKey: "closed", Value: "2"}, 0); err != nil {
		t.Fatalf("合法新成员应通过：%v", err)
	}
}

func TestCheckDictItemMutationProtectsEnabledValue(t *testing.T) {
	enabled := DictItem{TypeCode: "order.status", ItemKey: "paid", Value: "1", Enabled: true}
	// 已启用成员改存储值应被拦截，且错误可读、指向停用 + 新增的迁移路径
	err := CheckDictItemMutation(enabled, "order.status", "paid", "2")
	if !errors.Is(err, ErrDictItemProtected) {
		t.Fatalf("已启用存储值改号应返回受保护错误，实际 %v", err)
	}
	if !strings.Contains(err.Error(), "停用") || !strings.Contains(err.Error(), "新增") {
		t.Fatalf("错误应说明停用 + 新增的迁移路径，实际 %s", err.Error())
	}
	// 已启用成员改所属类型也应拦截
	if err := CheckDictItemMutation(enabled, "other.type", "paid", "1"); !errors.Is(err, ErrDictItemProtected) {
		t.Fatal("已启用成员变更类型应被拦截")
	}
	// 稳定标识任何时候都不可改
	if err := CheckDictItemMutation(enabled, "order.status", "renamed", "1"); !errors.Is(err, ErrDictItemProtected) {
		t.Fatal("成员稳定标识不可修改")
	}
	// 停用后可改存储值（迁移路径允许）
	disabled := enabled
	disabled.Enabled = false
	if err := CheckDictItemMutation(disabled, "order.status", "paid", "2"); err != nil {
		t.Fatalf("停用成员应允许改号：%v", err)
	}
	// 已启用成员仅改显示名/语义色调不受影响
	if err := CheckDictItemMutation(enabled, "order.status", "paid", "1"); err != nil {
		t.Fatalf("仅编辑显示信息不应被拦截：%v", err)
	}
	// 已启用成员不允许删除
	if err := CheckDictItemDeletion(enabled); !errors.Is(err, ErrDictItemProtected) {
		t.Fatal("已启用成员不允许删除")
	}
	if err := CheckDictItemDeletion(disabled); err != nil {
		t.Fatalf("停用成员应允许删除：%v", err)
	}
}

func TestResolveDictValuesKeepsOriginalAndMarksUnknown(t *testing.T) {
	items := []DictItem{
		{Value: "0", Label: "待支付", Tone: "warning", Enabled: true},
		{Value: "1", Label: "已支付（旧）", Tone: "info", Enabled: false},
	}
	values := []string{"0", "1", "9"}
	got := ResolveDictValues(items, values)
	if len(got) != len(values) {
		t.Fatalf("回显结果数量应与输入一致，实际 %d", len(got))
	}
	for i, item := range got {
		if item.Value != values[i] {
			t.Fatalf("必须保留原始值，位置 %d 得到 %q", i, item.Value)
		}
	}
	if got[0].Status != "active" || got[0].Label != "待支付" {
		t.Fatalf("启用成员应正常回显，实际 %+v", got[0])
	}
	if got[1].Status != "disabled" || !strings.Contains(got[1].Label, "已停用") {
		t.Fatalf("停用成员应标注「已停用」，实际 %+v", got[1])
	}
	if got[2].Status != "unknown" || !strings.Contains(got[2].Label, "未知") || !strings.Contains(got[2].Label, "9") {
		t.Fatalf("未知值应保留原值并标注「未知」，实际 %+v", got[2])
	}
}

func TestValidateDictValueByType(t *testing.T) {
	for _, tc := range []struct {
		valueType string
		value     string
		valid     bool
	}{
		{DictValueTypeString, "任意文本", true},
		{DictValueTypeNumber, "3.14", true},
		{DictValueTypeNumber, "abc", false},
		{DictValueTypeBoolean, "true", true},
		{DictValueTypeBoolean, "yes", false},
	} {
		err := ValidateDictValueByType(tc.valueType, tc.value)
		if tc.valid && err != nil {
			t.Fatalf("%s/%s 应合法：%v", tc.valueType, tc.value, err)
		}
		if !tc.valid && err == nil {
			t.Fatalf("%s/%s 应非法", tc.valueType, tc.value)
		}
	}
}

func TestDictItemPayloadRejectsUICssClass(t *testing.T) {
	// 语义色调只接受标识，不接受任何 UI 库 CSS 类名。
	for _, tone := range []string{"el-tag--success", "text-red-500", "btn-primary"} {
		payload := DictItemPayload{}
		fillValidDictItemPayload(&payload)
		payload.Tone = &tone
		if err := payload.Validate(); !errors.Is(err, ErrDictInvalid) {
			t.Fatalf("色调 %q 应被拒绝（不得保存 UI 库类名）", tone)
		}
	}
}

func fillValidDictItemPayload(p *DictItemPayload) {
	typeCode, itemKey, value, label := "order.status", "paid", "1", "已支付"
	valueType, tone := DictValueTypeString, "success"
	sort, enabled := float64(1), true
	p.TypeCode, p.ItemKey, p.Value, p.Label = &typeCode, &itemKey, &value, &label
	p.ValueType, p.Tone, p.Sort, p.Enabled = &valueType, &tone, &sort, &enabled
}
