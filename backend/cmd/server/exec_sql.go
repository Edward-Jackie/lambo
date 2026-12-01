package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	platformdatabase "github.com/Edward-Jackie/lambo/backend/internal/platform/database"
	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"go.uber.org/zap"
)

// execSQLMaxBytes 限制单个种子脚本大小，避免误把大文件当种子执行。
const execSQLMaxBytes = 4 << 20

// runExecSQL 从 stdin 读取一个幂等种子脚本并整体执行。
// 供 `lambo db init` 安装非 v3 格式的种子：部门岗位、系统字典与契约字典数据；
// 这些脚本含多语句与 DO 块，因此按单条多语句请求提交，而不是按分号拆分。
func runExecSQL(args []string) error {
	flags := flag.NewFlagSet("exec-sql", flag.ContinueOnError)
	path := flags.String("conf", "", "配置文件路径")
	if err := flags.Parse(args); err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, execSQLMaxBytes+1))
	if err != nil {
		return fmt.Errorf("读取 SQL 脚本：%w", err)
	}
	if len(data) > execSQLMaxBytes {
		return fmt.Errorf("SQL 脚本超过 %d 字节", execSQLMaxBytes)
	}
	script := strings.TrimSpace(string(data))
	if script == "" {
		return fmt.Errorf("SQL 脚本为空")
	}
	conf, err := config.Load(*path)
	if err != nil {
		return err
	}
	logger := &log.Logger{Logger: zap.NewNop()}
	db, cleanup, err := platformdatabase.NewDb(conf, logger)
	if err != nil {
		return err
	}
	defer cleanup()
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取数据库连接失败：%w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err := sqlDB.ExecContext(ctx, script); err != nil {
		return fmt.Errorf("执行种子脚本失败：%w", err)
	}
	return nil
}
