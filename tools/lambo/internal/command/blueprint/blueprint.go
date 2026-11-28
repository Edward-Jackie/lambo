// Package blueprint 实现 plan.md 第 12 节的开发规范链路：
// 需求 → 业务蓝图草图 → Domain 契约 → Schema 派生 → 第一次审核 → 冻结 → 生成 → Codemap 回填。
// 未经冻结的契约只能用于设计检查和生成预览，不作为已冻结的业务基线。
package blueprint

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
	"github.com/Edward-Jackie/lambo/tools/lambo/internal/pkg/helper"
	"github.com/spf13/cobra"
)

// State 是蓝图的生命周期状态，只有 Frozen 允许正式生成。
type State string

const (
	StateMissing State = "missing"
	StateDraft   State = "draft"
	StateReview  State = "reviewed"
	StateFrozen  State = "frozen"
)

const toolVersion = "lambo-blueprint/1"

var rootPath string

// CmdBlueprint 是 lambo blueprint 命令组。
var CmdBlueprint = &cobra.Command{
	Use:     "blueprint",
	Short:   "Domain 契约草图、第一次审核、冻结与生成",
	Example: "lambo blueprint draft category\nlambo blueprint review category\nlambo blueprint freeze category\nlambo blueprint generate category",
	Args:    cobra.NoArgs,
	RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
}

func init() {
	CmdBlueprint.PersistentFlags().StringVar(&rootPath, "root", "", "Lambo 项目根目录；默认向上查找")
	CmdBlueprint.AddCommand(
		&cobra.Command{Use: "draft <名称>", Short: "生成设计草图与 Schema 草稿（不写业务代码）", Args: cobra.ExactArgs(1), RunE: runDraft},
		&cobra.Command{Use: "review <名称>", Short: "执行第一次审核，输出阻断项与能力缺口", Args: cobra.ExactArgs(1), RunE: runReview},
		&cobra.Command{Use: "freeze <名称>", Short: "冻结审核通过的契约，建立可追溯基线", Args: cobra.ExactArgs(1), RunE: runFreeze},
		&cobra.Command{Use: "status <名称>", Short: "查看蓝图状态与契约漂移", Args: cobra.ExactArgs(1), RunE: runStatus},
		&cobra.Command{Use: "generate <名称>", Short: "校验冻结基线并生成前后端起始代码", Args: cobra.ExactArgs(1), RunE: runGenerate},
	)
}

// Layout 集中管理契约真源与蓝图书出路径，避免各命令各自拼路径。
type Layout struct {
	Root       string
	Name       string
	Contract   string
	Dir        string
	Draft      string
	Schema     string
	Review     string
	Codemap    string
	Frozen     string
	Generation string
}

func layout(name string) (Layout, error) {
	root, err := helper.FindLamboRoot(rootPath)
	if err != nil {
		return Layout{}, err
	}
	if !validName(name) {
		return Layout{}, fmt.Errorf("名称 %q 非法，需小写英文、数字及中间连字符或下划线", name)
	}
	dir := filepath.Join(root, "docs", "blueprints", name)
	return Layout{
		Root: root, Name: name,
		Contract:   filepath.Join(root, "docs", "contracts", name+".json"),
		Dir:        dir,
		Draft:      filepath.Join(dir, "draft.md"),
		Schema:     filepath.Join(dir, "schema.json"),
		Review:     filepath.Join(dir, "review.json"),
		Codemap:    filepath.Join(dir, "codemap.md"),
		Frozen:     filepath.Join(dir, "frozen.json"),
		Generation: filepath.Join(dir, "generation.json"),
	}, nil
}

func validName(value string) bool {
	if value == "" || strings.Contains(value, "..") || filepath.IsAbs(value) {
		return false
	}
	for i, r := range value {
		if r == '-' || r == '_' {
			if i == 0 {
				return false
			}
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			continue
		}
		return false
	}
	return true
}

// Frozen 是冻结快照：输入契约、派生 Schema、审核结论与工具版本共同构成可追溯基线。
// ContractRaw 保留原始 JSON，读取时用 UseNumber 重新解析，避免数字类型在往返后漂移。
type Frozen struct {
	Name         string          `json:"name"`
	Version      string          `json:"version"`
	ContractHash string          `json:"contractHash"`
	SchemaHash   string          `json:"schemaHash"`
	ToolVersion  string          `json:"toolVersion"`
	FrozenAt     string          `json:"frozenAt"`
	AuditPassed  bool            `json:"auditPassed"`
	ContractRaw  json.RawMessage `json:"contract"`
	Schema       contract.Schema `json:"schema"`
}

func (f Frozen) decodeContract() (*contract.Contract, error) {
	return contract.Decode(f.ContractRaw)
}

// Generation 是生成记录，定位输入版本、工具版本、命令与产物。
type Generation struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	ContractHash string   `json:"contractHash"`
	ToolVersion  string   `json:"toolVersion"`
	Command      string   `json:"command"`
	GeneratedAt  string   `json:"generatedAt"`
	Targets      []string `json:"targets"`
}

func hashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func writeJSON(path string, value interface{}) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0644)
}

func readJSON(path string, target interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

// stateOf 根据文件存在情况推断蓝图状态。
func stateOf(l Layout) State {
	if _, err := os.Stat(l.Frozen); err == nil {
		return StateFrozen
	}
	if _, err := os.Stat(l.Review); err == nil {
		return StateReview
	}
	if _, err := os.Stat(l.Draft); err == nil {
		return StateDraft
	}
	return StateMissing
}

// loadContract 读取并校验契约真源。
func loadContract(l Layout) (*contract.Contract, error) {
	return contract.Load(l.Contract)
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }
