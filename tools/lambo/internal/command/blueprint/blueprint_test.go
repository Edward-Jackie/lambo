package blueprint

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
)

// setupProject 构造最小 Lambo 项目目录，避免测试依赖真实仓库。
func setupProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{
		"docs/contracts", "docs/blueprints",
		"backend/internal/business/model", "backend/internal/business/seed",
		"frontend/apps/web-ele/src/views/business", "frontend/apps/web-ele/src/api/business",
		"frontend/apps/web-ele/src/router/routes/modules/business",
	} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "backend", "go.mod"), []byte("module example.com/shop/backend\n\ngo 1.27.1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "frontend", "apps", "web-ele", "package.json"), []byte(`{"name":"@vben/web-ele"}`), 0644); err != nil {
		t.Fatal(err)
	}
	rootPath = root
	t.Cleanup(func() { rootPath = "" })
	return root
}

func writeContract(t *testing.T, root string, c *contract.Contract) {
	t.Helper()
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "docs", "contracts", c.Name+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	// 直接复用真实命令组，保证测试覆盖注册后的行为。
	CmdBlueprint.SetArgs(args)
	var out bytes.Buffer
	CmdBlueprint.SetOut(&out)
	CmdBlueprint.SetErr(&out)
	CmdBlueprint.SilenceErrors = true
	CmdBlueprint.SilenceUsage = true
	err := CmdBlueprint.Execute()
	CmdBlueprint.SetArgs(nil)
	return out.String(), err
}

func samplePlainContract() *contract.Contract {
	return &contract.Contract{
		Version: "1.0.0", Name: "widget", Domain: "business", Title: "部件管理",
		Description: "普通 CRUD 示例", API: "/api/widgets", Permission: "catalog:widget", IDType: "number",
		Enums: []contract.EnumDef{{
			Name: "WidgetStatus", StorageType: "number", Description: "部件状态", Field: "status",
			Members: []contract.EnumMember{
				{Key: "Enabled", Value: json.Number("1"), Label: "启用", Tone: "success", Sort: 1},
				{Key: "Disabled", Value: json.Number("0"), Label: "停用", Tone: "info", Sort: 2},
			},
		}},
		Fields: []contract.FieldDef{
			{Name: "name", Label: "名称", Type: "string", Required: true, Search: true, MaxLength: 64, ModifyPolicy: "editable"},
			{Name: "status", Label: "状态", Type: "enum", Enum: "WidgetStatus", Required: true, Search: true, Default: json.Number("1"), ModifyPolicy: "editable"},
		},
		Scenarios: []contract.ScenarioDef{
			{Name: "新增成功", Kind: "success", Rule: "字段校验", Expect: "返回持久化记录"},
			{Name: "非法状态", Kind: "failure", Rule: "枚举校验", Expect: "400"},
		},
	}
}

