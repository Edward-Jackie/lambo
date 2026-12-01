package blueprint

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/template"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
	"github.com/spf13/cobra"
)

const draftTemplate = `# {{ .Contract.Title }} — 设计草图

> 状态：**草稿** · 契约版本 ` + "`{{ .Contract.Version }}`" + ` · 契约摘要 ` + "`{{ .Hash }}`" + `
>
> 本文件由 ` + "`lambo blueprint draft`" + ` 生成，只用于设计检查与生成预览；**未经审核与冻结不会写入业务代码**。
> Domain 契约真源：` + "`docs/contracts/{{ .Name }}.json`" + `。修改草图请改契约后重新执行 draft。

## 1. 需求与范围

{{ if .Contract.Requirement }}{{ .Contract.Requirement }}{{ else }}- 本次目标：建立「{{ .Contract.Title }}」领域的最小业务闭环。
- 非目标：关联表、树表、批量导入导出、通用工作流引擎；涉及金额、外部调用与异步补偿的规则在业务实现阶段补齐。{{ end }}

- 领域标识：` + "`{{ .Contract.Name }}`" + `（{{ .Contract.Domain }}）
- 业务说明：{{ .Contract.Description }}
- 接口路径：` + "`{{ .Contract.API }}`" + `，权限前缀 ` + "`{{ .Contract.Permission }}`" + `，主键类型 ` + "`{{ .Contract.IDType }}`" + `
{{ if .Contract.DataScope.Rule }}
- 数据范围：{{ .Contract.DataScope.Rule }}（归属字段 ` + "`{{ .Contract.DataScope.OwnerField }}、{{ .Contract.DataScope.DeptField }}`" + `），由后端执行，不依赖前端隐藏。
{{ end }}
## 2. 角色与入口

{{ if .Contract.Page }}菜单：{{ .Contract.Page.Path }}（{{ .Contract.Page.RouteName }}），组件 {{ .Contract.Page.Component }}。{{ if .Contract.Page.Modules }}参与模块：{{ range .Contract.Page.Modules }}{{ . }} {{ end }}。{{ end }}
{{ end }}{{ if .Contract.AccessRules }}| 角色 | 入口 | 权限码 | 用途 | 数据范围 | 允许场景 | 拒绝场景 |
| --- | --- | --- | --- | --- | --- | --- |
{{ range .Contract.AccessRules }}| {{ .Role }} | {{ .Entry }} | {{ .Permission }} | {{ if eq .Mode "execute" }}执行业务{{ else }}委派授权{{ end }} | {{ .Scope }} | {{ .AllowScenario }} | {{ .DenyScenario }} |
{{ end }}{{ else }}契约尚未登记角色权限矩阵。开发前由业务负责人确认角色、入口、权限码、数据范围、委派边界及正反验收场景。
{{ end }}
## 3. Domain 契约：字段

| 字段 | 中文含义 | 类型 | 枚举引用 | 必填 | 查询 | 只读 | 修改策略 | 说明 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
{{ range .Contract.Fields }}| ` + "`{{ .Name }}`" + ` | {{ .Label }} | {{ .Type }}{{ if .Enum }} → {{ .Enum }}{{ end }} | {{ if .Enum }}` + "`{{ .Enum }}`" + `{{ else }}—{{ end }} | {{ if .Required }}是{{ else }}否{{ end }} | {{ if .Search }}是{{ else }}否{{ end }} | {{ if .ReadOnly }}是{{ else }}否{{ end }} | {{ if .ModifyPolicy }}{{ .ModifyPolicy }}{{ else }}editable{{ end }} | {{ .Description }} |
{{ end }}
> 只读与动作专属字段不会进入通用可编辑提交体；关键状态只能由动作接口变更。

## 4. Domain 契约：具名枚举

{{ if .Contract.Enums }}{{ range .Contract.Enums }}### {{ .Name }}（{{ .StorageType }}）

{{ .Description }}

| 稳定标识 | 存储值 | 中文名称 | 语义色调 | 停用 | 说明 |
| --- | --- | --- | --- | --- | --- |
{{ range .Members }}| ` + "`{{ .Key }}`" + ` | ` + "`{{ .Value }}`" + ` | {{ .Label }} | {{ if .Tone }}{{ .Tone }}{{ else }}—{{ end }} | {{ if .Disabled }}是{{ else }}否{{ end }} | {{ .Description }} |
{{ end }}
{{ end }}{{ else }}本实体无枚举定义。{{ end }}

## 5. 动作与状态流转

{{ if .Contract.Actions }}| 动作 | 中文 | 源状态 | 目标状态 | 权限码 | 数据范围 | 前置条件 | 幂等/事务 |
| --- | --- | --- | --- | --- | --- | --- | --- |
{{ range .Contract.Actions }}| ` + "`{{ .Name }}`" + ` | {{ .Label }} | {{ range .From }}` + "`{{ . }}`" + ` {{ end }}| ` + "`{{ .TargetDescription }}`" + ` | ` + "`{{ .Permission }}`" + ` | {{ .Scope }} | {{ .Guard }} | {{ if .Idempotent }}幂等{{ else }}非幂等{{ end }}/{{ if .Transactions }}事务{{ else }}未声明{{ end }} |
{{ end }}
**失败结果**：{{ range .Contract.Actions }}{{ if .Failure }}{{ .Label }} — {{ .Failure }}；{{ end }}{{ end }}重复操作、并发冲突与越权的处理须在后端实现，前端条件仅用于交互提示。

{{ else }}状态流转**不适用**：本实体无独立状态动作。{{ if .Contract.TransactionRules }}跨记录写入需按下列事务规则手写。{{ end }}{{ end }}

{{ if .Contract.Workflow }}创建分支：{{ range .Contract.Workflow.Initial }}{{ .When }} → {{ .To }}；{{ end }}
{{ if .Contract.Workflow.Terminals }}本轮终态：{{ range .Contract.Workflow.Terminals }}{{ . }} {{ end }}。{{ range .Contract.Actions }}{{ if .Reopens }}从终态重新开始的动作：{{ .Name }}。{{ end }}{{ end }}{{ end }}
{{ end }}{{ range .Contract.TransactionRules }}- 跨记录事务 {{ .Name }}：参与对象 {{ range .Participants }}{{ . }} {{ end }}；动作 {{ range .Actions }}{{ . }} {{ end }}；提交不变量：{{ .Invariant }}。
{{ end }}{{ range .Contract.ConcurrencyScenarios }}- 待执行并发验收「{{ .Name }}」：{{ .Concurrent.Setup }}；同一争用点并行执行 {{ range .Concurrent.Actions }}{{ . }} {{ end }}；提交后观察：{{ .Expect }}。
{{ end }}
## 6. 前后端接口与交互

- 列表 ` + "`GET {{ .Contract.API }}`" + `：分页、多条件查询、按 ID 倒序；响应 ` + "`{ items, total }`" + `。
- 详情 ` + "`GET {{ .Contract.API }}/:id`" + `；新增 ` + "`POST`" + `；编辑 ` + "`PUT`" + `（完整替换）；删除 ` + "`DELETE`" + `。
{{ if .Contract.Actions }}- 动作接口：` + "{{ range .Contract.Actions }}`POST {{ $.Contract.API }}/:id/{{ .Name }}`、{{ end }}" + `后端同时校验当前状态、权限码与数据范围。
{{ end }}- 权限码：` + "`{{ .Contract.Permission }}:query/create/update/delete`" + `{{ range .Contract.Actions }}、` + "`{{ .Permission }}`" + `{{ end }}；按钮权限来自数据库菜单，前端不提供绕过。
- 错误语义：400 参数无效、401 未认证、403 无权限或非法状态、404 记录不存在、409 冲突或并发、413 请求体过大、500 通用失败。
- 提交后刷新：列表、详情{{ if .Contract.Actions }}、待办统计与可执行按钮{{ end }}；快速切换条件时按请求序号丢弃旧响应。

## 7. 验收场景

| 场景 | 类型 | 关联规则 | 可观察结果 |
| --- | --- | --- | --- |
{{ range .Contract.Scenarios }}| {{ .Name }} | {{ .Kind }} | {{ .Rule }} | {{ .Expect }} |
{{ end }}
## 8. 能力缺口与手写任务

| 规则 | 原因 | 处理方式 |
| --- | --- | --- |
{{ range .Gaps }}| {{ .Rule }} | {{ .Reason }} | {{ .Action }} |
{{ end }}> 缺口被显式列出，不静默丢失或降级成普通 CRUD。

## 9. 生成预览（决定是否生成）

执行 ` + "`lambo blueprint freeze {{ .Name }}`" + ` 之前不会写入下列文件：

{{ range .Schema.Targets }}- ` + "`{{ . }}`" + `
{{ end }}
- 计划命令：` + "`lambo blueprint generate {{ .Name }} --dry-run`" + ` 预览，` + "`lambo blueprint generate {{ .Name }}`" + ` 生成。
- 生成记录写入 ` + "`docs/blueprints/{{ .Name }}/generation.json`" + `，可定位输入版本、工具版本与产物。

## 10. 第一次审核清单

审核命令：` + "`lambo blueprint review {{ .Name }}`" + `。按 plan.md 12.4 检查需求覆盖、领域一致性、状态流转、前后端闭合、开发评估与演进风险；阻断项关闭后才能冻结。
`

func renderDraft(c *contract.Contract, schema contract.Schema) (string, error) {
	t, err := template.New("draft").Funcs(template.FuncMap{"hash": func() string { return c.Hash() }}).Parse(draftTemplate)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = t.Execute(&buf, struct {
		Name     string
		Contract *contract.Contract
		Schema   contract.Schema
		Gaps     []contract.Gap
		Hash     string
	}{Name: c.Name, Contract: c, Schema: schema, Gaps: c.Gaps(), Hash: c.Hash()})
	return buf.String(), err
}

const codemapTemplate = `# {{ .Contract.Title }} — Codemap

> 设计态记录经确认但尚未实施的目标；实现态依据源码与验证结果回填。
> 只把有源码依据的路径标为实现，未验证路径继续保留其状态。

## 契约引用

- Domain 契约：` + "`docs/contracts/{{ .Name }}.json`" + `（v{{ .Contract.Version }}，摘要 ` + "{{ .Hash }}" + `）
- Schema 草稿：` + "`docs/blueprints/{{ .Name }}/schema.json`" + `
- 审核记录：` + "`docs/blueprints/{{ .Name }}/review.json`" + `
- 冻结快照：` + "`docs/blueprints/{{ .Name }}/frozen.json`" + `

## 设计视图

| 业务场景 | 契约规则 | 预期流程 | 状态 |
| --- | --- | --- | --- |
{{ range .Contract.Scenarios }}| {{ .Name }} | {{ .Rule }} | {{ .Expect }} | 待实现 |
{{ end }}
## 实现导航

| 场景 | 契约引用 | 源码锚点 | 验证证据 | 缺口 |
| --- | --- | --- | --- | --- |
{{ range .Contract.Scenarios }}| {{ .Name }} | {{ .Rule }} | 待回填 | 待验证 | 未实现 |
{{ end }}
## 动作与状态

{{ if .Contract.Actions }}{{ range .Contract.Actions }}- ` + "`{{ .Name }}`" + `：{{ range .From }}{{ . }} → {{ end }}{{ .TargetDescription }}；源码锚点待回填；验证范围：成功路径 + 非法状态 + 越权 + 重复/并发。
{{ end }}{{ else }}不适用（普通 CRUD）。{{ end }}

## 生成记录

见 ` + "`docs/blueprints/{{ .Name }}/generation.json`" + `。生成命令与输入版本、工具版本、产物清单关联。
`

