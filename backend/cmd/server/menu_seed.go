package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Edward-Jackie/lambo/backend/cmd/server/wire"
	sysrepository "github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"go.uber.org/zap"
)

const maxMenuSeedBytes = 1 << 20

func seedMenu(args []string) error {
	flags := flag.NewFlagSet("seed-menu", flag.ContinueOnError)
	confirmNew := flags.Bool("new", false, "确认旧库从未安装该模块")
	path := flags.String("conf", "", "配置文件路径")
	if err := flags.Parse(args); err != nil {
		return err
	}

	data, err := io.ReadAll(io.LimitReader(os.Stdin, maxMenuSeedBytes+1))
	if err != nil {
		return fmt.Errorf("读取菜单种子：%w", err)
	}
	if len(data) > maxMenuSeedBytes {
		return fmt.Errorf("菜单种子超过 1 MiB")
	}
	spec, err := parseMenuSeed(data)
	if err != nil {
		return err
	}
	conf, err := config.Load(*path)
	if err != nil {
		return err
	}
	logger := &log.Logger{Logger: zap.NewNop()}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	status, err := wire.ApplyMenuSeed(ctx, conf, logger, spec, *confirmNew)
	if err == nil {
		fmt.Println(status)
	}
	return err
}

func parseMenuSeed(data []byte) (sysrepository.MenuSeedDefinition, error) {
	var spec sysrepository.MenuSeedDefinition
	data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}))
	header, lines, _ := bytes.Cut(data, []byte("\n"))
	if string(bytes.TrimSpace(header)) != "-- Lambo 菜单种子 v3" {
		return spec, fmt.Errorf("需要第三版 Lambo 菜单种子，请更新旧生成文件")
	}
	definition, _, _ := bytes.Cut(lines, []byte("\n"))
	const definitionPrefix = "-- Lambo 菜单定义 "
	if !bytes.HasPrefix(definition, []byte(definitionPrefix)) {
		return spec, fmt.Errorf("菜单种子缺少模块定义")
	}

	if err := json.Unmarshal(definition[len(definitionPrefix):], &spec); err != nil {
		return spec, fmt.Errorf("解析菜单种子定义：%w", err)
	}
	return spec, nil
}
