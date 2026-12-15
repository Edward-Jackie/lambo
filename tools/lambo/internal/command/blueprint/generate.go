package blueprint

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/command/create"
	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
	"github.com/spf13/cobra"
)

var generateDryRun, generateCheck bool

func init() {
	for _, cmd := range CmdBlueprint.Commands() {
		if cmd.Name() == "generate" {
			cmd.Flags().BoolVar(&generateDryRun, "dry-run", false, "只预览产物，不写入磁盘")
			cmd.Flags().BoolVar(&generateCheck, "check", false, "只检查产物是否与冻结契约一致")
		}
	}
}

// actionView 是动作定义加上预渲染的字面量，供 Go 模板直接输出。
type actionView struct {
	contract.ActionDef
	FromLiteral string
}

type generatedOutput struct {
	Path string
	Data []byte
}

func runGenerate(cmd *cobra.Command, args []string) error {
	if generateDryRun || generateCheck {
		return generate(cmd, args, generateDryRun, generateCheck)
	}
	return lockCommand(func(cmd *cobra.Command, args []string) error {
		return generate(cmd, args, false, false)
	})(cmd, args)
}

func generate(cmd *cobra.Command, args []string, dryRun, check bool) error {
	if dryRun && check {
		return fmt.Errorf("--dry-run 和 --check 不能同时使用")
	}
	l, err := layout(args[0])
	if err != nil {
		return err
	}
	if stateOf(l) != StateFrozen {
		return fmt.Errorf("契约尚未冻结；请先执行 draft → review → freeze，草图阶段不会生成业务代码")
	}
	var frozen Frozen
	if err := readJSON(l.Frozen, &frozen); err != nil {
		return fmt.Errorf("读取冻结快照：%w", err)
	}
	c, err := loadContract(l)
	if err != nil {
		return err
	}
	old, err := frozen.decodeContract()
	if err != nil {
		return fmt.Errorf("解析冻结契约快照：%w", err)
	}
	diff := contract.Compare(old, c)
	if len(diff.Breaking) > 0 {
		return fmt.Errorf("冻结后契约出现破坏性变更，拒绝生成：%s", strings.Join(diff.Breaking, "；"))
	}
	if frozen.Name != c.Name || old.Name != c.Name || frozen.Version != old.Version ||
		frozen.ContractHash != old.Hash() || !frozen.AuditPassed {
		return fmt.Errorf("冻结快照的模块、版本、审核结论或摘要无效，请重新冻结")
	}
	if c.Hash() != frozen.ContractHash {
		return fmt.Errorf("契约摘要与冻结快照不一致，请重新执行 draft → review → freeze")
	}
	// 审核结论必须仍然有效，避免契约修订后沿用旧的通过记录。
	released, changes, err := releaseDiff(l, c)
	if err != nil {
		return err
	}
	audit := reviewRelease(c, released, changes)
	if !audit.Passed {
		if released != nil {
			writeReleaseDiff(cmd.OutOrStdout(), released, changes)
		}
		return fmt.Errorf("当前契约未通过第一次审核，请重新执行 review")
	}

	outputs, err := renderContractOutputs(l.Root, c)
	if err != nil {
		return err
	}
	// 含状态动作的领域存在后端赋值、动作专属字段与条件更新，套用普通 CRUD 模板会产出
	// 允许任意状态写入的错误代码。这类契约只生成领域骨架与手写任务清单。
	processContract := len(c.Actions) > 0 || len(c.TransactionRules) > 0
	if processContract {
		skeleton, err := renderProcessSkeleton(c)
		if err != nil {
			return err
		}
		outputs = append(outputs, generatedOutput{
			Path: fmt.Sprintf("backend/internal/%s/model/%s_contract.go", c.Domain, snakeName(c.Name)),
			Data: skeleton,
		})
	}
	kind := "all"
	if processContract {
		kind = ""
		if c.Page != nil {
			kind = "page"
		}
	}
	var spec create.Spec
	if kind != "" {
		spec, err = contractSpec(c)
		if err != nil {
			return err
		}
	}
	out := cmd.OutOrStdout()
	if !check && !dryRun && kind != "" {
		// 先检查菜单、组件与 CRUD 目标，常规冲突应在写入蓝图产物前返回。
		if err := create.GenerateFromSpec(l.Root, kind, spec, true, false, io.Discard); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "冻结基线：%s v%s（摘要 %s）\n", c.Name, c.Version, c.Hash())
	fmt.Fprintf(out, "漂移检查：%s\n", driftSummary(diff))
	if released != nil {
		writeReleaseDiff(out, released, changes)
	}
	fmt.Fprintf(out, "\n契约专属产物：\n")
	for _, item := range outputs {
		fmt.Fprintf(out, "  %s\n", item.Path)
	}
	if processContract {
		fmt.Fprintf(out, "\n流程领域：检测到 %d 个状态动作、%d 条跨记录事务规则，写入逻辑需要手写。\n", len(c.Actions), len(c.TransactionRules))
		fmt.Fprintln(out, "  原因：状态字段与后端赋值字段不能进入通用可编辑提交体，动作需手写状态/权限/范围校验与条件更新。")
	} else {
		fmt.Fprintf(out, "\nCRUD 起始代码（复用现有生成器）：\n")
	}

	if dryRun {
		for _, item := range outputs {
			fmt.Fprintf(out, "\n--- %s ---\n%s\n", item.Path, item.Data)
		}
		if kind != "" {
			if err := create.GenerateFromSpec(l.Root, kind, spec, true, false, out); err != nil {
				return err
			}
		}
		fmt.Fprintln(out, "\n[dry-run] 未写入任何文件。确认要生成后去掉 --dry-run。")
		return nil
	}
	if check {
		if c.Page != nil {
			if err := create.GenerateFromSpec(l.Root, "page", spec, false, true, out); err != nil {
				return err
			}
		}
		var problems []error
		for _, item := range outputs {
			existing, err := os.ReadFile(filepath.Join(l.Root, item.Path))
			if err != nil {
				problems = append(problems, fmt.Errorf("缺少生成文件 %s", item.Path))
				continue
			}
			begin, end := regionMarkers(item.Path)
			if !generatedRegionEqual(existing, item.Data, begin, end) {
				problems = append(problems, fmt.Errorf("%s 的生成区与冻结契约不一致", item.Path))
			}
		}
		if len(problems) > 0 {
			return errorsJoin(problems)
		}
		if processContract {
			fmt.Fprintln(out, "契约专属产物一致；动作、事务与并发验收需要独立实现和执行。")
		} else {
			fmt.Fprintln(out, "契约专属产物一致。")
		}
		return nil
	}

	// 生成区/手写区：带标记的文件只替换生成区，保留手写代码；无标记文件整批拒绝冲突。
	if err := publishContractOutputs(l.Root, outputs, out); err != nil {
		return err
	}
	if kind != "" {
		if err := create.GenerateFromSpec(l.Root, kind, spec, false, false, out); err != nil {
			return err
		}
	}
	// 回填 Codemap 实现锚点：把设计视图中的「待回填」替换为真实生成产物路径。
	if err := backfillCodemap(l, c, frozen.Schema); err != nil {
		return err
	}
	targets := outputPaths(outputs)
	if processContract {
		if c.Page != nil {
			targets = append(targets, "frontend/apps/web-ele/src/router/routes/modules/business/"+c.Name+".ts", "backend/internal/"+c.Domain+"/seed/"+snakeName(c.Name)+".sql")
		}
	} else {
		targets = append(targets, frozen.Schema.Targets...)
	}
	record := Generation{
		Name: c.Name, Version: c.Version, ContractHash: c.Hash(), ToolVersion: toolVersion,
		Command: "lambo blueprint generate " + c.Name, GeneratedAt: now(),
		Targets: targets,
	}
	if err := writeJSON(l.Generation, record); err != nil {
		return err
	}
	fmt.Fprintf(out, "\n生成记录：%s\n", l.Generation)
	if _, handwrittenDone := handwrittenAnchors(l.Root, c); handwrittenDone {
		fmt.Fprintf(out, "设计态 Codemap：%s（已定位手写文件与测试源码，运行结果需另行记录）\n", l.Codemap)
		fmt.Fprintln(out, "提示：再次生成只更新生成区，手写业务动作与页面保持不变；真实数据库联调与浏览器验收仍需另行执行。")
	} else {
		fmt.Fprintf(out, "设计态 Codemap：%s（实现锚点待业务接线后回填）\n", l.Codemap)
		fmt.Fprintln(out, "提示：生成结果是起始代码，动作状态校验、数据范围与手写业务逻辑仍需按草图第 8 节补齐。")
	}
	return nil
}

