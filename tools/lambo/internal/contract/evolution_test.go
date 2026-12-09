package contract

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEvolutionReportsFieldInterfaceRoleAndState(t *testing.T) {
	previous := &Contract{
		Name: "widget", Domain: "business", API: "/api/widgets", IDType: "number", Permission: "biz:widget",
		Fields: []FieldDef{{Name: "memo", Type: "string", MaxLength: 100}},
		Enums: []EnumDef{{Name: "WidgetState", StorageType: "number", Members: []EnumMember{
			{Key: "Pending", Value: json.Number("0"), Label: "待确认"},
		}}},
		AccessRules: []AccessRule{{Role: "主管", Entry: "POST /api/widgets/1/confirm", Permission: "biz:widget:confirm", Mode: "execute", Scope: "all"}},
		Actions:     []ActionDef{{Name: "confirm", From: []string{"Pending"}, To: "Done", StateEnum: "WidgetState"}},
	}
	current := *previous
	current.API = "/api/v2/widgets"
	current.Fields = []FieldDef{{Name: "memo", Type: "string", MaxLength: 10}, {Name: "code", Required: true}}
	current.Enums = []EnumDef{{Name: "WidgetState", StorageType: "number", Members: []EnumMember{
		{Key: "Pending", Value: json.Number("2"), Label: "待确认"},
	}}}
	current.AccessRules = []AccessRule{{Role: "主管", Entry: "POST /api/widgets/1/confirm", Permission: "biz:widget:confirm", Mode: "execute", Scope: "dept"}}
	current.Actions = []ActionDef{{Name: "confirm", From: []string{"Pending"}, To: "UnderReview", StateEnum: "WidgetState"}}
	diff := Compare(previous, &current)
	got := strings.Join(diff.Breaking, "\n")
	for _, want := range []string{"字段 memo", "字段 code", "/api/v2/widgets", "角色 主管", "动作 confirm", "存储值 0"} {
		if !strings.Contains(got, want) {
			t.Errorf("发布差异未覆盖 %s：\n%s", want, got)
		}
	}
	if len(diff.ChangedValues) != 1 || !strings.Contains(diff.ChangedValues[0], "0 → 2") {
		t.Fatalf("预期明确的新旧历史状态映射：%v", diff.ChangedValues)
	}
}

func TestDraftDesignAuditsSeparateSubjectsAndDescribedFields(t *testing.T) {
	c := &Contract{
		IDType: "string", DataScope: DataScopeDef{OwnerField: "created_by", DeptField: "dept_id"},
		Fields: []FieldDef{{Name: "note"}},
		Design: &DraftDesign{
			Subjects: []DesignSubject{{Name: "事项", Kind: "primary", Identity: "ID", Responsibility: "保存事项"}},
			Flows: []DesignFlow{
				{Name: "新增", Subject: "事项", Kind: "main", Entry: "新增", Steps: []string{"写入"}, Expect: "已保存"},
				{Name: "拒绝", Subject: "事项", Kind: "denied", Entry: "新增", Steps: []string{"校验"}, Expect: "未保存"},
			},
		},
	}
	issues := c.designIssues()
	if len(issues) != 2 || issues[0].Code != "DRAFT_FIELD_NOTE" || issues[1].Code != "DRAFT_REDUNDANCY" {
		t.Fatalf("字段备注和冗余决策应明确填写：%v", issues)
	}
	c.Fields[0].Description = "用户填写的补充备注，可空"
	c.Design.Redundancy = []DesignRedundancy{}
	if issues := c.designIssues(); len(issues) != 0 {
		t.Fatalf("完整草稿应通过：%v", issues)
	}
	base := c.BaseFields()
	if len(base) != 5 || !strings.Contains(base[0].Assignment, "UUID") || base[4].Name != "dept_id" {
		t.Fatalf("基础字段与生成模型不符：%v", base)
	}
}
