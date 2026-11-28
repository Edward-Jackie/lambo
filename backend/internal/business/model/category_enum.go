// #region lambo:generated
// 由 Lambo 契约生成，可由业务代码直接引用；生成区内再次生成会更新，区外手写代码保留。
// 契约：docs/contracts/category.json（v1.0.0）
package model

import (
	"fmt"
	"sort"
)

// ErrUnknownCategoryEnumValue 表示契约未声明的历史或异常存储值。
var ErrUnknownCategoryEnumValue = fmt.Errorf("未知的枚举存储值")

// CategoryStatus 分类启停状态
// 存储值稳定，展示名称与色调不改变业务语义。
type CategoryStatus float64

const (
	// Enabled：启用 —— 正常展示与使用
	CategoryStatusEnabled CategoryStatus = 1
	// Disabled：停用 —— 不再参与新增可选范围
	CategoryStatusDisabled CategoryStatus = 0
)

// CategoryStatusMember 是成员的展示投影，不参与业务判断。
type CategoryStatusMember struct {
	Key         string
	Value       float64
	Label       string
	Description string
	Tone        string
	Disabled    bool
	Sort        int
}

// CategoryStatusMembers 按排序返回全部成员，包含已停用成员以便历史值回显。
func CategoryStatusMembers() []CategoryStatusMember {
	return []CategoryStatusMember{
		{Key: "Enabled", Value: 1, Label: "启用", Description: "正常展示与使用", Tone: "success", Disabled: false, Sort: 1},
		{Key: "Disabled", Value: 0, Label: "停用", Description: "不再参与新增可选范围", Tone: "info", Disabled: false, Sort: 2},
	}
}

// ParseCategoryStatus 将存储值解析为具名枚举；未知值返回可诊断错误，不静默降级。
func ParseCategoryStatus(value float64) (CategoryStatus, error) {
	for _, member := range CategoryStatusMembers() {
		if member.Value == value {
			return CategoryStatus(value), nil
		}
	}
	return CategoryStatus(value), fmt.Errorf("%w: 未知的CategoryStatus存储值 %v", ErrUnknownCategoryEnumValue, value)
}

// Member 返回成员的展示信息；停用成员仍可回显，未知值标注为「未知」。
func (v CategoryStatus) Member() CategoryStatusMember {
	for _, member := range CategoryStatusMembers() {
		if member.Value == float64(v) {
			return member
		}
	}
	return CategoryStatusMember{Key: "Unknown", Value: float64(v), Label: "未知", Tone: "danger", Disabled: true}
}

// Label 返回中文名称，未知值返回带诊断信息的文案。
func (v CategoryStatus) Label() string {
	member := v.Member()
	if member.Key == "Unknown" || member.Disabled {
		return member.Label + "（" + fmt.Sprint(float64(v)) + "）"
	}
	return member.Label
}

// IsKnown 判断存储值是否在契约成员中。
func (v CategoryStatus) IsKnown() bool { _, err := ParseCategoryStatus(float64(v)); return err == nil }

// ActiveCategoryStatusOptions 返回未停用成员，供新增表单与查询筛选使用。
func ActiveCategoryStatusOptions() []CategoryStatusMember {
	result := make([]CategoryStatusMember, 0)
	for _, member := range CategoryStatusMembers() {
		if !member.Disabled {
			result = append(result, member)
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Sort < result[j].Sort })
	return result
}

// #endregion lambo:generated
