package blueprint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
)

func TestScopedCRUDGeneration(t *testing.T) {
	root := setupProject(t)
	c := samplePlainContract()
	c.DataScope = contract.DataScopeDef{Rule: "按角色范围", OwnerField: "created_by", DeptField: "dept_id"}
	writeContract(t, root, c)
	t.Cleanup(func() { generateDryRun, generateCheck = false, false })
	for _, args := range [][]string{{"draft", c.Name}, {"review", c.Name}, {"freeze", c.Name}, {"generate", c.Name, "--dry-run"}, {"generate", c.Name}, {"generate", c.Name, "--check"}} {
		generateDryRun, generateCheck = false, false
		if out, err := run(t, args...); err != nil {
			t.Fatalf("%v：%v\n%s", args, err, out)
		}
	}
	sources := map[string][]string{
		"model/widget.go":      {"column:created_by;index", "column:dept_id;index", "type WidgetPayload struct"},
		"repository/widget.go": {"ApplyCRUDScope", "CRUDOwnership", `"catalog:widget:query"`, `"catalog:widget:update"`, `"catalog:widget:delete"`, `"catalog:widget:create"`},
		"handler/widget.go":    {"ErrIAMForbidden", "StatusForbidden"},
	}
	for path, parts := range sources {
		data, err := os.ReadFile(filepath.Join(root, "backend/internal/business", path))
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range parts {
			if !strings.Contains(string(data), part) {
				t.Errorf("%s 缺少 %s", path, part)
			}
		}
	}
}

func TestCRUDScopeDeclarations(t *testing.T) {
	for _, tc := range []struct {
		label, mode, scope string
		ok                 bool
	}{
		{"受限执行缺少归属", "execute", "dept", false}, {"全局共享", "execute", "all", true}, {"仅委派", "delegate", "dept", true},
	} {
		c := samplePlainContract()
		var allow, deny string
		for _, s := range c.Scenarios {
			if s.Kind == "success" {
				allow = s.Name
			}
			if s.Kind == "failure" {
				deny = s.Name
			}
		}
		c.AccessRules = []contract.AccessRule{{Role: "操作员", Entry: "列表", Permission: "catalog:widget:query", Mode: tc.mode, Scope: tc.scope, AllowScenario: allow, DenyScenario: deny}}
		if err := c.Validate(); (err == nil) != tc.ok {
			t.Errorf("%s：%v", tc.label, err)
		}
	}
	for _, col := range []string{"createdBy", "deptId", "deptID"} {
		c := samplePlainContract()
		c.DataScope = contract.DataScopeDef{OwnerField: "created_by", DeptField: "dept_id"}
		c.Fields = append(c.Fields, contract.FieldDef{Name: col, Label: "归属", Type: "number"})
		if err := c.Validate(); err == nil {
			t.Errorf("应拒绝重复归属字段 %s", col)
		}
	}
	c := samplePlainContract()
	c.DataScope = contract.DataScopeDef{OwnerField: "author_id"}
	if err := c.Validate(); err == nil {
		t.Fatal("应拒绝自定义归属字段")
	}
}
