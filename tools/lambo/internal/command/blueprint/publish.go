package blueprint

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
	"github.com/spf13/cobra"
)

type acceptedScenario struct {
	Name   string `json:"name"`
	Result string `json:"result"`
	Actual string `json:"actual"`
}

type acceptanceEvidence struct {
	Module       string             `json:"module"`
	Version      string             `json:"version"`
	From         string             `json:"from"`
	ContractHash string             `json:"contractHash"`
	ToolVersion  string             `json:"toolVersion"`
	Source       string             `json:"source"`
	Runner       string             `json:"runner"`
	Scenarios    []acceptedScenario `json:"scenarios"`
	Upgrade      *acceptedScenario  `json:"upgrade,omitempty"`
	Rollback     *acceptedScenario  `json:"rollback,omitempty"`
}

type releaseRecord struct {
	Frozen
	PublishedAt string             `json:"publishedAt"`
	Evidence    acceptanceEvidence `json:"evidence"`
}

func init() {
	cmd := &cobra.Command{
		Use: "publish <名称>", Short: "核对验收证据并记录已发布契约", Args: cobra.ExactArgs(1),
		RunE: lockCommand(runPublish),
	}
	cmd.Flags().String("evidence", "", "复验产生的 JSON 证据文件")
	CmdBlueprint.AddCommand(cmd)
}

func releaseDiff(l Layout, c *contract.Contract) (*releaseRecord, contract.Diff, error) {
	var released releaseRecord
	if err := readJSON(l.Released, &released); err != nil {
		if os.IsNotExist(err) {
			return nil, contract.Diff{}, nil
		}
		return nil, contract.Diff{}, fmt.Errorf("读取已发布基线：%w", err)
	}
	old, err := released.decodeContract()
	if err != nil {
		return nil, contract.Diff{}, fmt.Errorf("解析已发布契约：%w", err)
	}
	if released.Name != l.Name || old.Name != l.Name || old.Version != released.Version ||
		old.Hash() != released.ContractHash || !released.AuditPassed || released.PublishedAt == "" {
		return nil, contract.Diff{}, fmt.Errorf("已发布基线 %s 的模块、版本、审核结论或摘要无效", l.Released)
	}
	return &released, contract.Compare(old, c), nil
}

func reviewRelease(c *contract.Contract, released *releaseRecord, diff contract.Diff) contract.Audit {
	audit := c.Review()
	if released == nil {
		audit.Coverage.EvolutionRisk = append(audit.Coverage.EvolutionRisk, "尚未记录已发布基线；已有上线模块应先用对应版本的验收证据登记")
		return audit
	}
	audit.Coverage.EvolutionRisk = append(audit.Coverage.EvolutionRisk, "对照已发布版本 "+released.Version+"，契约摘要 "+released.ContractHash)
	audit.Coverage.EvolutionRisk = append(audit.Coverage.EvolutionRisk, diff.Notes...)
	audit.Coverage.EvolutionRisk = append(audit.Coverage.EvolutionRisk, diff.Breaking...)
	add := func(code, message string) {
		audit.Issues = append(audit.Issues, contract.Issue{Code: code, Blocking: true, Message: message})
		audit.Passed = false
		audit.Summary = "需修订：关闭阻断问题后重新审核"
	}
	if c.Hash() != released.ContractHash && c.Version == released.Version {
		add("RELEASE_VERSION", "当前契约与已发布版本不同，请使用新版本号")
	}
	if len(diff.Breaking) != 0 {
		if c.Design == nil {
			add("RELEASE_DESIGN", "破坏性升级需在 design 补齐主体、流转、字段说明和冗余取舍")
		}
		if err := c.Evolution.Check(released.ContractHash); err != nil {
			add("RELEASE_TRANSITION", err.Error())
		}
	}
	return audit
}