func errorsJoin(problems []error) error {
	messages := make([]string, 0, len(problems))
	for _, p := range problems {
		messages = append(messages, p.Error())
	}
	return fmt.Errorf("%s", strings.Join(messages, "；"))
}

func outputPaths(outputs []generatedOutput) []string {
	result := make([]string, 0, len(outputs))
	for _, item := range outputs {
		result = append(result, item.Path)
	}
	return result
}

// contractChange 为一次发布保留原内容及同目录下的暂存文件。
type contractChange struct {
	path     string
	data     []byte
	original []byte
	workDir  string
}

// stage 完整写入新内容，并保留旧文件的硬链接，用于恢复原内容、权限与手写区。
func (c *contractChange) stage() error {
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	workDir, err := os.MkdirTemp(dir, ".lambo-generate-")
	if err != nil {
		return err
	}
	c.workDir = workDir
	staged := filepath.Join(workDir, "new")
	if err := os.WriteFile(staged, c.data, 0644); err != nil {
		return err
	}
	if c.original == nil {
		return nil
	}
	backup := filepath.Join(workDir, "original")
	if err := os.Link(c.path, backup); err != nil {
		return err
	}
	info, err := os.Lstat(backup)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("更新生成区需要普通文件")
	}
	return os.Chmod(staged, info.Mode().Perm())
}

func (c *contractChange) publish() error {
	staged := filepath.Join(c.workDir, "new")
	if c.original == nil {
		// 检查后出现的同名文件应保留，独占发布已准备好的新文件。
		return os.Link(staged, c.path)
	}
	if err := c.checkContent(c.original); err != nil {
		return err
	}
	return os.Rename(staged, c.path)
}

