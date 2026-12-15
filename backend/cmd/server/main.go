package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Edward-Jackie/lambo/backend/cmd/server/wire"
	platformdatabase "github.com/Edward-Jackie/lambo/backend/internal/platform/database"
	sysrepository "github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"github.com/Edward-Jackie/lambo/backend/pkg/http"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"go.uber.org/zap"
)

// defaultMigrationsDir 相对后端工作目录（go run ./cmd/server migrate 从 backend/ 执行）。
const defaultMigrationsDir = "migrations"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "init-db":
			if err := initializeDatabase(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case "seed-menu":
			if err := seedMenu(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case "migrate":
			if err := runMigrations(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case "exec-sql":
			// 由 lambo db init 调用：从 stdin 执行幂等种子脚本。
			if err := runExecSQL(os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		fmt.Fprintf(os.Stderr, "未知服务子命令 %q\n", os.Args[1])
		os.Exit(1)
	}
	path := flag.String("conf", "", "配置文件路径")
	flag.Parse()
	conf, err := config.Load(*path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// 启动前统一校验必填配置，缺项直接给出具体键名，避免带着半套配置启动。
	if err := config.Validate(conf); err != nil {
		fmt.Fprintln(os.Stderr, "配置校验失败：", err)
		os.Exit(1)
	}
	logger := log.NewLog(conf)

	app, cleanup, err := wire.NewWire(conf, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()
	logger.Info("服务已就绪", zap.String("host", "http://127.0.0.1:"+conf.GetString("http.port")))

	http.Run(app, fmt.Sprintf(":%d", conf.GetInt("http.port")))
}

// runMigrations 与 HTTP 服务共用配置加载、配置校验和数据库连接，只执行版本化迁移。
func runMigrations(args []string) error {
	flags := flag.NewFlagSet("migrate", flag.ContinueOnError)
	dir := flags.String("dir", defaultMigrationsDir, "迁移 SQL 目录，内含 <版本>_<名称>.up.sql")
	path := flags.String("conf", "", "配置文件路径")
	if err := flags.Parse(args); err != nil {
		return err
	}
	conf, err := config.Load(*path)
	if err != nil {
		return err
	}
	// 迁移是短命令，使用无输出 logger，避免额外创建日志文件。
	logger := &log.Logger{Logger: zap.NewNop()}
	db, cleanup, err := platformdatabase.NewScriptDb(conf, logger)
	if err != nil {
		return err
	}
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if *dir == defaultMigrationsDir {
		if err := sysrepository.CheckAccountUpgrade(ctx, db); err != nil {
			return err
		}
	}
	applied, err := platformdatabase.NewMigrationRunner(*dir).Run(ctx, db)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		fmt.Println("迁移已是最新，无新增版本")
		return nil
	}
	fmt.Printf("本次应用 %d 个迁移版本：\n", len(applied))
	for _, file := range applied {
		fmt.Println("  -", file)
	}
	return nil
}
