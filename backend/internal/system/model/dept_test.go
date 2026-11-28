package model

import "testing"

func TestBuildDeptTree(t *testing.T) {
	items := []SystemDept{
		{ID: 1, ParentID: 0, Name: "总部"},
		{ID: 2, ParentID: 1, Name: "技术部"},
		{ID: 3, ParentID: 2, Name: "后端组"},
		{ID: 4, ParentID: 0, Name: "分公司"},
		{ID: 9, ParentID: 99, Name: "孤儿"},
	}
	tree := BuildDeptTree(items)
	if len(tree) != 3 {
		t.Fatalf("根应有总部、分公司与挂到根的孤儿，得到 %d", len(tree))
	}
	if tree[0].ID != 1 || tree[1].ID != 4 || tree[2].ID != 9 {
		t.Fatal("根节点顺序应与输入一致")
	}
	if len(tree[0].Children) != 1 || tree[0].Children[0].ID != 2 {
		t.Fatal("总部应包含技术部")
	}
	tech := tree[0].Children[0]
	if len(tech.Children) != 1 || tech.Children[0].ID != 3 {
		t.Fatal("技术部应包含后端组")
	}
	if len(tree[1].Children) != 0 || len(tree[2].Children) != 0 {
		t.Fatal("叶子节点不应有子节点")
	}
}

func TestBuildDeptTreeDefendsCycle(t *testing.T) {
	// 2 与 3 互相为父形成环，且都挂不到根；构建不得递归爆栈。
	items := []SystemDept{
		{ID: 1, ParentID: 0, Name: "根"},
		{ID: 2, ParentID: 3},
		{ID: 3, ParentID: 2},
	}
	tree := BuildDeptTree(items)
	if len(tree) != 1 || tree[0].ID != 1 || len(tree[0].Children) != 0 {
		t.Fatal("环不应挂到根或造成递归")
	}
}

func TestSystemDeptPayloadValidate(t *testing.T) {
	name := "  研发部  "
	parent := uint64(0)
	sort := 0
	enabled := true
	payload := &SystemDeptPayload{Name: &name, ParentID: &parent, Sort: &sort, Enabled: &enabled}
	if err := payload.Validate(); err != nil {
		t.Fatalf("合法部门应通过：%v", err)
	}
	if *payload.Name != "研发部" {
		t.Fatal("部门名称应去除首尾空白")
	}
	empty := ""
	if err := (&SystemDeptPayload{Name: &empty, ParentID: &parent, Sort: &sort, Enabled: &enabled}).Validate(); err == nil {
		t.Fatal("空名称应被拒绝")
	}
	badSort := -1
	if err := (&SystemDeptPayload{Name: &name, ParentID: &parent, Sort: &badSort, Enabled: &enabled}).Validate(); err == nil {
		t.Fatal("负排序应被拒绝")
	}
}