func (c *contractChange) checkContent(want []byte) error {
	current, err := os.ReadFile(c.path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, want) {
		return fmt.Errorf("文件在生成期间被修改")
	}
	return nil
}

func (c *contractChange) rollback() error {
	if err := c.checkContent(c.data); err != nil {
		return err
	}
	if c.original == nil {
		return os.Remove(c.path)
	}
	return os.Rename(filepath.Join(c.workDir, "original"), c.path)
}

// publishContractOutputs 先检查冲突并暂存整批文件，再逐个原子发布；失败时反向恢复。
func publishContractOutputs(root string, outputs []generatedOutput, out io.Writer) error {
	var changes []contractChange
	var problems []error
	for _, item := range outputs {
		path := filepath.Join(root, filepath.FromSlash(item.Path))
		existing, err := os.ReadFile(path)
		switch {
		case os.IsNotExist(err):
			changes = append(changes, contractChange{path: path, data: item.Data})
		case err != nil:
			return fmt.Errorf("读取 %s：%w", item.Path, err)
		case bytes.Equal(existing, item.Data):
			fmt.Fprintf(out, "一致 %s\n", item.Path)
		default:
			begin, end := regionMarkers(item.Path)
			merged, mergedOK := mergeGeneratedRegions(existing, item.Data, begin, end)
			if !mergedOK {
				problems = append(problems, fmt.Errorf("%s 已有不同内容且缺少生成区标记，请手动合并", item.Path))
				continue
			}
			if bytes.Equal(existing, merged) {
				fmt.Fprintf(out, "一致 %s\n", item.Path)
			} else {
				changes = append(changes, contractChange{path: path, data: merged, original: existing})
			}
		}
	}
	if len(problems) > 0 {
		return errorsJoin(problems)
	}

	defer func() {
		for _, change := range changes {
			if change.workDir != "" {
				_ = os.RemoveAll(change.workDir)
			}
		}
	}()
	for i := range changes {
		if err := changes[i].stage(); err != nil {
			return fmt.Errorf("准备 %s：%w", changes[i].path, err)
		}
	}
	for i := range changes {
		if err := changes[i].publish(); err != nil {
			problems = append(problems, fmt.Errorf("发布 %s：%w", changes[i].path, err))
			for j := i - 1; j >= 0; j-- {
				change := &changes[j]
				if restoreErr := change.rollback(); restoreErr != nil {
					problems = append(problems, fmt.Errorf("恢复 %s 失败，暂存文件保留于 %s：%w", change.path, change.workDir, restoreErr))
					change.workDir = ""
				}
			}
			return errorsJoin(problems)
		}
	}
	for _, change := range changes {
		rel, _ := filepath.Rel(root, change.path)
		if change.original == nil {
			fmt.Fprintf(out, "新增 %s\n", filepath.ToSlash(rel))
		} else {
			fmt.Fprintf(out, "更新生成区 %s（手写区保留）\n", filepath.ToSlash(rel))
		}
	}
	return nil
}

// regionMarkers 按文件类型返回生成区标记；SQL 使用行注释，Go/TS 使用双斜线。
func regionMarkers(path string) (string, string) {
	if strings.HasSuffix(path, ".sql") {
		return "-- #region lambo:generated", "-- #endregion lambo:generated"
	}
	return "// #region lambo:generated", "// #endregion lambo:generated"
}

// generatedRegionEqual 只比对生成区内容，手写区差异不算漂移。
func generatedRegionEqual(existing, generated []byte, begin, end string) bool {
	if bytes.Equal(existing, generated) {
		return true
	}
	extract := func(data []byte) ([]byte, bool) {
		start := bytes.Index(data, []byte(begin))
		stop := bytes.Index(data, []byte(end))
		if start < 0 || stop <= start {
			return nil, false
		}
		return data[start : stop+len(end)], true
	}
	oldRegion, oldOK := extract(existing)
	newRegion, newOK := extract(generated)
	return oldOK && newOK && bytes.Equal(oldRegion, newRegion)
}

// mergeGeneratedRegions 用新生成内容替换已有文件的生成区，保留区外手写代码。
// 双方都必须含且仅含一对标记，否则拒绝合并以避免静默吞掉手写逻辑。
func mergeGeneratedRegions(existing, generated []byte, markers ...string) ([]byte, bool) {
	begin, end := "// #region lambo:generated", "// #endregion lambo:generated"
	if len(markers) == 2 {
		begin, end = markers[0], markers[1]
	}
	oldStart := bytes.Index(existing, []byte(begin))
	oldEnd := bytes.Index(existing, []byte(end))
	newStart := bytes.Index(generated, []byte(begin))
	newEnd := bytes.Index(generated, []byte(end))
	if oldStart < 0 || oldEnd <= oldStart || newStart < 0 || newEnd <= newStart {
		return nil, false
	}
	if bytes.Contains(existing[oldEnd+len(end):], []byte(begin)) ||
		bytes.Contains(generated[newEnd+len(end):], []byte(begin)) {
		return nil, false
	}
	result := make([]byte, 0, len(existing)+len(generated))
	result = append(result, existing[:oldStart]...)
	result = append(result, generated[newStart:newEnd+len(end)]...)
	result = append(result, existing[oldEnd+len(end):]...)
	return result, true
}