func renderCodemap(c *contract.Contract) (string, error) {
	t, err := template.New("codemap").Parse(codemapTemplate)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = t.Execute(&buf, struct {
		Name     string
		Contract *contract.Contract
		Hash     string
	}{Name: c.Name, Contract: c, Hash: c.Hash()})
	return buf.String(), err
}

func runDraft(cmd *cobra.Command, args []string) error {
	l, err := layout(args[0])
	if err != nil {
		return err
	}
	c, err := loadContract(l)
	if err != nil {
		return err
	}
	schema := c.Derive()
	draft, err := renderDraft(c, schema)
	if err != nil {
		return err
	}
	codemap, err := renderCodemap(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(l.Dir, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(l.Draft, []byte(draft), 0644); err != nil {
		return err
	}
	if err := writeJSON(l.Schema, schema); err != nil {
		return err
	}
	if err := os.WriteFile(l.Codemap, []byte(codemap), 0644); err != nil {
		return err
	}
	// 契约变更后旧审核与冻结结论失效，避免沿用过期基线。
	_ = os.Remove(l.Review)
	_ = os.Remove(l.Frozen)
	fmt.Fprintf(cmd.OutOrStdout(), "草图已生成：%s\n", l.Draft)
	fmt.Fprintf(cmd.OutOrStdout(), "Schema 草稿：%s\n", l.Schema)
	fmt.Fprintf(cmd.OutOrStdout(), "Codemap 设计态：%s\n", l.Codemap)
	fmt.Fprintf(cmd.OutOrStdout(), "\n领域：%s v%s，字段 %d 个，枚举 %d 个，动作 %d 个，验收场景 %d 条。\n",
		c.Name, c.Version, len(c.Fields), len(c.Enums), len(c.Actions), len(c.Scenarios))
	fmt.Fprintf(cmd.OutOrStdout(), "能力缺口 %d 项（见草图第 8 节）。\n", len(c.Gaps()))
	fmt.Fprintf(cmd.OutOrStdout(), "\n这是设计草图，尚未写入任何业务代码。审阅后执行：\n")
	fmt.Fprintf(cmd.OutOrStdout(), "  lambo blueprint review %s     # 第一次审核\n", c.Name)
	fmt.Fprintf(cmd.OutOrStdout(), "  lambo blueprint freeze %s     # 决定要生成后冻结\n", c.Name)
	fmt.Fprintf(cmd.OutOrStdout(), "  lambo blueprint generate %s --dry-run   # 预览产物\n", c.Name)
	return nil
}

func runReview(cmd *cobra.Command, args []string) error {
	l, err := layout(args[0])
	if err != nil {
		return err
	}
	c, err := loadContract(l)
	if err != nil {
		return err
	}
	audit := c.Review()
	if err := writeJSON(l.Review, audit); err != nil {
		return err
	}
	// 审核结论变化后冻结基线失效，必须重新冻结。
	_ = os.Remove(l.Frozen)
	fmt.Fprintf(cmd.OutOrStdout(), "第一次审核：%s\n", audit.Summary)
	for _, dimension := range []struct {
		name  string
		items []string
	}{
		{"需求覆盖", audit.Coverage.Requirement},
		{"领域与数据一致性", audit.Coverage.Consistency},
		{"状态流转正确性", audit.Coverage.StateFlow},
		{"前后端闭合", audit.Coverage.Interface},
		{"开发评估", audit.Coverage.Development},
		{"生成与演进风险", audit.Coverage.EvolutionRisk},
	} {
		fmt.Fprintf(cmd.OutOrStdout(), "\n【%s】\n", dimension.name)
		for _, item := range dimension.items {
			fmt.Fprintf(cmd.OutOrStdout(), "  - %s\n", item)
		}
	}
	if len(audit.Issues) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "\n问题清单：")
		sort.SliceStable(audit.Issues, func(i, j int) bool { return audit.Issues[i].Blocking && !audit.Issues[j].Blocking })
		for _, issue := range audit.Issues {
			kind := "非阻断"
			if issue.Blocking {
				kind = "阻断"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "  [%s] %s：%s\n", kind, issue.Code, issue.Message)
		}
	}
	fmt.Fprintf(cmd.OutOrStdout(), "\n审核记录：%s\n", l.Review)
	if !audit.Passed {
		return fmt.Errorf("审核未通过：请修订契约并重新执行 draft 与 review")
	}
	fmt.Fprintf(cmd.OutOrStdout(), "审核通过。确认要生成后执行：lambo blueprint freeze %s\n", c.Name)
	return nil
}

