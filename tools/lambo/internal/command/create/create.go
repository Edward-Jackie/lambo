package create

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/pkg/helper"
	"github.com/spf13/cobra"
)

var rootPath, schemaPath, templatePath string
var dryRun, checkOnly bool

var CmdCreate = &cobra.Command{
	Use: "create", Short: "生成后端分层组件或 Vben Element Plus 业务页面",
	Long: `生成后端分层组件、Vben 页面和菜单。使用 studio 可在本机配置字段、导出清单和预览生成结果。
字段用 widget 选择 input、textarea、number、select、radio、checkbox、tree、date、datetime、image、file 或 editor。
启用 search 后，queryType 可按类型配置 eq、ne、like、gt、gte、lt、lte 或日期区间 between。
日期和日期时间使用字符串，区间查询传入字段名加 Start、End，包含两个边界。附件字段保存系统文件编号。
完整模块带批量删除、Excel 模板、仅新增导入和筛选导出。导入及模板使用 import 权限，导出使用 export 权限，批删复用 delete 权限。`,
	Example: `  lambo create studio
  lambo create batch --schema modules.json --dry-run
  lambo create all category --schema tools/lambo/examples/category.json --check`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
}

func init() {
	CmdCreate.PersistentFlags().StringVar(&rootPath, "root", "", "Lambo 项目根目录；默认向上查找")
	CmdCreate.PersistentFlags().StringVar(&schemaPath, "schema", "", "字段定义 JSON；省略时生成名称字段示例")
	CmdCreate.PersistentFlags().StringVarP(&templatePath, "tpl-path", "t", "", "自定义模板目录（可只替换部分模板）")
	CmdCreate.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "预览文件内容，不写入磁盘")
	CmdCreate.PersistentFlags().BoolVar(&checkOnly, "check", false, "只检查产物是否与模板一致，不写入磁盘")
	for _, kind := range []string{"handler", "service", "repository", "model", "backend", "frontend", "all"} {
		kind := kind
		CmdCreate.AddCommand(&cobra.Command{
			Use: kind + " <名称>", Short: "生成 " + kind,
			Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error { return runCreate(cmd, kind, args[0]) },
		})
	}
}

func runCreate(cmd *cobra.Command, kind, name string) error {
	if dryRun && checkOnly {
		return fmt.Errorf("--dry-run 和 --check 不能同时使用")
	}
	root, err := helper.FindLamboRoot(rootPath)
	if err != nil {
		return err
	}
	spec, err := loadSpec(name, schemaPath)
	if err != nil {
		return err
	}
	return generate(root, kind, spec, dryRun, checkOnly, cmd.OutOrStdout())
}

// GenerateFromSpec 供蓝图链路调用：只接收已冻结契约派生出的 Spec。
func GenerateFromSpec(root, kind string, spec Spec, preview, check bool, out io.Writer) error {
	return generate(root, kind, spec, preview, check, out)
}

// generate 是生成器的公共入口，供 create 命令与蓝图链路复用。
// 蓝图链路只传入已冻结契约派生的 Spec，不会绕过冻结校验。
func generate(root, kind string, spec Spec, preview, check bool, out io.Writer) error {
	files, err := prepareFiles(root, kind, []Spec{spec})
	if err != nil {
		return err
	}
	if err := publishFiles(root, files, preview, check, out); err != nil {
		return err
	}
	if !preview && !check {
		fmt.Fprintln(out, "生成完成。已有手写文件不会覆盖。")
		printIntegration(out, kind, spec)
	}
	return nil
}

func printIntegration(out io.Writer, kind string, spec Spec) {
	if kind == "backend" || kind == "all" {
		fmt.Fprintf(out, "后端：已生成到 backend/internal/%s/{model,repository,service,handler}；注入 GORM 数据库并迁移 model.%s；装配后调用 %sHandler.RegisterRoutes(router, authorize) 注册 CRUD 与权限检查。\n", spec.Domain, spec.StructName(), spec.LowerName())
		fmt.Fprintf(out, "菜单注册：在 Wire 的 provideMenuCatalog 中加入 %sMenuRegistration()。\n", spec.StructName())
	}
	if kind == "frontend" || kind == "all" {
		fmt.Fprintf(out, "前端路由：%s；接口契约：%s。\n", spec.MenuPage().Path, spec.API)
		fmt.Fprintf(out, "菜单脚本：backend/internal/%s/seed/%s.sql；执行 lambo db seed %s 后菜单与按钮权限才写入数据库（否则接口 403、按钮全隐藏）。\n", spec.Domain, spec.SnakeName(), spec.Name)
	}
}

// 单个模块和批量生成先完成全量预检，所有产物交给同一次发布处理。
func prepareFiles(root, kind string, specs []Spec) ([]outputFile, error) {
	module, err := helper.ReadModulePath(filepath.Join(root, "backend"))
	if err != nil {
		return nil, err
	}
	var files []outputFile
	for _, spec := range specs {
		if err := spec.validateScope(); err != nil {
			return nil, err
		}
		if kind == "frontend" || kind == "all" || kind == "page" {
			if err := checkPageInputs(root, spec); err != nil {
				return nil, err
			}
			if err := checkRouteName(root, spec); err != nil {
				return nil, err
			}
		}
		generated, err := renderFiles(kind, templateData{Spec: spec, Module: module})
		if err != nil {
			return nil, fmt.Errorf("生成模块 %s：%w", spec.Name, err)
		}
		files = append(files, generated...)
	}
	if err := checkGoConflicts(root, files); err != nil {
		return nil, err
	}
	return files, nil
}