// contractSpec 把冻结契约投影为生成器字段定义，枚举引用转成静态选项与只读约束。
func contractSpec(c *contract.Contract) (create.Spec, error) {
	enums := c.EnumMap()
	spec := create.Spec{
		Name: c.Name, Domain: c.Domain, Title: c.Title, API: c.API,
		Permission: c.Permission, IDType: c.IDType, Page: c.Page, ParentRouteName: c.ParentRouteName,
	}
	if len(c.Actions) == 0 && len(c.TransactionRules) == 0 && c.DataScope != (contract.DataScopeDef{}) {
		spec.DataScope = &c.DataScope
	}
	for _, f := range c.Fields {
		field := create.Field{
			Widget: f.Widget, QueryType: f.QueryType, Sensitive: f.Sensitive,
			Name: f.Name, Label: f.Label, Type: f.EffectiveType(enums),
			Required: f.Required, Search: f.Search, ReadOnly: f.ReadOnly, MaxLength: f.MaxLength,
			Default: f.Default,
		}
		if c.Design != nil {
			field.Description = f.Description
		}
		if f.Type == "enum" {
			e := enums[f.Enum]
			members := append([]contract.EnumMember(nil), e.Members...)
			sort.SliceStable(members, func(i, j int) bool { return members[i].Sort < members[j].Sort })
			for _, m := range members {
				field.Options = append(field.Options, create.Option{Label: m.Label, Value: m.Value, Parent: m.Parent, Disabled: m.Disabled})
			}
			// 关键状态由动作接口变更；普通字典枚举仍可编辑，合法值由契约选项校验。
			if f.ModifyPolicy == "action" || f.ModifyPolicy == "backend" || f.ModifyPolicy == "readonly" {
				field.ReadOnly = true
			}
		}
		spec.Fields = append(spec.Fields, field)
	}
	return spec, nil
}

// renderContractOutputs 生成 Go 具名枚举、前端字典类型与字典初始化数据。
func renderContractOutputs(root string, c *contract.Contract) ([]generatedOutput, error) {
	snake := snakeName(c.Name)
	domain := c.Domain
	outputs := []generatedOutput{}
	if len(c.Enums) > 0 {
		code, err := renderGoEnums(c)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, generatedOutput{
			Path: fmt.Sprintf("backend/internal/%s/model/%s_enum.go", domain, snake),
			Data: code,
		})
		front, err := renderFrontendDict(c)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, generatedOutput{
			Path: fmt.Sprintf("frontend/apps/web-ele/src/views/business/%s/dict.ts", c.Name),
			Data: front,
		})
		sqlData, err := renderDictSeed(c)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, generatedOutput{
			Path: fmt.Sprintf("backend/internal/%s/seed/%s_dict.sql", domain, snake),
			Data: sqlData,
		})
	}
	return outputs, nil
}

