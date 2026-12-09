package repository

import (
	"testing"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm/clause"
)

func TestDelegationUsesRecipientAndActionScope(t *testing.T) {
	available := []model.ScopeContext{{ActorID: 1, Scope: model.DataScopeDept, DeptID: 7}}
	for _, tc := range []struct {
		name   string
		scope  model.DataScope
		target grantSubject
		want   bool
	}{
		{"同部门本人", model.DataScopeSelf, grantSubject{ID: 2, DeptID: 7}, true},
		{"其他部门本人", model.DataScopeSelf, grantSubject{ID: 3, DeptID: 8}, false},
		{"同部门全部记录", model.DataScopeDept, grantSubject{ID: 2, DeptID: 7}, true},
		{"子部门没有自动委派权", model.DataScopeDept, grantSubject{ID: 3, DeptID: 8, Ancestors: "0,7"}, false},
		{"仅部门不可委派整个子树", model.DataScopeDeptAndChild, grantSubject{ID: 2, DeptID: 7}, false},
		{"仅部门不可委派全域", model.DataScopeAll, grantSubject{ID: 2, DeptID: 7}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ok, err := allowedScope(nil, available, tc.scope, nil, tc.target)
			if err != nil || ok != tc.want {
				t.Fatalf("范围检查结果 %v，错误 %v，预期 %v", ok, err, tc.want)
			}
		})
	}
}

func TestDataScopeCombinesOnlyRolesGrantingAction(t *testing.T) {
	account := model.Account{ID: 1, ExecutionScopes: map[string][]model.ScopeContext{
		"case:read": {{ActorID: 1, Scope: model.DataScopeDept, DeptID: 7}, {ActorID: 1, Scope: model.DataScopeSelf}},
		"post:read": {{ActorID: 1, Scope: model.DataScopeAll}},
	}, DelegationScopes: map[string][]model.ScopeContext{"case:read": {{ActorID: 1, Scope: model.DataScopeAll}}}}
	expr, err := dataScopeClause(account.PermissionScope("case:read"), "dept_id", "owner_id")
	if err != nil {
		t.Fatal(err)
	}
	union, ok := expr.(clause.OrConditions)
	if !ok || len(union.Exprs) != 2 {
		t.Fatalf("同一动作的两项角色范围应取并集，得到 %#v", expr)
	}
	expr, err = dataScopeClause(account.PermissionScope("post:read"), "dept_id", "owner_id")
	if err != nil || expr != nil {
		t.Fatalf("独立岗位动作的全部范围应完整保留，得到 %#v %v", expr, err)
	}
}
