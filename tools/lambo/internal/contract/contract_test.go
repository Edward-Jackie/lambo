package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleContract() *Contract {
	return &Contract{
		Version: "1.0.0", Name: "leave-request", Domain: "business", Title: "部门申请审批",
		Description: "流程示例", API: "/api/leave-requests", Permission: "leave:request", IDType: "number",
		DataScope: DataScopeDef{Rule: "按部门", OwnerField: "applicantId", DeptField: "deptId"},
		Enums: []EnumDef{{
			Name: "LeaveRequestStatus", StorageType: "string", Description: "申请单状态", Field: "status",
			Members: []EnumMember{
				{Key: "Draft", Value: "draft", Label: "草稿", Tone: "info", Sort: 1},
				{Key: "Submitted", Value: "submitted", Label: "待审核", Tone: "warning", Sort: 2},
				{Key: "Approved", Value: "approved", Label: "已通过", Tone: "success", Sort: 3},
				{Key: "Rejected", Value: "rejected", Label: "已驳回", Tone: "danger", Sort: 4},
			},
		}},
		Fields: []FieldDef{
			{Name: "title", Label: "标题", Type: "string", Required: true, Search: true, MaxLength: 128, ModifyPolicy: "editable"},
			{Name: "status", Label: "状态", Type: "enum", Enum: "LeaveRequestStatus", Required: true, Search: true, ReadOnly: true, Default: "draft", ModifyPolicy: "action"},
			{Name: "version", Label: "版本号", Type: "number", Required: true, ReadOnly: true, Default: json.Number("1"), ModifyPolicy: "backend"},
		},
		Actions: []ActionDef{
			{Name: "submit", Label: "提交", From: []string{"Draft", "Rejected"}, To: "Submitted", StateEnum: "LeaveRequestStatus", Permission: "leave:request:submit", Guard: "仅本人", Scope: "owner", Idempotent: true, Transactions: true},
			{Name: "approve", Label: "通过", From: []string{"Submitted"}, To: "Approved", StateEnum: "LeaveRequestStatus", Permission: "leave:request:approve", Guard: "主管且禁止自审", Scope: "deptAndChild", Idempotent: true, Transactions: true},
		},
		Scenarios: []ScenarioDef{
			{Name: "提交成功", Kind: "success", Rule: "submit", Expect: "状态变为待审核"},
			{Name: "非法状态拒绝", Kind: "failure", Rule: "submit", Expect: "409"},
			{Name: "自审拒绝", Kind: "failure", Rule: "approve", Expect: "403"},
		},
	}
}

func TestContractValidate(t *testing.T) {
	if err := sampleContract().Validate(); err != nil {
		t.Fatalf("示例契约应通过校验：%v", err)
	}
}

func TestContractRejectsUnknownFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(path, []byte(`{"version":"1","name":"x","unknown":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("应拒绝未知字段，实际：%v", err)
	}
}

func TestContractRejectsTrailingContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	data, _ := json.Marshal(sampleContract())
	if err := os.WriteFile(path, append(data, []byte(` {"extra":1}`)...), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "一个 JSON 对象") {
		t.Fatalf("应拒绝尾随内容，实际：%v", err)
	}
}

func TestEnumValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Contract)
		want   string
	}{
		{"成员标识重复", func(c *Contract) { c.Enums[0].Members[1].Key = "Draft" }, "重复"},
		{"存储值重复", func(c *Contract) { c.Enums[0].Members[1].Value = "draft" }, "重复"},
		{"存储值类型不匹配", func(c *Contract) { c.Enums[0].Members[1].Value = 2 }, "不匹配"},
		{"非法色调", func(c *Contract) { c.Enums[0].Members[1].Tone = "rainbow" }, "色调"},
		{"字段引用不存在的枚举", func(c *Contract) { c.Fields[1].Enum = "Missing" }, "不存在"},
		{"枚举默认值越界", func(c *Contract) { c.Fields[1].Default = "unknown" }, "不在枚举"},
		{"只读动作字段可编辑", func(c *Contract) { c.Fields[1].ReadOnly = false }, "普通编辑任意指定"},
		{"敏感字段作为查询条件", func(c *Contract) { c.Fields[0].Sensitive = true }, "敏感字段"},
		{"动作缺少事务声明", func(c *Contract) { c.Actions[0].Transactions = false }, "事务"},
		{"动作引用未知源状态", func(c *Contract) { c.Actions[0].From = []string{"Nope"} }, "源状态"},
		{"动作缺少失败路径", func(c *Contract) { c.Scenarios = c.Scenarios[:1] }, "失败路径"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := sampleContract()
			tc.mutate(c)
			err := c.Validate()
			if err == nil {
				// 结构校验通过时，一致性类问题必须体现在审核结论中。
				audit := c.Review()
				if audit.Passed {
					t.Fatalf("应被拒绝，但结构校验与审核都通过")
				}
				return
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误信息应包含 %q，实际：%v", tc.want, err)
			}
		})
	}
}

func TestReviewBlockingIssues(t *testing.T) {
	c := sampleContract()
	// 状态机存在无入口状态时审核必须阻断。
	c.Enums[0].Members = append(c.Enums[0].Members, EnumMember{Key: "Orphan", Value: "orphan", Label: "孤立", Sort: 9})
	audit := c.Review()
	if audit.Passed {
		t.Fatal("存在无合法入口的状态，审核不应通过")
	}
	found := false
	for _, issue := range audit.Issues {
		if issue.Code == "STATE_NO_ENTRY" && issue.Blocking {
			found = true
		}
	}
	if !found {
		t.Fatalf("应包含 STATE_NO_ENTRY 阻断项，实际：%+v", audit.Issues)
	}
}

func TestReviewDetectsMissingInitialState(t *testing.T) {
	c := sampleContract()
	c.Fields[1].Default = nil
	audit := c.Review()
	found := false
	for _, issue := range audit.Issues {
		if issue.Code == "STATE_INITIAL" && issue.Blocking {
			found = true
		}
	}
	if !found {
		t.Fatalf("缺少初始状态应阻断，实际：%+v", audit.Issues)
	}
}

func TestDeriveSchema(t *testing.T) {
	c := sampleContract()
	schema := c.Derive()
	if schema.ContractHash != c.Hash() || schema.ContractVersion != c.Version {
		t.Fatal("Schema 必须引用契约版本与摘要")
	}
	if len(schema.Fields) != len(c.Fields) || len(schema.Enums) != 1 {
		t.Fatalf("派生字段或枚举数量不符：%+v", schema)
	}
	if schema.Fields[1].Type != "string" || len(schema.Fields[1].Options) != 4 {
		t.Fatalf("枚举字段应投影为 string 并携带 4 个选项：%+v", schema.Fields[1])
	}
	if schema.Fields[1].ModifyPolicy != "action" || !schema.Fields[1].ReadOnly {
		t.Fatal("动作专属字段必须保持只读策略")
	}
	if len(schema.Gaps) == 0 {
		t.Fatal("能力缺口必须显式列出，不能静默降级为普通 CRUD")
	}
}

func TestCompareBreakingChanges(t *testing.T) {
	frozen := sampleContract()
	draft := sampleContract()
	// 改号：冻结成员的存储值被删除，属于破坏性变更。
	draft.Enums[0].Members[1].Value = "submitted_v2"
	diff := Compare(frozen, draft)
	if len(diff.Breaking) == 0 {
		t.Fatal("存储值改号应被识别为破坏性变更")
	}
}

func TestCompareSafeEvolution(t *testing.T) {
	frozen := sampleContract()
	draft := sampleContract()
	draft.Enums[0].Members[1].Label = "待主管审核" // 仅改中文名称
	draft.Enums[0].Members[2].Disabled = true // 停用而非删除
	draft.Enums[0].Members = append(draft.Enums[0].Members, EnumMember{Key: "Archived", Value: "archived", Label: "已归档", Sort: 9})
	diff := Compare(frozen, draft)
	if len(diff.Breaking) != 0 {
		t.Fatalf("名称变化、停用与新增成员不应阻断：%+v", diff.Breaking)
	}
	if len(diff.RenamedLabels) == 0 || len(diff.DisabledKeys) == 0 || len(diff.AddedMembers) == 0 {
		t.Fatalf("应记录名称变化、停用与新增：%+v", diff)
	}
}

func TestStateEnumAndMemberLookup(t *testing.T) {
	c := sampleContract()
	state := c.StateEnum()
	if state == nil || state.Name != "LeaveRequestStatus" {
		t.Fatalf("应定位状态枚举，实际：%v", state)
	}
	if _, ok := state.MemberByKey("Draft"); !ok {
		t.Fatal("应能按稳定标识查找成员")
	}
	if _, ok := state.MemberByValue("submitted"); !ok {
		t.Fatal("应能按存储值查找成员")
	}
	if state.HasValue("missing") {
		t.Fatal("未知值不应被判定为已知成员")
	}
}