const goEnumTemplate = `// #region lambo:generated
// 由 Lambo 契约生成，可由业务代码直接引用；生成区内再次生成会更新，区外手写代码保留。
// 契约：docs/contracts/{{ .Name }}.json（v{{ .Version }}）
package model

import (
 "fmt"
 "sort"
)

// ErrUnknown{{ .Struct }}EnumValue 表示契约未声明的历史或异常存储值。
var ErrUnknown{{ .Struct }}EnumValue = fmt.Errorf("未知的枚举存储值")

{{ range .Enums }}
// {{ .Name }} {{ .Description }}
// 存储值稳定，展示名称与色调不改变业务语义。
type {{ .Name }} {{ .GoBaseType }}

const (
{{ range .Members }} // {{ .Key }}：{{ .Label }}{{ if .Description }} —— {{ .Description }}{{ end }}
 {{ .ConstName }} {{ .EnumTypeName }} = {{ .Literal }}
{{ end }})

// {{ .Name }}Member 是成员的展示投影，不参与业务判断。
type {{ .Name }}Member struct {
 Key string
 Value {{ .GoBaseType }}
 Label string
 Description string
 Tone string
 Disabled bool
 Sort int
}

// {{ .Name }}Members 按排序返回全部成员，包含已停用成员以便历史值回显。
func {{ .Name }}Members() []{{ .Name }}Member {
 return []{{ .Name }}Member{
{{ range .Members }}  {Key: {{ printf "%q" .Key }}, Value: {{ .Literal }}, Label: {{ printf "%q" .Label }}, Description: {{ printf "%q" .Description }}, Tone: {{ printf "%q" .Tone }}, Disabled: {{ .Disabled }}, Sort: {{ .Sort }}},
{{ end }} }
}

// Parse{{ .Name }} 将存储值解析为具名枚举；未知值返回可诊断错误，不静默降级。
func Parse{{ .Name }}(value {{ .GoBaseType }}) ({{ .Name }}, error) {
 for _, member := range {{ .Name }}Members() {
  if member.Value == value {
   return {{ .Name }}(value), nil
  }
 }
 return {{ .Name }}(value), fmt.Errorf("%w: 未知的{{ .Name }}存储值 %v", ErrUnknown{{ $.Struct }}EnumValue, value)
}

// Member 返回成员的展示信息；停用成员仍可回显，未知值标注为「未知」。
func (v {{ .Name }}) Member() {{ .Name }}Member {
 for _, member := range {{ .Name }}Members() {
  if member.Value == {{ .GoBaseType }}(v) {
   return member
  }
 }
 return {{ .Name }}Member{Key: "Unknown", Value: {{ .GoBaseType }}(v), Label: "未知", Tone: "danger", Disabled: true}
}

// Label 返回中文名称，未知值返回带诊断信息的文案。
func (v {{ .Name }}) Label() string {
 member := v.Member()
 if member.Key == "Unknown" || member.Disabled {
  return member.Label + "（" + fmt.Sprint({{ .GoBaseType }}(v)) + "）"
 }
 return member.Label
}

// IsKnown 判断存储值是否在契约成员中。
func (v {{ .Name }}) IsKnown() bool { _, err := Parse{{ .Name }}({{ .GoBaseType }}(v)); return err == nil }

// Active{{ .Name }}Options 返回未停用成员，供新增表单与查询筛选使用。
func Active{{ .Name }}Options() []{{ .Name }}Member {
 result := make([]{{ .Name }}Member, 0)
 for _, member := range {{ .Name }}Members() {
  if !member.Disabled {
   result = append(result, member)
  }
 }
 sort.SliceStable(result, func(i, j int) bool { return result[i].Sort < result[j].Sort })
 return result
}
{{ end }}
{{ if .Actions }}{{ if .WorkflowFields }}
// {{ .Struct }}StateOutcome 保留条件与目标，条件由业务层在事务内判定。
type {{ .Struct }}StateOutcome struct { When string; To string }
{{ end }}
// {{ .Struct }}ActionSpec 描述动作的状态约束，后端动作执行前必须重新校验。
type {{ .Struct }}ActionSpec struct {
 Name string
 From []string
 To string{{ if .WorkflowFields }}
 Outcomes []{{ .Struct }}StateOutcome
 Reopens bool{{ end }}
 Permission string
 Guard string
 Scope string
}

// {{ .Struct }}ActionSpecs 是领域动作契约，供 service 层引用，不替代后端状态校验。
var {{ .Struct }}ActionSpecs = []{{ .Struct }}ActionSpec{
{{ range .Actions }} {Name: {{ printf "%q" .Name }}, From: {{ .FromLiteral }}, {{ if .Outcomes }}Outcomes: []{{ $.Struct }}StateOutcome{ {{ range .Outcomes }}{When: {{ printf "%q" .When }}, To: {{ printf "%q" .To }}},{{ end }} },{{ else }}To: {{ printf "%q" .To }},{{ end }}{{ if .Reopens }} Reopens:true,{{ end }} Permission: {{ printf "%q" .Permission }}, Guard: {{ printf "%q" .Guard }}, Scope: {{ printf "%q" .Scope }}},
{{ end }}}
{{ end }}
// #endregion lambo:generated
`

func renderGoEnums(c *contract.Contract) ([]byte, error) {
	type memberView struct {
		Key, Label, Description, Tone, Literal, ConstName, EnumTypeName string
		Disabled                                                        bool
		Sort                                                            int
	}
	type enumView struct {
		Name, Description, GoBaseType, EnumTypeName string
		Members                                     []memberView
	}
	view := struct {
		Name, Version, Struct string
		Enums                 []enumView
		Actions               []actionView
		WorkflowFields        bool
	}{Name: c.Name, Version: c.Version, Struct: structName(c.Name), WorkflowFields: c.HasConditionalActions() || c.Workflow != nil}
	for _, e := range c.Enums {
		base := "string"
		if e.StorageType == "number" {
			base = "float64"
		}
		prefix := structName(c.Name)
		// 枚举名已包含领域前缀时不再重复，避免 LeaveRequestLeaveRequestStatusDraft 这类冗长常量。
		constantPrefix := prefix
		if strings.HasPrefix(e.Name, prefix) {
			constantPrefix = ""
		}
		item := enumView{Name: e.Name, Description: e.Description, GoBaseType: base, EnumTypeName: e.Name}
		members := append([]contract.EnumMember(nil), e.Members...)
		sort.SliceStable(members, func(i, j int) bool { return members[i].Sort < members[j].Sort })
		for _, m := range members {
			item.Members = append(item.Members, memberView{
				Key: m.Key, Label: m.Label, Description: m.Description, Tone: m.Tone,
				Literal: jsonLiteral(m.Value), ConstName: constantPrefix + e.Name + m.Key,
				EnumTypeName: e.Name, Disabled: m.Disabled, Sort: m.Sort,
			})
		}
		view.Enums = append(view.Enums, item)
	}
	for _, a := range c.Actions {
		parts := make([]string, 0, len(a.From))
		for _, f := range a.From {
			parts = append(parts, fmt.Sprintf("%q", f))
		}
		view.Actions = append(view.Actions, actionView{
			ActionDef: a, FromLiteral: "[]string{" + strings.Join(parts, ", ") + "}",
		})
	}
	t, err := template.New("enums").Parse(goEnumTemplate)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, view); err != nil {
		return nil, err
	}
	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("生成 Go 枚举语法错误：%w\n%s", err, buf.String())
	}
	return formatted, nil
}