func runFreeze(cmd *cobra.Command, args []string) error {
	l, err := layout(args[0])
	if err != nil {
		return err
	}
	c, err := loadContract(l)
	if err != nil {
		return err
	}
	for _, path := range []string{l.Draft, l.Schema, l.Review} {
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("缺少 %s，请先执行 draft 与 review", path)
		}
	}
	var audit contract.Audit
	if err := readJSON(l.Review, &audit); err != nil {
		return fmt.Errorf("读取审核记录：%w", err)
	}
	if !audit.Passed {
		return fmt.Errorf("审核未通过，不能冻结")
	}
	// 审核记录必须对应当前契约，避免沿用过期结论。
	schema := c.Derive()
	var stored contract.Schema
	if err := readJSON(l.Schema, &stored); err != nil {
		return fmt.Errorf("读取 Schema 草稿：%w", err)
	}
	if stored.ContractHash != c.Hash() || stored.ContractVersion != c.Version {
		return fmt.Errorf("契约已变更，请重新执行 draft 与 review 后再冻结")
	}
	raw, err := os.ReadFile(l.Contract)
	if err != nil {
		return fmt.Errorf("读取契约原文：%w", err)
	}
	snapshot := Frozen{
		Name: c.Name, Version: c.Version, ContractHash: c.Hash(), SchemaHash: hashBytes(mustJSON(schema)),
		ToolVersion: toolVersion, FrozenAt: now(), AuditPassed: true,
		ContractRaw: json.RawMessage(raw), Schema: schema,
	}
	if err := writeJSON(l.Frozen, snapshot); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "已冻结：%s v%s（契约摘要 %s）\n", c.Name, c.Version, c.Hash())
	fmt.Fprintf(cmd.OutOrStdout(), "冻结快照：%s\n", l.Frozen)
	fmt.Fprintf(cmd.OutOrStdout(), "现在可以预览或生成：\n  lambo blueprint generate %s --dry-run\n  lambo blueprint generate %s\n", c.Name, c.Name)
	return nil
}

