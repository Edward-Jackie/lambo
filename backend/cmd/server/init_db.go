package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Edward-Jackie/lambo/backend/cmd/server/wire"
	"github.com/Edward-Jackie/lambo/backend/internal/platform/database"
	sysrepository "github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	sysservice "github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type seedFile struct {
	path string
	sql  string
	menu *sysrepository.MenuSeedDefinition
}

// 从当前后端的种子目录取文件；部门岗位与系统字典必需，自定义业务目录可缺省。
func collectSeedPlan(root string) ([]string, []string, error) {
	sql := []string{filepath.Join(root, "internal/system/repository/seed/dept_post.sql"), filepath.Join(root, "internal/system/repository/seed/dict_seed.sql")}
	menus := []string{}
	seen := map[string]bool{}
	for _, domain := range []string{"business", "system"} {
		dir := filepath.Join(root, "internal", domain, "seed")
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".sql") {
				continue
			}
			path := filepath.Join(dir, name)
			if strings.HasSuffix(name, "_dict.sql") {
				sql = append(sql, path)
				continue
			}
			if seen[name] {
				return nil, nil, fmt.Errorf("业务域和系统域均有菜单种子 %s", name)
			}
			seen[name] = true
			menus = append(menus, path)
		}
	}
	sort.Slice(menus, func(i, j int) bool { return filepath.Base(menus[i]) < filepath.Base(menus[j]) })
	return sql, menus, nil
}

func readSeed(path string, isMenu bool) (seedFile, error) {
	seed := seedFile{path: path}
	file, err := os.Open(path)
	if err != nil {
		return seed, err
	}
	defer file.Close()
	limit := int64(execSQLMaxBytes)
	if isMenu {
		limit = maxMenuSeedBytes
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return seed, err
	}
	if len(data) == 0 || int64(len(data)) > limit {
		return seed, fmt.Errorf("脚本为空或超过 %d 字节", limit)
	}
	if isMenu {
		spec, err := parseMenuSeed(data)
		if err != nil {
			return seed, err
		}
		seed.menu = &spec
	} else {
		seed.sql = strings.TrimSpace(string(data))
		if seed.sql == "" {
			return seed, fmt.Errorf("脚本为空")
		}
	}
	return seed, nil
}

func initializeDatabase(args []string) error {
	flags := flag.NewFlagSet("init-db", flag.ContinueOnError)
	confPath := flags.String("conf", "", "配置文件路径")
	root := flags.String("root", ".", "包含 migrations 和 internal 的后端目录")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("init-db 不接受位置参数")
	}
	conf, err := config.Load(*confPath)
	if err != nil {
		return err
	}
	sql, menus, err := collectSeedPlan(*root)
	if err != nil {
		return err
	}
	var plan []seedFile
	for i, path := range append(sql, menus...) {
		s, err := readSeed(path, i >= len(sql))
		if err != nil {
			return fmt.Errorf("读取种子 %s：%w", path, err)
		}
		plan = append(plan, s)
	}
	logger := &log.Logger{Logger: zap.NewNop()}
	db, closeDB, err := database.NewScriptDb(conf, logger)
	if err != nil {
		return err
	}
	defer closeDB()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if err := sysrepository.CheckAccountUpgrade(ctx, db); err != nil {
		return err
	}
	applied, err := database.NewMigrationRunner(filepath.Join(*root, "migrations")).Run(ctx, db)
	if err != nil {
		return err
	}
	fmt.Printf("本次应用 %d 个迁移版本。\n", len(applied))
	// 账号、IAM、字典和菜单在同一事务中发布；中途失败后安全重跑。
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := database.LockIAM(ctx, tx); err != nil {
			return err
		}
		repo := wire.NewIAMRepository(tx, logger)
		auth := sysrepository.NewAuthRepository(repo)
		ready, err := auth.IAMInitialized(ctx)
		if err != nil {
			return err
		}
		if !ready {
			if err = config.ValidateBootstrap(conf); err != nil {
				return fmt.Errorf("首次初始化账号：%w", err)
			}
		}
		// 显式初始化只在空 IAM 下创建账号，之后尊重改密、禁用、删除或撤销授权。
		conf.Set("bootstrap.enabled", !ready)
		conf.Set("data.auto_migrate", false)
		if _, err = sysservice.NewAuthService(auth, conf); err != nil {
			return err
		}
		for _, s := range plan {
			if s.menu == nil {
				err = database.ExecScript(ctx, tx, s.sql)
			} else {
				_, err = repo.ApplyMenuSeed(ctx, *s.menu, false)
			}
			if err != nil {
				return fmt.Errorf("应用种子 %s：%w", s.path, err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("数据库初始化完成：账号及 IAM 已就绪，已处理 %d 个 SQL 种子和 %d 个菜单。\n", len(sql), len(menus))
	return nil
}