func structName(value string) string {
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == '-' || r == '_' })
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(p[1:])
	}
	return b.String()
}

// renderProcessSkeleton 生成流程领域的状态机骨架：只声明规则与动作契约，
// 不提供可绕过状态的通用编辑实现；具体校验由 service 手写。
func renderProcessSkeleton(c *contract.Contract) ([]byte, error) {
	view := struct {
		Name, Version, Struct, StateEnum string
		Actions                          []actionView
		Fields                           []contract.FieldDef
		Gaps                             []contract.Gap
		Workflow                         *contract.WorkflowDef
		WorkflowFields                   bool
	}{Workflow: c.Workflow, WorkflowFields: c.HasConditionalActions() || c.Workflow != nil, Name: c.Name, Version: c.Version, Struct: structName(c.Name), Fields: c.Fields, Gaps: c.Gaps()}
	if state := c.StateEnum(); state != nil {
		view.StateEnum = state.Name
	}
	for _, a := range c.Actions {
		parts := make([]string, 0, len(a.From))
		for _, f := range a.From {
			parts = append(parts, fmt.Sprintf("%q", f))
		}
		view.Actions = append(view.Actions, actionView{
			ActionDef: a, FromLiteral: "[]string{" + strings.Join(parts, ", ") + "}",
		})
	}
	t, err := template.New("process").Parse(processSkeletonTemplate)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, view); err != nil {
		return nil, err
	}
	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("生成流程骨架语法错误：%w\n%s", err, buf.String())
	}
	return formatted, nil
}

const processSkeletonTemplate = `// #region lambo:generated
// 由 Lambo 契约生成：流程领域骨架，业务动作需手写实现。生成区外可追加手写逻辑。
// 契约：docs/contracts/{{ .Name }}.json（v{{ .Version }}）
package model

import "fmt"

// Err{{ .Struct }}IllegalState 表示动作在当前状态下不合法。
var Err{{ .Struct }}IllegalState = fmt.Errorf("当前状态不允许该动作")

// {{ .Struct }}ActionRule 描述动作的合法源状态、目标状态与权限约束。
// 后端动作必须同时校验：权限码、当前状态、数据范围、归属与版本号。
type {{ .Struct }}ActionRule struct {
 Name string
 From []string
 To string{{ if .WorkflowFields }}
 Outcomes []{{ .Struct }}StateOutcome
 Reopens bool{{ end }}
 Permission string
 Guard string
 Scope string
 Idempotent bool
}

// {{ .Struct }}ActionRules 是领域动作的唯一规则表，禁止在别处复制状态判断。
var {{ .Struct }}ActionRules = []{{ .Struct }}ActionRule{
{{ range .Actions }} {
  Name: {{ printf "%q" .Name }}, From: {{ .FromLiteral }}, {{ if .Outcomes }}Outcomes: []{{ $.Struct }}StateOutcome{ {{ range .Outcomes }}{When:{{ printf "%q" .When }}, To:{{ printf "%q" .To }}},{{ end }} },{{ else }}To: {{ printf "%q" .To }},{{ end }}{{ if .Reopens }} Reopens:true,{{ end }}
  Permission: {{ printf "%q" .Permission }}, Guard: {{ printf "%q" .Guard }},
  Scope: {{ printf "%q" .Scope }}, Idempotent: {{ .Idempotent }},
 },
{{ end }}}

{{ if .Workflow }}// {{ .Struct }}InitialStates 列出创建入口；写入时仍需按实际数据选择分支。
var {{ .Struct }}InitialStates = []{{ .Struct }}StateOutcome{ {{ range .Workflow.Initial }}{When: {{ printf "%q" .When }}, To: {{ printf "%q" .To }}},{{ end }} }
{{ if .Workflow.Terminals }}var {{ .Struct }}TerminalStates = []string{ {{ range .Workflow.Terminals }}{{ printf "%q" . }},{{ end }} }
{{ end }}{{ end }}// Allows 判断源状态是否允许执行目标动作；未知动作返回错误，避免静默放行。
func {{ .Struct }}Allows(action, from string) ({{ .Struct }}ActionRule, error) {
 for _, rule := range {{ .Struct }}ActionRules {
  if rule.Name != action {
   continue
  }
  for _, allowed := range rule.From {
   if allowed == from {
    return rule, nil
   }
  }
  return {{ .Struct }}ActionRule{}, fmt.Errorf("%w: %s 不能从 %s 执行", Err{{ .Struct }}IllegalState, action, from)
 }
 return {{ .Struct }}ActionRule{}, fmt.Errorf("%w: 未知动作 %s", Err{{ .Struct }}IllegalState, action)
}

// {{ .Struct }}FieldPolicy 声明字段的修改策略，供 service 构建提交体时校验。
type {{ .Struct }}FieldPolicy struct {
 Name string
 ReadOnly bool
 ModifyPolicy string
 Required bool
}

var {{ .Struct }}FieldPolicies = []{{ .Struct }}FieldPolicy{
{{ range .Fields }} {Name: {{ printf "%q" .Name }}, ReadOnly: {{ .ReadOnly }}, ModifyPolicy: {{ printf "%q" .ModifyPolicy }}, Required: {{ .Required }}},
{{ end }}}

// EditableFields 返回允许进入普通编辑提交体的字段。
func {{ .Struct }}EditableFields() []string {
 result := make([]string, 0)
 for _, policy := range {{ .Struct }}FieldPolicies {
  if !policy.ReadOnly && policy.ModifyPolicy != "backend" && policy.ModifyPolicy != "action" {
   result = append(result, policy.Name)
  }
 }
 return result
}
// #endregion lambo:generated
`