func runStatus(cmd *cobra.Command, args []string) error {
	l, err := layout(args[0])
	if err != nil {
		return err
	}
	state := stateOf(l)
	fmt.Fprintf(cmd.OutOrStdout(), "蓝图：%s\n状态：%s\n契约真源：%s\n", l.Name, state, l.Contract)
	c, err := loadContract(l)
	if err != nil {
		fmt.Fprintf(cmd.OutOrStdout(), "契约校验失败：%v\n", err)
		return nil
	}
	fmt.Fprintf(cmd.OutOrStdout(), "契约版本：%s，摘要：%s\n", c.Version, c.Hash())
	if state == StateFrozen {
		var frozen Frozen
		if err := readJSON(l.Frozen, &frozen); err == nil {
			old, decodeErr := frozen.decodeContract()
			if decodeErr != nil {
				fmt.Fprintf(cmd.OutOrStdout(), "冻结快照解析失败：%v\n", decodeErr)
				return nil
			}
			diff := contract.Compare(old, c)
			fmt.Fprintf(cmd.OutOrStdout(), "冻结版本：%s，冻结时摘要：%s\n", frozen.Version, frozen.ContractHash)
			fmt.Fprintf(cmd.OutOrStdout(), "漂移检查：%s\n", driftSummary(diff))
			for _, note := range diff.Notes {
				fmt.Fprintf(cmd.OutOrStdout(), "  - %s\n", note)
			}
			for _, item := range diff.Breaking {
				fmt.Fprintf(cmd.OutOrStdout(), "  [阻断] %s\n", item)
			}
		}
	}
	return nil
}

func driftSummary(diff contract.Diff) string {
	if len(diff.Breaking) > 0 {
		return fmt.Sprintf("发现 %d 项破坏性变更，必须修订契约", len(diff.Breaking))
	}
	parts := []string{"无破坏性变更"}
	if len(diff.AddedMembers) > 0 {
		parts = append(parts, fmt.Sprintf("新增成员 %d", len(diff.AddedMembers)))
	}
	if len(diff.DisabledKeys) > 0 {
		parts = append(parts, fmt.Sprintf("停用成员 %d", len(diff.DisabledKeys)))
	}
	if len(diff.RenamedLabels) > 0 {
		parts = append(parts, fmt.Sprintf("名称变化 %d", len(diff.RenamedLabels)))
	}
	return strings.Join(parts, "，")
}

func mustJSON(value interface{}) []byte {
	data, _ := json.Marshal(value)
	return data
}
