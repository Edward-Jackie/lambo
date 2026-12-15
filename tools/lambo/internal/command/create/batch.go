package create

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/pkg/helper"
	"github.com/spf13/cobra"
)

func init() {
	CmdCreate.AddCommand(&cobra.Command{
		Use: "batch --schema <清单.json>", Short: "预检并一次生成多个模块的前后端与菜单",
		Example: "lambo create batch --schema modules.json --dry-run",
		Long: `清单中 modules 为字段定义数组，每个模块都需要 name。例如
{"modules":[{"name":"product","fields":[{"name":"name","type":"string","label":"商品名"}]},{"name":"supplier","fields":[{"name":"name","type":"string","label":"供应商"}]}]}
可通过 lambo create studio 编辑并导出清单。发现冲突时整批停止，已有文件不会被覆盖。`,
		Args: cobra.NoArgs, RunE: runBatch,
	})
}

func runBatch(cmd *cobra.Command, _ []string) error {
	if schemaPath == "" {
		return fmt.Errorf("请用 --schema 指定含 modules 的批量清单")
	}
	if dryRun && checkOnly {
		return fmt.Errorf("--dry-run 和 --check 不能同时使用")
	}
	root, err := helper.FindLamboRoot(rootPath)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("读取批量清单：%w", err)
	}
	specs, err := decodeBatch(data)
	if err != nil {
		return err
	}
	files, err := prepareFiles(root, "all", specs)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if err := publishFiles(root, files, dryRun, checkOnly, out); err != nil {
		return err
	}
	fmt.Fprintf(out, "共 %d 个模块，%d 个产物。\n", len(specs), len(files))
	if !dryRun && !checkOnly {
		for _, spec := range specs {
			printIntegration(out, "all", spec)
		}
	}
	return nil
}

// 清单只接受内联字段定义，避免网页传入任意文件路径。
func decodeBatch(data []byte) ([]Spec, error) {
	var manifest struct {
		Modules []json.RawMessage `json:"modules"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return nil, fmt.Errorf("解析批量清单：%w", err)
	}
	if decoder.Decode(new(any)) != io.EOF || len(manifest.Modules) == 0 {
		return nil, fmt.Errorf("请提供一个含非空 modules 数组的 JSON 对象")
	}
	seen := make(map[string]string)
	specs := make([]Spec, 0, len(manifest.Modules))
	for i, raw := range manifest.Modules {
		var id struct{ Name string }
		if err := json.Unmarshal(raw, &id); err != nil || id.Name == "" {
			return nil, fmt.Errorf("第 %d 个模块需要提供 name", i+1)
		}
		spec, err := decodeSpec(id.Name, raw)
		if err != nil {
			return nil, fmt.Errorf("第 %d 个模块 %s：%w", i+1, id.Name, err)
		}
		page := spec.MenuPage()
		for _, key := range []string{
			"模块名 " + spec.Name, "表名 " + spec.SnakeName(), "权限前缀 " + spec.Permission, "接口路径 " + spec.API,
			"路由名称 " + page.RouteName, "页面路径 " + page.Path, "页面组件 " + page.Component,
		} {
			if previous, ok := seen[key]; ok {
				return nil, fmt.Errorf("模块 %s 与 %s 的%s 重复", spec.Name, previous, key)
			}
			seen[key] = spec.Name
		}
		specs = append(specs, spec)
	}
	return specs, nil
}