func jsonLiteral(value interface{}) string {
	data, _ := json.Marshal(value)
	return string(data)
}

const frontendDictTemplate = `// #region lambo:generated
// 由 Lambo 契约生成；选项、查询筛选与详情回显复用同一份定义。生成区外可追加手写逻辑。
// 契约：docs/contracts/{{ .Name }}.json（v{{ .Version }}）

{{ range .Enums }}export type {{ .Name }} = {{ .TSLiteralUnion }};

export interface {{ .Name }}Option {
  value: {{ .TSType }};
  label: string;
  description?: string;
  tone?: string;
  disabled?: boolean;
  sort?: number;
}

export const {{ .Name }}Options: {{ .Name }}Option[] = [
{{ range .Members }}  { value: {{ .Literal }}, label: {{ .LabelLiteral }}, description: {{ .DescriptionLiteral }}, tone: {{ .ToneLiteral }}, disabled: {{ .Disabled }}, sort: {{ .Sort }} },
{{ end }}];

export const active{{ .Name }}Options = {{ .Name }}Options.filter((item) => !item.disabled);

export function {{ .LowerName }}Label(
  value: {{ .TSType }} | null | undefined,
): string {
  if (value === null || value === undefined{{ .EmptyCheck }}) return '—';
  const found = {{ .Name }}Options.find((item) => item.value === value);
  if (!found) return '未知（' + String(value) + '）';
  return found.disabled ? found.label + '（已停用）' : found.label;
}

export function {{ .LowerName }}Tone(
  value: {{ .TSType }} | null | undefined,
): string {
  if (value === null || value === undefined{{ .EmptyCheck }}) return 'info';
  const found = {{ .Name }}Options.find((item) => item.value === value);
  return found?.tone ?? 'danger';
}

export function isKnown{{ .Name }}(value: {{ .TSType }}): boolean {
  return {{ .Name }}Options.some((item) => item.value === value);
}

{{ end }}{{ if .Actions }}export interface ActionSpec {
  name: string;
  from: string[];
  {{ if .WorkflowFields }}to?: string;
  outcomes?: { when: string; to: string }[];
  reopens?: boolean;{{ else }}to: string;{{ end }}
  permission: string;
  guard: string;
  scope: string;
}

export const actionSpecs: ActionSpec[] = [
{{ range .Actions }}  { name: {{ .NameLiteral }}, from: {{ .FromLiteral }}, {{ if .OutcomesLiteral }}outcomes: {{ .OutcomesLiteral }},{{ else }}to: {{ .ToLiteral }},{{ end }}{{ if .Reopens }} reopens: true,{{ end }} permission: {{ .PermissionLiteral }}, guard: {{ .GuardLiteral }}, scope: {{ .ScopeLiteral }} },
{{ end }}];
{{ end }}// #endregion lambo:generated
`

func renderFrontendDict(c *contract.Contract) ([]byte, error) {
	type memberView struct {
		Literal, LabelLiteral, DescriptionLiteral, ToneLiteral string
		Disabled                                               bool
		Sort                                                   int
	}
	type enumView struct {
		Name, LowerName, TSType, TSLiteralUnion string
		// EmptyCheck 只在字符串枚举输出空串判断；数值枚举与 '' 比较会触发 TS2367。
		EmptyCheck string
		Members    []memberView
	}
	type tsAction struct {
		NameLiteral, FromLiteral, ToLiteral, PermissionLiteral, GuardLiteral, ScopeLiteral, OutcomesLiteral string
		Reopens                                                                                             bool
	}
	view := struct {
		Name, Version  string
		Enums          []enumView
		Actions        []tsAction
		WorkflowFields bool
	}{Name: c.Name, Version: c.Version, WorkflowFields: c.HasConditionalActions() || c.Workflow != nil}
	for _, e := range c.Enums {
		tsType := "string"
		if e.StorageType == "number" {
			tsType = "number"
		}
		item := enumView{Name: e.Name, LowerName: lowerFirst(e.Name), TSType: tsType}
		if tsType == "string" {
			item.EmptyCheck = " || value === ''"
		}
		members := append([]contract.EnumMember(nil), e.Members...)
		sort.SliceStable(members, func(i, j int) bool { return members[i].Sort < members[j].Sort })
		unions := make([]string, 0, len(members))
		for _, m := range members {
			literal, _ := json.Marshal(m.Value)
			label, _ := json.Marshal(m.Label)
			desc, _ := json.Marshal(m.Description)
			tone, _ := json.Marshal(m.Tone)
			item.Members = append(item.Members, memberView{
				Literal: string(literal), LabelLiteral: string(label), DescriptionLiteral: string(desc),
				ToneLiteral: string(tone), Disabled: m.Disabled, Sort: m.Sort,
			})
			unions = append(unions, string(literal))
		}
		item.TSLiteralUnion = strings.Join(unions, " | ")
		view.Enums = append(view.Enums, item)
	}
	for _, a := range c.Actions {
		name, _ := json.Marshal(a.Name)
		to, _ := json.Marshal(a.To)
		perm, _ := json.Marshal(a.Permission)
		guard, _ := json.Marshal(a.Guard)
		scope, _ := json.Marshal(a.Scope)
		fromParts := make([]string, 0, len(a.From))
		for _, f := range a.From {
			v, _ := json.Marshal(f)
			fromParts = append(fromParts, string(v))
		}
		item := tsAction{NameLiteral: string(name), FromLiteral: "[" + strings.Join(fromParts, ", ") + "]", ToLiteral: string(to), PermissionLiteral: string(perm), GuardLiteral: string(guard), ScopeLiteral: string(scope), Reopens: a.Reopens}
		if len(a.Outcomes) > 0 {
			raw, err := json.Marshal(a.Outcomes)
			if err != nil {
				return nil, err
			}
			item.OutcomesLiteral = string(raw)
		}
		view.Actions = append(view.Actions, item)
	}
	t, err := template.New("dict").Parse(frontendDictTemplate)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, view); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

