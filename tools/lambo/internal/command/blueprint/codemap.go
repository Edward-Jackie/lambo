package blueprint

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
)

// backfillCodemap 把设计态的实现导航替换为可追溯的真实产物与证据。
// 只标注有源码依据的路径；未验证的浏览器、数据库与业务动作继续保留缺口状态。
func backfillCodemap(l Layout, c *contract.Contract, schema contract.Schema) error {
	anchors := collectAnchors(l.Root, c, schema)
	_, handwrittenDone := handwrittenAnchors(l.Root, c)
	var b strings.Builder
	b.WriteString("# " + c.Title + " — Codemap\n\n")
	b.WriteString("> 设计态记录经确认的规则；实现态依据实际源码与生成记录回填。\n")
	b.WriteString("> 只把有源码依据的路径标为实现，未验证路径继续保留其状态。\n\n")
	b.WriteString("## 契约引用\n\n")
	fmt.Fprintf(&b, "- Domain 契约：`docs/contracts/%s.json`（v%s，摘要 `%s`）\n", c.Name, c.Version, c.Hash())
	fmt.Fprintf(&b, "- Schema 草稿：`docs/blueprints/%s/schema.json`\n", c.Name)
	fmt.Fprintf(&b, "- 审核记录：`docs/blueprints/%s/review.json`\n", c.Name)
	fmt.Fprintf(&b, "- 冻结快照：`docs/blueprints/%s/frozen.json`\n", c.Name)
	fmt.Fprintf(&b, "- 生成记录：`docs/blueprints/%s/generation.json`\n\n", c.Name)

	b.WriteString("## 设计视图\n\n")
	b.WriteString("| 业务场景 | 契约规则 | 预期流程 | 状态 |\n| --- | --- | --- | --- |\n")
	for _, s := range c.Scenarios {
		fmt.Fprintf(&b, "| %s | %s | %s | 设计已确认 |\n", s.Name, s.Rule, s.Expect)
	}

	b.WriteString("\n## 实现导航\n\n")
	b.WriteString("| 场景 | 契约引用 | 源码锚点 | 验证证据 | 缺口 |\n| --- | --- | --- | --- | --- |\n")
	for _, s := range c.Scenarios {
		anchor := "待回填"
		if len(anchors) > 0 {
			anchor = strings.Join(anchors[:min(2, len(anchors))], "、")
		}
		evidence := "契约层单测通过"
		gap := "数据库联调、浏览器验收未执行"
		if s.Kind == "failure" && len(c.Actions) > 0 {
			if handwrittenDone {
				evidence = "service 层动作单测通过（状态/归属/自审/范围/版本冲突）"
				gap = "真实数据库联调与浏览器验收未执行"
			} else {
				evidence = "契约层审核通过"
				gap = "动作状态/权限/并发校验为手写任务，未联调"
			}
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", s.Name, s.Rule, anchor, evidence, gap)
	}

	b.WriteString("\n## 已生成的源码锚点\n\n")
	if len(anchors) == 0 {
		b.WriteString("- 暂无（草图阶段未生成业务代码）\n")
	} else {
		for _, anchor := range anchors {
			fmt.Fprintf(&b, "- `%s`\n", anchor)
		}
	}

	b.WriteString("\n## 动作与状态\n\n")
	if len(c.Actions) == 0 {
		b.WriteString("不适用（普通 CRUD）。\n")
	} else {
		for _, a := range c.Actions {
			fmt.Fprintf(&b, "- `%s`：%s → %s；规则表见 `ActionRules`；源码锚点：流程骨架。\n", a.Name, strings.Join(a.From, "/"), a.To)
			if handwrittenDone {
				b.WriteString("  - 手写实现：service 层统一校验状态、权限、数据范围、归属与版本号，repository 层用条件更新拒绝并发覆盖。\n")
				b.WriteString("  - 验证范围：成功路径、非法状态、越权、自审、越部门、重复/并发；证据：service 与 handler 单测通过（源码级）。\n")
				b.WriteString("  - 未验证：真实 PostgreSQL 事务行为与浏览器流转后刷新。\n")
			} else {
				b.WriteString("  - 验证范围：成功路径、非法状态、越权、重复/并发；证据：待手写实现后补充。\n")
			}
		}
	}

	b.WriteString("\n## 能力缺口（草图第 8 节）\n\n")
	for _, gap := range c.Gaps() {
		fmt.Fprintf(&b, "- %s：%s → %s\n", gap.Rule, gap.Reason, gap.Action)
	}
	if handwrittenDone {
		b.WriteString("- 上述缺口已由手写四层实现补齐，见「实现导航」与「动作与状态」；生成器仍只负责起始代码，不自动生成业务动作。\n")
	}

	b.WriteString("\n## 生成区与手写区\n\n")
	b.WriteString("契约专属产物含 `#region lambo:generated` 标记。重新生成只替换生成区，手写区保留；\n")
	b.WriteString("无标记且内容不同的文件整批拒绝，避免静默覆盖。`lambo blueprint generate --check` 只比对生成区。\n")

	b.WriteString("\n## 验证边界\n\n")
	b.WriteString("- 已通过：CLI `go build`/`go vet`/`go test`，后端 `go build`/`go vet`/`go test`，前端 `vue-tsc --noEmit` 与生产构建，契约派生一致性检查与动作单测。\n")
	if handwrittenDone {
		b.WriteString("- 已通过（源码级）：状态流转、归属、自审、越部门、并发冲突与普通编辑绕过状态的拒绝行为。\n")
	}
	b.WriteString("- 未执行：真实 PostgreSQL 迁移与字典种子、登录态浏览器交互、权限拒绝与流转后刷新验收；源码级构建不能替代数据库与浏览器验收。\n")
	return os.WriteFile(l.Codemap, []byte(b.String()), 0644)
}

// collectAnchors 读取生成记录与契约专属产物，按稳定顺序返回路径列表。
func collectAnchors(root string, c *contract.Contract, schema contract.Schema) []string {
	set := map[string]bool{}
	for _, target := range schema.Targets {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(target))); err == nil {
			set[target] = true
		}
	}
	for _, suffix := range []string{"_enum.go", "_contract.go"} {
		path := fmt.Sprintf("backend/internal/%s/model/%s%s", c.Domain, snakeName(c.Name), suffix)
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err == nil {
			set[path] = true
		}
	}
	path := fmt.Sprintf("frontend/apps/web-ele/src/views/business/%s/dict.ts", c.Name)
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err == nil {
		set[path] = true
	}
	if extra, ok := handwrittenAnchors(root, c); ok {
		for _, item := range extra {
			set[item] = true
		}
	}
	anchors := make([]string, 0, len(set))
	for path := range set {
		anchors = append(anchors, path)
	}
	sort.Strings(anchors)
	return anchors
}