func writeReleaseDiff(out io.Writer, released *releaseRecord, diff contract.Diff) {
	fmt.Fprintf(out, "已发布基线：v%s（摘要 %s）\n", released.Version, released.ContractHash)
	if len(diff.Breaking) == 0 {
		fmt.Fprintln(out, "发布差异：无破坏性变更")
	} else {
		fmt.Fprintf(out, "发布差异：发现 %d 项破坏性变更，需审核过渡方案并验收\n", len(diff.Breaking))
	}
	for _, note := range diff.Notes {
		fmt.Fprintf(out, "  - %s\n", note)
	}
	for _, item := range diff.Breaking {
		fmt.Fprintf(out, "  [不兼容] %s\n", item)
	}
}

func validateEvidence(c *contract.Contract, released *releaseRecord, diff contract.Diff, evidence acceptanceEvidence) error {
	from := ""
	if released != nil {
		from = released.ContractHash
	}
	if evidence.Module != c.Name || evidence.Version != c.Version || evidence.ContractHash != c.Hash() ||
		evidence.From != from || evidence.ToolVersion != toolVersion {
		return fmt.Errorf("验收证据的模块、版本、发布基线、候选摘要或工具版本与当前发布不一致")
	}
	if strings.TrimSpace(evidence.Source) == "" || strings.TrimSpace(evidence.Runner) == "" {
		return fmt.Errorf("验收证据需要记录源码版本和可重放入口")
	}
	passed := func(s acceptedScenario) bool {
		return s.Result == "pass" && strings.TrimSpace(s.Name) != "" && strings.TrimSpace(s.Actual) != ""
	}
	results := make(map[string]bool, len(evidence.Scenarios))
	for _, scenario := range evidence.Scenarios {
		if !passed(scenario) || results[scenario.Name] {
			return fmt.Errorf("验收场景 %q 未通过、缺少实测结果或重复", scenario.Name)
		}
		results[scenario.Name] = true
	}
	for _, scenario := range c.Scenarios {
		if !results[scenario.Name] {
			return fmt.Errorf("缺少契约场景 %q 的实测证据", scenario.Name)
		}
	}
	if len(diff.Breaking) != 0 && (evidence.Upgrade == nil || evidence.Rollback == nil ||
		!passed(*evidence.Upgrade) || !passed(*evidence.Rollback)) {
		return fmt.Errorf("存在不兼容变更，需要升级与回退的通过证据")
	}
	return nil
}

func runPublish(cmd *cobra.Command, args []string) error {
	l, err := layout(args[0])
	if err != nil {
		return err
	}
	c, err := loadContract(l)
	if err != nil {
		return err
	}
	released, diff, err := releaseDiff(l, c)
	if err != nil {
		return err
	}
	if released != nil && c.Hash() == released.ContractHash {
		fmt.Fprintf(cmd.OutOrStdout(), "契约 %s v%s 已记录发布，证据和基线未改变\n", c.Name, c.Version)
		return nil
	}
	path, err := cmd.Flags().GetString("evidence")
	if err != nil {
		return err
	}
	if path == "" {
		return fmt.Errorf("请用 --evidence 指定验收 JSON")
	}
	var evidence acceptanceEvidence
	if err := readJSON(path, &evidence); err != nil {
		return fmt.Errorf("读取验收证据：%w", err)
	}
	if err := validateEvidence(c, released, diff, evidence); err != nil {
		return err
	}
	if err := generate(cmd, args, false, true); err != nil {
		return fmt.Errorf("发布前产物校验：%w", err)
	}
	var frozen Frozen
	if err := readJSON(l.Frozen, &frozen); err != nil {
		return fmt.Errorf("读取冻结快照：%w", err)
	}
	record := releaseRecord{Frozen: frozen, PublishedAt: now(), Evidence: evidence}
	data := append(mustJSON(record), '\n')
	temp, err := os.CreateTemp(l.Dir, ".released-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, writeErr := temp.Write(data)
	if err := errors.Join(writeErr, temp.Close()); err != nil {
		return err
	}
	if err := os.Rename(temp.Name(), l.Released); err != nil {
		return fmt.Errorf("写入发布基线：%w", err)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "已记录 %s v%s 的发布基线和验收结果：%s\n", c.Name, c.Version, l.Released)
	return nil
}