func TestBlueprintFullLifecycle(t *testing.T) {
	root := setupProject(t)
	c := samplePlainContract()
	writeContract(t, root, c)

	// 1. 草图阶段不写业务代码。
	if out, err := run(t, "draft", "widget"); err != nil {
		t.Fatalf("draft 失败：%v\n%s", err, out)
	}
	for _, name := range []string{"draft.md", "schema.json", "codemap.md"} {
		if _, err := os.Stat(filepath.Join(root, "docs", "blueprints", "widget", name)); err != nil {
			t.Fatalf("缺少草图产物 %s：%v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "backend", "internal", "business", "model", "widget.go")); !os.IsNotExist(err) {
		t.Fatal("草图阶段不应写入业务代码")
	}

	// 2. 未冻结不能生成。
	if out, err := run(t, "generate", "widget", "--dry-run"); err == nil || !strings.Contains(err.Error(), "尚未冻结") {
		t.Fatalf("未冻结应拒绝生成，实际：%v\n%s", err, out)
	}

	// 3. 审核与冻结。
	if out, err := run(t, "review", "widget"); err != nil {
		t.Fatalf("review 失败：%v\n%s", err, out)
	}
	if out, err := run(t, "freeze", "widget"); err != nil {
		t.Fatalf("freeze 失败：%v\n%s", err, out)
	}
	if got := stateOf(mustLayout(t, "widget")); got != StateFrozen {
		t.Fatalf("冻结后状态应为 frozen，实际 %s", got)
	}

	// 4. dry-run 不写盘。
	generateDryRun, generateCheck = true, false
	if out, err := run(t, "generate", "widget", "--dry-run"); err != nil {
		t.Fatalf("dry-run 失败：%v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(root, "backend", "internal", "business", "model", "widget_enum.go")); !os.IsNotExist(err) {
		t.Fatal("dry-run 不应写入枚举文件")
	}

	// 5. 正式生成：只生成契约专属产物（避免依赖完整前端模板），再检查一致性。
	generateDryRun, generateCheck = false, false
	if out, err := run(t, "generate", "widget"); err != nil {
		t.Fatalf("generate 失败：%v\n%s", err, out)
	}
	enumPath := filepath.Join(root, "backend", "internal", "business", "model", "widget_enum.go")
	data, err := os.ReadFile(enumPath)
	if err != nil {
		t.Fatalf("缺少具名枚举产物：%v", err)
	}
	for _, want := range []string{"type WidgetStatus", "WidgetStatusEnabled", "ParseWidgetStatus", "未知"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("枚举产物缺少 %q", want)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "blueprints", "widget", "generation.json")); err != nil {
		t.Fatalf("缺少生成记录：%v", err)
	}

	// 6. check 应报告契约专属产物一致。
	generateDryRun, generateCheck = false, true
	if out, err := run(t, "generate", "widget", "--check"); err != nil {
		t.Fatalf("check 应通过：%v\n%s", err, out)
	}
	generateCheck = false
}

func mustLayout(t *testing.T, name string) Layout {
	t.Helper()
	l, err := layout(name)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestFreezeRejectsStaleReview(t *testing.T) {
	root := setupProject(t)
	c := samplePlainContract()
	writeContract(t, root, c)
	if _, err := run(t, "draft", "widget"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "review", "widget"); err != nil {
		t.Fatal(err)
	}
	// 审核后修改契约，旧结论必须失效。
	c.Fields[0].Label = "部件名称（改）"
	writeContract(t, root, c)
	if out, err := run(t, "freeze", "widget"); err == nil || !strings.Contains(err.Error(), "重新执行") {
		t.Fatalf("契约变更后应拒绝冻结，实际：%v\n%s", err, out)
	}
}

func TestGenerateRejectsBreakingChange(t *testing.T) {
	root := setupProject(t)
	c := samplePlainContract()
	writeContract(t, root, c)
	for _, args := range [][]string{{"draft", "widget"}, {"review", "widget"}, {"freeze", "widget"}} {
		if out, err := run(t, args...); err != nil {
			t.Fatalf("%v 失败：%v\n%s", args, err, out)
		}
	}
	// 改号属于破坏性变更，禁止生成。
	c.Enums[0].Members[1].Value = json.Number("9")
	writeContract(t, root, c)
	generateDryRun, generateCheck = true, false
	defer func() { generateDryRun = false }()
	if out, err := run(t, "generate", "widget", "--dry-run"); err == nil || !strings.Contains(err.Error(), "破坏性变更") {
		t.Fatalf("破坏性变更应拒绝生成，实际：%v\n%s", err, out)
	}
}

func TestDraftInvalidatesOldBaseline(t *testing.T) {
	root := setupProject(t)
	c := samplePlainContract()
	writeContract(t, root, c)
	for _, args := range [][]string{{"draft", "widget"}, {"review", "widget"}, {"freeze", "widget"}} {
		if _, err := run(t, args...); err != nil {
			t.Fatalf("%v 失败：%v", args, err)
		}
	}
	if _, err := run(t, "draft", "widget"); err != nil {
		t.Fatal(err)
	}
	if got := stateOf(mustLayout(t, "widget")); got != StateDraft {
		t.Fatalf("重新出草图应回到 draft 状态，实际 %s", got)
	}
}

func TestGeneratedRegionMerge(t *testing.T) {
	begin, end := regionMarkers("x.go")
	generated := []byte(begin + "\n// v2\n" + end + "\n")
	existing := []byte("// 手写头部\n" + begin + "\n// v1\n" + end + "\n// 手写尾部\nfunc HandWritten() {}\n")
	merged, ok := mergeGeneratedRegions(existing, generated, begin, end)
	if !ok {
		t.Fatal("应能合并生成区")
	}
	if !bytes.Contains(merged, []byte("// 手写头部")) || !bytes.Contains(merged, []byte("func HandWritten()")) {
		t.Fatalf("手写区必须保留：\n%s", merged)
	}
	if !bytes.Contains(merged, []byte("// v2")) || bytes.Contains(merged, []byte("// v1")) {
		t.Fatalf("生成区必须替换为新内容：\n%s", merged)
	}
	sameRegionOtherHand := []byte("// 不同的手写头部\n" + begin + "\n// v1\n" + end + "\n// 另一个手写尾部\n")
	if !generatedRegionEqual(existing, sameRegionOtherHand, begin, end) {
		t.Fatal("手写区差异不应被判为生成区漂移")
	}
	if generatedRegionEqual(existing, generated, begin, end) {
		t.Fatal("生成区内容变化应被判为漂移")
	}
}

func TestGeneratedRegionRejectsMissingMarkers(t *testing.T) {
	begin, end := regionMarkers("x.go")
	if _, ok := mergeGeneratedRegions([]byte("// 手写文件"), []byte(begin+"\n"+end), begin, end); ok {
		t.Fatal("已有文件缺少标记时必须拒绝合并")
	}
	if generatedRegionEqual([]byte("// 手写文件"), []byte(begin+"\n"+end), begin, end) {
		t.Fatal("缺少标记时不应判定生成区一致")
	}
}

func TestStatusReportsDrift(t *testing.T) {
	root := setupProject(t)
	c := samplePlainContract()
	writeContract(t, root, c)
	for _, args := range [][]string{{"draft", "widget"}, {"review", "widget"}, {"freeze", "widget"}} {
		if _, err := run(t, args...); err != nil {
			t.Fatalf("%v 失败：%v", args, err)
		}
	}
	c.Enums[0].Members[1].Label = "已停用"
	writeContract(t, root, c)
	out, err := run(t, "status", "widget")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "名称变化") {
		t.Fatalf("状态应报告名称变化，实际：%s", out)
	}
}