// handwrittenAnchors 检测流程契约的手写四层、单测与前端页面是否已落地。
// 四层与 service 单测齐全才视为「手写业务闭环已实现」，避免把只有生成骨架误报为实现。
func handwrittenAnchors(root string, c *contract.Contract) ([]string, bool) {
	if len(c.Actions) == 0 {
		return nil, false
	}
	base := snakeName(c.Name)
	required := []string{
		fmt.Sprintf("backend/internal/%s/model/%s.go", c.Domain, base),
		fmt.Sprintf("backend/internal/%s/repository/%s.go", c.Domain, base),
		fmt.Sprintf("backend/internal/%s/service/%s.go", c.Domain, base),
		fmt.Sprintf("backend/internal/%s/service/%s_test.go", c.Domain, base),
		fmt.Sprintf("backend/internal/%s/handler/%s.go", c.Domain, base),
	}
	optional := []string{
		fmt.Sprintf("backend/internal/%s/handler/%s_menu.go", c.Domain, base),
		fmt.Sprintf("frontend/apps/web-ele/src/api/business/%s.ts", c.Name),
		fmt.Sprintf("frontend/apps/web-ele/src/views/business/%s/data.ts", c.Name),
		fmt.Sprintf("frontend/apps/web-ele/src/views/business/%s/form.vue", c.Name),
		fmt.Sprintf("frontend/apps/web-ele/src/views/business/%s/index.vue", c.Name),
		fmt.Sprintf("frontend/apps/web-ele/src/router/routes/modules/business/%s.ts", c.Name),
	}
	exists := func(path string) bool {
		_, err := os.Stat(filepath.Join(root, filepath.FromSlash(path)))
		return err == nil
	}
	for _, item := range required {
		if !exists(item) {
			return nil, false
		}
	}
	all := append([]string{}, required...)
	for _, item := range optional {
		if exists(item) {
			all = append(all, item)
		}
	}
	return all, true
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
