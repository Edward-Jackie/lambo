package blueprint

import (
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
	"github.com/spf13/cobra"
)

//go:embed preview.html
var previewHTML string

var previewTemplate = template.Must(template.New("preview").Funcs(template.FuncMap{
	"subjectKind": subjectKind,
	"flowKind":    flowKind,
	"join":        strings.Join,
}).Parse(previewHTML))

type previewView struct {
	Contract *contract.Contract
	Schema   contract.Schema
	Released *releaseRecord
	Diff     contract.Diff
	Audit    contract.Audit
}

func subjectKind(kind string) string {
	switch kind {
	case "primary":
		return "业务主体"
	case "actor":
		return "执行角色"
	case "related":
		return "关联主体"
	}
	return kind
}

func flowKind(kind string) string {
	switch kind {
	case "main":
		return "主流程"
	case "branch":
		return "条件分支"
	case "denied":
		return "拒绝或失败"
	case "recovery":
		return "恢复或回退"
	}
	return kind
}

func writePreview(l Layout, c *contract.Contract, schema contract.Schema, released *releaseRecord, diff contract.Diff) error {
	dir := filepath.Dir(l.Preview)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建预览目录：%w", err)
	}
	file, err := os.CreateTemp(dir, ".draft-*.html")
	if err != nil {
		return fmt.Errorf("创建预览：%w", err)
	}
	defer os.Remove(file.Name())
	view := previewView{Contract: c, Schema: schema, Released: released, Diff: diff, Audit: reviewRelease(c, released, diff)}
	renderErr := previewTemplate.Execute(file, view)
	if err := errors.Join(renderErr, file.Close()); err != nil {
		return fmt.Errorf("生成设计预览：%w", err)
	}
	if err := os.Rename(file.Name(), l.Preview); err != nil {
		return fmt.Errorf("写入设计预览：%w", err)
	}
	return nil
}

func runPreview(cmd *cobra.Command, args []string) error {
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
	if err := writePreview(l, c, c.Derive(), released, diff); err != nil {
		return err
	}
	return showPreview(cmd, l.Preview)
}

func showPreview(cmd *cobra.Command, path string) error {
	fmt.Fprintf(cmd.OutOrStdout(), "本地设计预览：%s\n", path)
	open, err := cmd.Flags().GetBool("open")
	if err != nil || !open {
		return err
	}
	var opener string
	switch runtime.GOOS {
	case "darwin":
		opener = "open"
	case "linux":
		opener = "xdg-open"
	default:
		return fmt.Errorf("当前系统请从浏览器打开 %s", path)
	}
	if err := exec.CommandContext(cmd.Context(), opener, path).Run(); err != nil {
		return fmt.Errorf("打开本地预览 %s：%w", path, err)
	}
	return nil
}
