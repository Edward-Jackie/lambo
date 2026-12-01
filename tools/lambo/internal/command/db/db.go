package db

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/pkg/helper"
	"github.com/duke-git/lancet/v2/strutil"
	"github.com/spf13/cobra"
)

var rootPath, dsnFlag string
var dryRun, confirmNew bool

var CmdDB = &cobra.Command{
	Use: "db", Short: "数据库运维命令",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
}

var CmdSeed = &cobra.Command{
	Use:   "seed <名称>",
	Short: "执行生成模块的菜单初始化 SQL",
	Long: "按名称读取第三版菜单种子，通过当前项目后端的 IAM 校验与事务执行，无需启动服务。\n" +
		"旧库没有完整的种子历史，确认目标模块从未安装后可使用 --new。",
	Example: "lambo db seed category --dry-run",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSeed(cmd, args[0])
	},
}

func init() {
	CmdSeed.Flags().StringVar(&rootPath, "root", "", "Lambo 项目根目录；默认向上查找")
	CmdSeed.Flags().StringVar(&dsnFlag, "dsn", "", "PostgreSQL DSN；覆盖 LAMBO_POSTGRES_DSN 与配置文件的 DSN（配置取 APP_CONF 或 backend/config/local.yml）")
	CmdSeed.Flags().BoolVar(&dryRun, "dry-run", false, "只输出 SQL，不连接数据库")
	CmdSeed.Flags().BoolVar(&confirmNew, "new", false, "确认旧库从未安装该模块")
	CmdInit.Flags().StringVar(&initRootPath, "root", "", "Lambo 项目根目录；默认向上查找")
	CmdInit.Flags().StringVar(&initDSN, "dsn", "", "PostgreSQL DSN；覆盖 LAMBO_POSTGRES_DSN 与配置文件的 DSN（配置取 APP_CONF 或 backend/config/local.yml）")
	CmdDB.AddCommand(CmdSeed)
	CmdDB.AddCommand(CmdInit)
}

// initRootPath / initDSN 与 seed 共用同一取值策略，但独立绑定避免两套 FlagSet 互相覆盖。
var initRootPath, initDSN string

var CmdInit = &cobra.Command{
	Use:     "init",
	Short:   "运行迁移并初始化账号、权限和全部种子",
	Long:    "从空库完成版本化迁移、管理员与只读账号、IAM、部门岗位、字典与业务菜单初始化。复用后端配置，全程不监听 HTTP 端口。已初始化数据库可安全重复执行。",
	Example: "lambo db init",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		return runInit(cmd)
	},
}

// runInit 让目标项目自己的后端读取配置并完成迁移与种子，CLI 不再实现第二套配置解析。
func runInit(cmd *cobra.Command) error {
	root, err := helper.FindLamboRoot(initRootPath)
	if err != nil {
		return err
	}
	// 旧后端会把未知子命令当作启动 HTTP 服务；在运维入口缺失时提前退出。
	if _, err := os.Stat(filepath.Join(root, "backend", "cmd", "server", "init_db.go")); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("该项目后端尚未提供无监听 init-db 入口，请先同步数据库初始化模块；旧项目可使用它自带的 CLI 安装种子")
		}
		return err
	}
	return runBackend(cmd, root, initDSN, nil, "init-db")
}

func runBackend(cmd *cobra.Command, root, dsn string, input []byte, args ...string) error {
	command := append([]string{"-C", filepath.Join(root, "backend"), "run", "./cmd/server"}, args...)
	runner := exec.CommandContext(cmd.Context(), "go", command...)
	runner.Env = os.Environ()
	if path := os.Getenv("APP_CONF"); path != "" {
		// 子进程将切换到 backend，调用方提供的相对路径需预先锚定。
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		runner.Env = append(runner.Env, "APP_CONF="+abs)
	}
	if dsn != "" {
		runner.Env = append(runner.Env, "LAMBO_POSTGRES_DSN="+dsn)
	}
	runner.Stdin = bytes.NewReader(input)
	runner.Stdout, runner.Stderr = cmd.OutOrStdout(), cmd.ErrOrStderr()
	return runner.Run()
}

func runSeed(cmd *cobra.Command, name string) error {
	root, err := helper.FindLamboRoot(rootPath)
	if err != nil {
		return err
	}
	file, err := locateSeed(root, name)
	if err != nil {
		return err
	}
	script, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("读取 %s：%w", file, err)
	}
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "脚本 %s\n", file)
	if dryRun {
		fmt.Fprintf(out, "%s\n", script)
		return nil
	}
	script = bytes.TrimSpace(bytes.TrimPrefix(script, []byte{0xef, 0xbb, 0xbf}))
	header, _, _ := bytes.Cut(script, []byte("\n"))
	if string(bytes.TrimSpace(header)) != "-- Lambo 菜单种子 v3" {
		return fmt.Errorf("%s 不是第三版 Lambo 菜单种子，请用新版模板更新后再执行", file)
	}
	args := []string{"seed-menu"}
	if confirmNew {
		args = append(args, "-new")
	}
	if err := runBackend(cmd, root, dsnFlag, script, args...); err != nil {
		return fmt.Errorf("应用菜单种子 %s：%w", filepath.Base(file), err)
	}
	return nil
}

// locateSeed 拒绝两个域同名的脚本，避免把权限写入错误模块。
func locateSeed(root, name string) (string, error) {
	// 与 create 的 SnakeName 保持一致：先规范成结构体名再转下划线。
	snake := strutil.SnakeCase(strutil.UpperFirst(strutil.CamelCase(name)))
	var match string
	for _, domain := range []string{"business", "system"} {
		path := filepath.Join(root, "backend", "internal", domain, "seed", snake+".sql")
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			if match != "" {
				return "", fmt.Errorf("业务域和系统域均有 %s.sql，无法确定种子", snake)
			}
			match = path
		}
	}
	if match != "" {
		return match, nil
	}
	return "", fmt.Errorf("未找到菜单脚本 backend/internal/{business,system}/seed/%s.sql；先执行 lambo create frontend %s", snake, name)
}
