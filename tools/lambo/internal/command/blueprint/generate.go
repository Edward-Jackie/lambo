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
	if generateDryRun && generateCheck {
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
	if c.Hash() != frozen.ContractHash {
		return fmt.Errorf("契约摘要与冻结快照不一致，请重新执行 draft → review → freeze")
	}
	// 审核结论必须仍然有效，避免契约修订后沿用旧的通过记录。
	audit := c.Review()
	if !audit.Passed {
		return fmt.Errorf("当前契约未通过第一次审核，请重新执行 review")
	}

	outputs, err := renderContractOutputs(l.Root, c)
	if err != nil {
		return err
	}
	// 含状态动作的领域存在后端赋值、动作专属字段与条件更新，套用普通 CRUD 模板会产出
	// 允许任意状态写入的错误代码。这类契约只生成领域骨架与手写任务清单。
	processContract := len(c.Actions) > 0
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
	var spec create.Spec
	if !processContract {
		spec, err = contractSpec(c)
		if err != nil {
			return err
		}
	}
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "冻结基线：%s v%s（摘要 %s）\n", c.Name, c.Version, c.Hash())
	fmt.Fprintf(out, "漂移检查：%s\n", driftSummary(diff))
	fmt.Fprintf(out, "\n契约专属产物：\n")
	for _, item := range outputs {
		fmt.Fprintf(out, "  %s\n", item.Path)
	}
	if processContract {
		fmt.Fprintf(out, "\n流程领域：检测到 %d 个状态动作，不生成普通 CRUD 起始代码。\n", len(c.Actions))
		fmt.Fprintln(out, "  原因：状态字段与后端赋值字段不能进入通用可编辑提交体，动作需手写状态/权限/范围校验与条件更新。")
	} else {
		fmt.Fprintf(out, "\nCRUD 起始代码（复用现有生成器）：\n")
	}

	if generateDryRun {
		for _, item := range outputs {
			fmt.Fprintf(out, "\n--- %s ---\n%s\n", item.Path, item.Data)
		}
		if !processContract {
			// CRUD 起始代码也走预览路径，只列产物不写盘。
			if err := create.GenerateFromSpec(l.Root, "all", spec, true, false, out); err != nil {
				return fmt.Errorf("预览 CRUD 起始代码：%w", err)
			}
		}
		fmt.Fprintln(out, "\n[dry-run] 未写入任何文件。确认要生成后去掉 --dry-run。")
		return nil
	}
	if generateCheck {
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
			fmt.Fprintln(out, "契约专属产物一致；流程动作代码为手写实现，不在 --check 范围内。")
		} else {
			fmt.Fprintln(out, "契约专属产物一致。")
		}
		return nil
	}

	// 生成区/手写区：带标记的文件只替换生成区，保留手写代码；无标记文件整批拒绝冲突。
	if err := publishContractOutputs(l.Root, outputs, out); err != nil {
		return err
	}
	// 回填 Codemap 实现锚点：把设计视图中的「待回填」替换为真实生成产物路径。
	if err := backfillCodemap(l, c, frozen.Schema); err != nil {
		return err
	}
	// 普通 CRUD 复用现有生成器；冲突整批拒绝，不覆盖手写文件。
	if !processContract {
		if err := create.GenerateFromSpec(l.Root, "all", spec, false, false, out); err != nil {
			return fmt.Errorf("生成 CRUD 起始代码：%w", err)
		}
	}
	record := Generation{
		Name: c.Name, Version: c.Version, ContractHash: c.Hash(), ToolVersion: toolVersion,
		Command: "lambo blueprint generate " + c.Name, GeneratedAt: now(),
		Targets: append(outputPaths(outputs), frozen.Schema.Targets...),
	}
	if err := writeJSON(l.Generation, record); err != nil {
		return err
	}
	fmt.Fprintf(out, "\n生成记录：%s\n", l.Generation)
	if _, handwrittenDone := handwrittenAnchors(l.Root, c); handwrittenDone {
		fmt.Fprintf(out, "设计态 Codemap：%s（手写四层与单测已落地，实现锚点与证据已自动回填）\n", l.Codemap)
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

// publishContractOutputs 采用「生成区可更新、手写区不覆盖」策略：
// 契约专属产物带生成区标记时只替换标记之间的内容；没有标记的文件若内容不同则整批拒绝。
func publishContractOutputs(root string, outputs []generatedOutput, out io.Writer) error {
	type change struct {
		path  string
		state string
		data  []byte
	}
	changes := []change{}
	var problems []error
	for _, item := range outputs {
		path := filepath.Join(root, filepath.FromSlash(item.Path))
		existing, err := os.ReadFile(path)
		switch {
		case os.IsNotExist(err):
			changes = append(changes, change{path: path, state: "新增", data: item.Data})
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
				changes = append(changes, change{path: path, state: "更新生成区", data: merged})
			}
		}
	}
	if len(problems) > 0 {
		return errorsJoin(problems)
	}
	written := []string{}
	success := false
	defer func() {
		if !success {
			for _, path := range written {
				_ = os.Remove(path)
			}
		}
	}()
	for _, item := range changes {
		if err := os.MkdirAll(filepath.Dir(item.path), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(item.path, item.data, 0644); err != nil {
			return fmt.Errorf("写入 %s：%w", item.path, err)
		}
		written = append(written, item.path)
		if item.state == "更新生成区" {
			fmt.Fprintf(out, "更新生成区 %s（手写区保留）\n", filepath.ToSlash(item.path[len(root)+1:]))
		} else {
			fmt.Fprintf(out, "新增 %s\n", filepath.ToSlash(item.path[len(root)+1:]))
		}
	}
	success = true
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
		Permission: c.Permission, IDType: c.IDType,
	}
	for _, f := range c.Fields {
		field := create.Field{
			Name: f.Name, Label: f.Label, Type: f.EffectiveType(enums),
			Required: f.Required, Search: f.Search, ReadOnly: f.ReadOnly, MaxLength: f.MaxLength,
			Default: f.Default,
		}
		if f.Type == "enum" {
			e := enums[f.Enum]
			members := append([]contract.EnumMember(nil), e.Members...)
			sort.SliceStable(members, func(i, j int) bool { return members[i].Sort < members[j].Sort })
			for _, m := range members {
				field.Options = append(field.Options, create.Option{Label: m.Label, Value: m.Value})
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
{{ if .Actions }}
// {{ .Struct }}ActionSpec 描述动作的状态约束，后端动作执行前必须重新校验。
type {{ .Struct }}ActionSpec struct {
 Name string
 From []string
 To string
 Permission string
 Guard string
 Scope string
}

// {{ .Struct }}ActionSpecs 是领域动作契约，供 service 层引用，不替代后端状态校验。
var {{ .Struct }}ActionSpecs = []{{ .Struct }}ActionSpec{
{{ range .Actions }} {Name: {{ printf "%q" .Name }}, From: {{ .FromLiteral }}, To: {{ printf "%q" .To }}, Permission: {{ printf "%q" .Permission }}, Guard: {{ printf "%q" .Guard }}, Scope: {{ printf "%q" .Scope }}},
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
	}{Name: c.Name, Version: c.Version, Struct: structName(c.Name)}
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
	}{Name: c.Name, Version: c.Version, Struct: structName(c.Name), Fields: c.Fields, Gaps: c.Gaps()}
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
 To string
 Permission string
 Guard string
 Scope string
 Idempotent bool
}

// {{ .Struct }}ActionRules 是领域动作的唯一规则表，禁止在别处复制状态判断。
var {{ .Struct }}ActionRules = []{{ .Struct }}ActionRule{
{{ range .Actions }} {
  Name: {{ printf "%q" .Name }}, From: {{ .FromLiteral }}, To: {{ printf "%q" .To }},
  Permission: {{ printf "%q" .Permission }}, Guard: {{ printf "%q" .Guard }},
  Scope: {{ printf "%q" .Scope }}, Idempotent: {{ .Idempotent }},
 },
{{ end }}}

// Allows 判断源状态是否允许执行目标动作；未知动作返回错误，避免静默放行。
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
  to: string;
  permission: string;
  guard: string;
  scope: string;
}

export const actionSpecs: ActionSpec[] = [
{{ range .Actions }}  { name: {{ .NameLiteral }}, from: {{ .FromLiteral }}, to: {{ .ToLiteral }}, permission: {{ .PermissionLiteral }}, guard: {{ .GuardLiteral }}, scope: {{ .ScopeLiteral }} },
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
	view := struct {
		Name, Version string
		Enums         []enumView
		Actions       []struct {
			NameLiteral, FromLiteral, ToLiteral, PermissionLiteral, GuardLiteral, ScopeLiteral string
		}
	}{Name: c.Name, Version: c.Version}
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
		view.Actions = append(view.Actions, struct {
			NameLiteral, FromLiteral, ToLiteral, PermissionLiteral, GuardLiteral, ScopeLiteral string
		}{string(name), "[" + strings.Join(fromParts, ", ") + "]", string(to), string(perm), string(guard), string(scope)})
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
-- Lambo 字典初始化数据 v1
-- 契约：docs/contracts/{{ .Name }}.json（v{{ .Version }}）
-- 幂等：按类型编码与成员稳定标识去重；已存在成员只更新展示文案，不改存储值。
{{ range .Enums }}
-- {{ .Name }}：{{ .Description }}
INSERT INTO system_dict_type (code, name, enabled, remark)
VALUES ({{ .CodeLiteral }}, {{ .NameLiteral }}, true, {{ .DescriptionLiteral }})
ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name, remark = EXCLUDED.remark;

{{ range .Members }}INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
VALUES ({{ .CodeLiteral }}, {{ .KeyLiteral }}, {{ .ValueLiteral }}, {{ .LabelLiteral }}, {{ .ValueTypeLiteral }}, {{ .ToneLiteral }}, {{ .Sort }}, {{ .Enabled }}, {{ .DescriptionLiteral }})
ON CONFLICT (type_code, item_key) DO UPDATE SET label = EXCLUDED.label, tone = EXCLUDED.tone, sort = EXCLUDED.sort, enabled = EXCLUDED.enabled, remark = EXCLUDED.remark;
{{ end }}{{ end }}-- #endregion lambo:generated
`

func renderDictSeed(c *contract.Contract) ([]byte, error) {
	type memberView struct {
		CodeLiteral, KeyLiteral, ValueLiteral, LabelLiteral, ToneLiteral, DescriptionLiteral, ValueTypeLiteral string
		// Enabled 与契约的 Disabled 取反，对齐 system_dict_item.enabled 列。
		Enabled bool
		Sort    int
	}
	type enumView struct {
		Name, Description, CodeLiteral, NameLiteral, DescriptionLiteral, ValueTypeLiteral string
		Members                                                                           []memberView
	}
	view := struct {
		Name, Version string
		Enums         []enumView
	}{Name: c.Name, Version: c.Version}
	for _, e := range c.Enums {
		code, _ := json.Marshal(strings.ToLower(c.Name) + "_" + strings.ToLower(e.Name))
		name, _ := json.Marshal(e.Description)
		desc, _ := json.Marshal("由 Domain 契约 " + c.Name + " v" + c.Version + " 生成")
		item := enumView{
			Name: e.Name, Description: e.Description,
			CodeLiteral: sqlString(string(code)), NameLiteral: sqlString(e.Description),
			DescriptionLiteral: sqlString(string(desc)), ValueTypeLiteral: sqlString(e.StorageType),
		}
		_ = name
		members := append([]contract.EnumMember(nil), e.Members...)
		sort.SliceStable(members, func(i, j int) bool { return members[i].Sort < members[j].Sort })
		for _, m := range members {
			value, _ := json.Marshal(m.Value)
			key, _ := json.Marshal(m.Key)
			label, _ := json.Marshal(m.Label)
			tone, _ := json.Marshal(m.Tone)
			descText, _ := json.Marshal(m.Description)
			item.Members = append(item.Members, memberView{
				CodeLiteral: item.CodeLiteral, ValueTypeLiteral: item.ValueTypeLiteral,
				KeyLiteral: sqlString(string(key)), ValueLiteral: sqlString(string(value)),
				LabelLiteral: sqlString(string(label)), ToneLiteral: sqlString(string(tone)),
				DescriptionLiteral: sqlString(string(descText)), Enabled: !m.Disabled, Sort: m.Sort,
			})
		}
		view.Enums = append(view.Enums, item)
	}
	t, err := template.New("dict-seed").Parse(dictSeedTemplate)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, view); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sqlString(value string) string {
	// json.Marshal 结果本身是双引号字符串，转成 PostgreSQL 单引号字面量。
	unquoted := value
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		var decoded string
		if err := json.Unmarshal([]byte(value), &decoded); err == nil {
			unquoted = decoded
		}
	}
	return "'" + strings.ReplaceAll(unquoted, "'", "''") + "'"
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
