package repository

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm/clause"
)

func exprOf(t *testing.T, expr clause.Expression) clause.Expr {
	t.Helper()
	e, ok := expr.(clause.Expr)
	if !ok {
		t.Fatalf("期望 clause.Expr，得到 %T", expr)
	}
	return e
}

func columnOf(t *testing.T, value interface{}, want string) {
	t.Helper()
	col, ok := value.(clause.Column)
	if !ok {
		t.Fatalf("期望 clause.Column，得到 %T", value)
	}
	if col.Name != want {
		t.Fatalf("列名应为 %s，得到 %s", want, col.Name)
	}
}

func TestAncestorPrefix(t *testing.T) {
	cases := []struct {
		ancestors string
		deptID    uint64
		want      string
	}{
		{"0,1", 3, "0,1,3,"},
		{"0", 1, "0,1,"},
		{"", 3, ",3,"},
		{"0,1,3", 7, "0,1,3,7,"},
		{"0,1,", 3, "0,1,3,"},
	}
	for _, c := range cases {
		if got := ancestorPrefix(c.ancestors, c.deptID); got != c.want {
			t.Fatalf("ancestorPrefix(%q, %d) = %q，期望 %q", c.ancestors, c.deptID, got, c.want)
		}
	}
}

// LIKE 的 pattern 恒以前缀 + '%' 结尾，等价于字符串前缀匹配；
// 这里直接验证「本部门及以下」只命中子孙，且不会把 ID 3 误匹配成 30。
func TestAncestorPrefixMatchesOnlyDescendants(t *testing.T) {
	prefix := ancestorPrefix("0,1", 3)
	if !strings.HasSuffix(prefix, ",") {
		t.Fatal("前缀必须以逗号结尾以避免 ID 前缀误匹配")
	}
	for _, value := range []string{"0,1,3,", "0,1,3,7,", "0,1,3,7,9,"} {
		if !strings.HasPrefix(value, prefix) {
			t.Fatalf("子孙路径 %q 应匹配前缀 %q", value, prefix)
		}
	}
	for _, value := range []string{"0,", "0,1,", "0,1,30,", "0,1,300,", "0,2,3,"} {
		if strings.HasPrefix(value, prefix) {
			t.Fatalf("非子孙路径 %q 不应匹配前缀 %q", value, prefix)
		}
	}
}

func TestDataScopeClauseAllNoFilter(t *testing.T) {
	expr, err := dataScopeClause(model.ScopeContext{Scope: model.DataScopeAll}, "dept_id", "owner_id")
	if err != nil || expr != nil {
		t.Fatalf("全部数据不应附加条件，得到 %v, %v", expr, err)
	}
}

func TestDataScopeClauseCustom(t *testing.T) {
	expr, err := dataScopeClause(model.ScopeContext{
		Scope: model.DataScopeCustom, CustomDeptIDs: []uint64{3, 5, 7},
	}, "t.dept_id", "t.owner_id")
	if err != nil {
		t.Fatal(err)
	}
	e := exprOf(t, expr)
	if e.SQL != "? IN (?,?,?)" {
		t.Fatalf("自定义应生成参数化 IN，得到 %q", e.SQL)
	}
	if strings.ContainsAny(e.SQL, "357") {
		t.Fatal("SQL 中不得出现部门 ID 字面量")
	}
	if len(e.Vars) != 4 {
		t.Fatalf("应有 1 个列 + 3 个绑定变量，得到 %d", len(e.Vars))
	}
	columnOf(t, e.Vars[0], "t.dept_id")
	for i, want := range []uint64{3, 5, 7} {
		if got, ok := e.Vars[i+1].(uint64); !ok || got != want {
			t.Fatalf("第 %d 个绑定变量应为 %d，得到 %v", i, want, e.Vars[i+1])
		}
	}
}

func TestDataScopeClauseCustomWithoutDeptsDenies(t *testing.T) {
	expr, err := dataScopeClause(model.ScopeContext{Scope: model.DataScopeCustom}, "dept_id", "owner_id")
	if err != nil {
		t.Fatal(err)
	}
	if e := exprOf(t, expr); e.SQL != "1 = 0" {
		t.Fatalf("未配置任何部门应默认拒绝，得到 %q", e.SQL)
	}
}

func TestDataScopeClauseDept(t *testing.T) {
	expr, err := dataScopeClause(model.ScopeContext{Scope: model.DataScopeDept, DeptID: 9}, "dept_id", "owner_id")
	if err != nil {
		t.Fatal(err)
	}
	e := exprOf(t, expr)
	if e.SQL != "? = ?" || len(e.Vars) != 2 {
		t.Fatalf("本部门应生成参数化等值条件，得到 %q / %v", e.SQL, e.Vars)
	}
	columnOf(t, e.Vars[0], "dept_id")
	if got := e.Vars[1].(uint64); got != 9 {
		t.Fatalf("应绑定账号部门 9，得到 %d", got)
	}
}