const dictSeedTemplate = `-- #region lambo:generated
-- Lambo 字典初始化数据 v2
-- 契约：docs/contracts/{{ .Name }}.json
-- 初始化事务内按稳定标识补齐记录；再次执行只同步展示属性。
{{ range .Enums }}{{ $code := sql .Code }}{{ $storage := sql .StorageType }}
-- {{ .Name }}
UPDATE system_dict_type SET name = {{sql .Description}}, remark = {{sql $.Remark}} WHERE code = {{ $code }};
INSERT INTO system_dict_type (code, name, enabled, remark)
SELECT {{ $code }}, {{sql .Description}}, true, {{sql $.Remark}}
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_type AS existing ON existing.code = {{ $code }}
WHERE existing.id IS NULL;
{{ range .Members }}{{ $key := sql .Key }}
UPDATE system_dict_item SET label = {{sql .Label}}, tone = {{sql .Tone}}, sort = {{ .Sort }}, enabled = {{not .Disabled}}, remark = {{sql .Description}}
WHERE type_code = {{ $code }} AND item_key = {{ $key }};
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT {{ $code }}, {{ $key }}, {{sql .Value}}, {{sql .Label}}, {{ $storage }}, {{sql .Tone}}, {{ .Sort }}, {{not .Disabled}}, {{sql .Description}}
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = {{ $code }} AND existing.item_key = {{ $key }}
WHERE existing.id IS NULL;
{{ end }}{{ end }}-- #endregion lambo:generated
`

func renderDictSeed(c *contract.Contract) ([]byte, error) {
	type enumView struct {
		contract.EnumDef
		Code string
	}
	view := struct {
		Name, Remark string
		Enums        []enumView
	}{Name: c.Name, Remark: "由 Domain 契约 " + c.Name + " v" + c.Version + " 生成"}
	for _, e := range c.Enums {
		e.Members = append([]contract.EnumMember(nil), e.Members...)
		sort.SliceStable(e.Members, func(i, j int) bool { return e.Members[i].Sort < e.Members[j].Sort })
		view.Enums = append(view.Enums, enumView{EnumDef: e, Code: strings.ToLower(c.Name + "_" + e.Name)})
	}
	t, err := template.New("dict-seed").Funcs(template.FuncMap{"sql": dictSeedLiteral}).Parse(dictSeedTemplate)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, view); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func dictSeedLiteral(value any) (string, error) {
	s, ok := value.(string)
	if !ok {
		// 数字按契约 JSON 的格式转为字典表的文本存储值。
		encoded, err := json.Marshal(value)
		if err != nil {
			return "", err
		}
		s = string(encoded)
	}
	if strings.IndexByte(s, 0) >= 0 {
		return "", fmt.Errorf("字典文本含有数据库无法保存的空字符")
	}
	s = strings.ReplaceAll(s, "'", "''")
	if !strings.Contains(s, `\`) {
		return "'" + s + "'", nil
	}
	// MySQL 的反斜线转义由连接模式决定。截取两个反斜线解析后的首字符，各库都得到一个。
	marker := "[BS]"
	for strings.Contains(s, marker) {
		marker = strings.TrimSuffix(marker, "]") + "_]"
	}
	return "replace('" + strings.ReplaceAll(s, `\`, marker) + "', '" + marker + `', substr('\\', 1, 1))`, nil
}

func snakeName(value string) string {
	result := make([]byte, 0, len(value)+4)
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch == '-' {
			result = append(result, '_')
		} else {
			result = append(result, ch)
		}
	}
	return string(result)
}

func lowerFirst(value string) string {
	if value == "" {
		return ""
	}
	return strings.ToLower(value[:1]) + value[1:]
}
