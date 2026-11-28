package repository

import (
	"testing"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
)

func TestValidateDeptParentRejectsCycles(t *testing.T) {
	all := []model.SystemDept{
		{ID: 1, ParentID: 0, Name: "总部"},
		{ID: 2, ParentID: 1, Name: "技术部"},
		{ID: 3, ParentID: 2, Name: "后端组"},
	}
	for _, c := range []struct {
		name     string
		id       uint64
		parentID uint64
	}{
		{"新建挂到已有部门", 0, 2},
		{"已有部门挂到根", 1, 0},
		{"已有部门挂到兄弟路径", 3, 1},
	} {
		if err := validateDeptParent(all, c.id, c.parentID); err != nil {
			t.Fatalf("%s 应通过：%v", c.name, err)
		}
	}
	for _, c := range []struct {
		name     string
		id       uint64
		parentID uint64
	}{
		{"指向自身", 2, 2},
		{"祖先指向后代", 1, 3},
		{"指向不存在的部门", 0, 99},
	} {
		if err := validateDeptParent(all, c.id, c.parentID); err == nil {
			t.Fatalf("%s 应被拒绝", c.name)
		}
	}
	// 脏数据里已存在的环，上溯时会遇到重复节点而终止并报错。
	cyclic := []model.SystemDept{
		{ID: 1, ParentID: 0},
		{ID: 2, ParentID: 3},
		{ID: 3, ParentID: 2},
	}
	if err := validateDeptParent(cyclic, 0, 2); err == nil {
		t.Fatal("已有循环链应被拒绝而不是无限上溯")
	}
}

func TestAncestorsForIgnoresStoredPaths(t *testing.T) {
	// Ancestors 字段故意写错：重算只依赖 ParentID 链，能自愈历史脏路径。
	all := []model.SystemDept{
		{ID: 1, ParentID: 0, Ancestors: "bad"},
		{ID: 2, ParentID: 1, Ancestors: "bad,bad"},
		{ID: 3, ParentID: 2, Ancestors: "bad,bad,bad"},
	}
	byID := map[uint64]model.SystemDept{}
	for _, d := range all {
		byID[d.ID] = d
	}
	cases := []struct {
		id   uint64
		want string
	}{
		{1, "0"},
		{2, "0,1"},
		{3, "0,1,2"},
	}
	for _, c := range cases {
		got := ancestorsFor(byID[c.id], byID, map[uint64]bool{c.id: true})
		if got != c.want {
			t.Fatalf("部门 %d 的路径应为 %q，得到 %q", c.id, c.want, got)
		}
	}
	if got := ancestorsFor(model.SystemDept{ParentID: 3}, byID, map[uint64]bool{}); got != "0,1,2,3" {
		t.Fatalf("新建子部门路径应为 0,1,2,3，得到 %q", got)
	}
}

func TestCheckDeptNameUnique(t *testing.T) {
	all := []model.SystemDept{
		{ID: 1, ParentID: 0, Name: "研发部"},
		{ID: 2, ParentID: 0, Name: "市场部"},
		{ID: 3, ParentID: 1, Name: "研发部"},
	}
	if err := checkDeptNameUnique(all, 0, 0, "研发部"); err == nil {
		t.Fatal("同级同名应被拒绝")
	}
	if err := checkDeptNameUnique(all, 0, 1, "研发部"); err == nil {
		t.Fatal("目标层级已有同名部门应被拒绝")
	}
	if err := checkDeptNameUnique(all, 0, 0, "财务部"); err != nil {
		t.Fatalf("未占用的名称应通过：%v", err)
	}
	if err := checkDeptNameUnique(all, 1, 0, "研发部"); err != nil {
		t.Fatalf("编辑自身应排除自身记录：%v", err)
	}
	if err := checkDeptNameUnique(all, 1, 1, "研发部"); err == nil {
		t.Fatal("编辑自身换到已有同名部门层级应被拒绝")
	}
}