func TestDataScopeClauseDeptAndChild(t *testing.T) {
	expr, err := dataScopeClause(model.ScopeContext{
		Scope: model.DataScopeDeptAndChild, DeptID: 3, DeptAncestors: "0,1",
	}, "dept_id", "owner_id")
	if err != nil {
		t.Fatal(err)
	}
	e := exprOf(t, expr)
	want := "? IN (SELECT id FROM system_dept WHERE id = ? OR ancestors = ? OR ancestors LIKE ?)"
	if e.SQL != want {
		t.Fatalf("本部门及以下应生成 ancestors 前缀子查询，得到 %q", e.SQL)
	}
	if len(e.Vars) != 4 {
		t.Fatalf("应有 1 个列 + 3 个绑定变量，得到 %d", len(e.Vars))
	}
	columnOf(t, e.Vars[0], "dept_id")
	if got := e.Vars[1].(uint64); got != 3 {
		t.Fatalf("应绑定部门 3，得到 %d", got)
	}
	if got := e.Vars[2].(string); got != "0,1,3" {
		t.Fatalf("直属子部门路径不匹配：%q", got)
	}
	if got := e.Vars[3].(string); got != "0,1,3,%" {
		t.Fatalf("应绑定 ancestors 前缀 0,1,3,%%，得到 %q", got)
	}
}

func TestDataScopeClauseZeroDeptDenies(t *testing.T) {
	for _, scope := range []model.DataScope{model.DataScopeDept, model.DataScopeDeptAndChild} {
		expr, err := dataScopeClause(model.ScopeContext{Scope: scope}, "dept_id", "owner_id")
		if err != nil {
			t.Fatal(err)
		}
		if e := exprOf(t, expr); e.SQL != "1 = 0" {
			t.Fatalf("%s 未分配部门时应默认拒绝，得到 %q", scope, e.SQL)
		}
	}
}

func TestDataScopeClauseSelf(t *testing.T) {
	expr, err := dataScopeClause(model.ScopeContext{Scope: model.DataScopeSelf, ActorID: 42}, "dept_id", "t.owner_id")
	if err != nil {
		t.Fatal(err)
	}
	e := exprOf(t, expr)
	if e.SQL != "? = ?" || len(e.Vars) != 2 {
		t.Fatalf("仅本人应生成参数化等值条件，得到 %q / %v", e.SQL, e.Vars)
	}
	columnOf(t, e.Vars[0], "t.owner_id")
	if got := e.Vars[1].(uint64); got != 42 {
		t.Fatalf("应绑定 actorID 42，得到 %d", got)
	}
}

func TestDataScopeClauseSelfWithoutActorDenies(t *testing.T) {
	expr, err := dataScopeClause(model.ScopeContext{Scope: model.DataScopeSelf}, "dept_id", "owner_id")
	if err != nil {
		t.Fatal(err)
	}
	if e := exprOf(t, expr); e.SQL != "1 = 0" {
		t.Fatalf("无 actorID 时仅本人应退化为恒假，得到 %q", e.SQL)
	}
}

func TestDataScopeClauseRejectsUnknownScope(t *testing.T) {
	_, err := dataScopeClause(model.ScopeContext{Scope: model.DataScope("wildcard")}, "dept_id", "owner_id")
	if !errors.Is(err, model.ErrDataScopeUnknown) {
		t.Fatalf("未知范围应返回 ErrDataScopeUnknown，实际 %v", err)
	}
}

func TestDataScopeClauseRejectsUnsafeColumns(t *testing.T) {
	for _, bad := range []string{"dept_id; DROP TABLE x", "1=1 OR dept_id", "", "a.b.c", "dept-id", "dept_id --"} {
		if _, err := dataScopeClause(model.ScopeContext{Scope: model.DataScopeAll}, bad, "owner_id"); err == nil {
			t.Fatalf("非法部门列名 %q 应被拒绝", bad)
		}
	}
	for _, bad := range []string{"owner_id; DELETE FROM t", "", "x.y.z"} {
		if _, err := dataScopeClause(model.ScopeContext{Scope: model.DataScopeAll}, "dept_id", bad); err == nil {
			t.Fatalf("非法负责人列名 %q 应被拒绝", bad)
		}
	}
}

func TestResolveScopeDefaultsToDeny(t *testing.T) {
	// 完全没有范围快照：仅本人且 actorID 为 0，后续会退化为恒假条件。
	scope := resolveScope(context.Background())
	if scope.Scope != model.DataScopeSelf || scope.ActorID != 0 {
		t.Fatalf("空 context 应默认拒绝，得到 %+v", scope)
	}
	// 有 actorID 但仍无范围快照：仅本人，绝不因缺失而变为全部数据。
	ctx := model.WithActor(context.Background(), 42)
	scope = resolveScope(ctx)
	if scope.Scope != model.DataScopeSelf || scope.ActorID != 42 {
		t.Fatalf("缺范围快照时应退化为仅本人，得到 %+v", scope)
	}
	// 注入的后端计算快照优先。
	injected := model.WithDataScope(ctx, model.ScopeContext{Scope: model.DataScopeAll, ActorID: 42, DeptID: 7})
	scope = resolveScope(injected)
	if scope.Scope != model.DataScopeAll || scope.DeptID != 7 {
		t.Fatalf("注入的快照应被采用，得到 %+v", scope)
	}
}

func TestDeptTreeCondition(t *testing.T) {
	expr, err := deptTreeCondition("d.dept_id", 3, "0,1")
	if err != nil {
		t.Fatal(err)
	}
	if expr.SQL != "? IN (SELECT id FROM system_dept WHERE id = ? OR ancestors = ? OR ancestors LIKE ?)" {
		t.Fatalf("部门筛选应复用前缀子查询，得到 %q", expr.SQL)
	}
	columnOf(t, expr.Vars[0], "d.dept_id")
	if expr.Vars[2].(string) != "0,1,3" || expr.Vars[3].(string) != "0,1,3,%" {
		t.Fatalf("直属子部门与子孙路径不匹配：%v", expr.Vars)
	}
	if _, err := deptTreeCondition("bad;col", 3, "0,1"); err == nil {
		t.Fatal("非法列名应被拒绝")
	}
}
