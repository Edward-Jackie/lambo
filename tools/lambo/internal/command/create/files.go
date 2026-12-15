package create

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"github.com/Edward-Jackie/lambo/tools/lambo/internal/contract"
	"github.com/Edward-Jackie/lambo/tools/lambo/tpl"
)

type outputFile struct {
	Path string
	Data []byte
}

// checkRouteName 避免不同拼写生成相同的 Vben 路由名称。
func checkRouteName(root string, spec Spec) error {
	base := filepath.Join(root, "frontend/apps/web-ele/src/router/routes/modules")
	target := filepath.Join(base, "business", spec.Name+".ts")
	page := spec.MenuPage()
	namePattern := regexp.MustCompile(`\bname\s*:\s*['"]` + regexp.QuoteMeta(page.RouteName) + `['"]`)
	pathPattern := regexp.MustCompile(`\bpath\s*:\s*['"]` + regexp.QuoteMeta(page.Path) + `['"]`)
	componentPattern := regexp.MustCompile(`['"]#/views` + regexp.QuoteMeta(page.Component) + `\.vue['"]`)
	return filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if entry.IsDir() || path == target || filepath.Ext(path) != ".ts" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if spec.Page != nil && componentPattern.Match(data) {
			return fmt.Errorf("组合页面组件 %s 已由 %s 登记", page.Component, path)
		}
		if namePattern.Match(data) || pathPattern.Match(data) {
			return fmt.Errorf("路由名称 %s 或路径 %s 已由 %s 使用", page.RouteName, page.Path, path)
		}
		return nil
	})
}

// checkPageInputs 在生成阶段核对手写组合页及其参与契约。
func checkPageInputs(root string, spec Spec) error {
	if err := spec.Page.Validate(spec.Name); err != nil {
		return err
	}
	if spec.Page == nil {
		return nil
	}
	path := spec.Page.ViewFile()
	if err := safePath(root, path); err != nil {
		return err
	}
	if info, err := os.Stat(filepath.Join(root, path)); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("组合页面缺少组件 %s", path)
	}
	for _, name := range spec.Page.Modules {
		rel := "docs/contracts/" + name + ".json"
		if err := safePath(root, rel); err != nil {
			return err
		}
		c, err := contract.Load(filepath.Join(root, rel))
		if err != nil {
			return fmt.Errorf("组合页面参与模块 %s：%w", name, err)
		}
		if c.Name != name {
			return fmt.Errorf("组合页面参与契约 %s 的名称为 %s", name, c.Name)
		}
	}
	return nil
}

func renderFiles(kind string, data templateData) ([]outputFile, error) {
	if kind == "backend" || kind == "all" || kind == "service" {
		for _, field := range data.Fields {
			if field.ReadOnly && field.Required && !field.HasDefault() {
				return nil, fmt.Errorf("只读必填字段 %s 需要显式默认值；计算字段请先接入手写创建逻辑", field.Name)
			}
		}
	}
	kinds := []string{kind}
	if data.Domain == "" {
		// 未显式声明域时按业务区输出，避免手工构造的 Spec 生成空目录。
		data.Domain = "business"
	}
	if kind == "backend" || kind == "all" {
		kinds = []string{"model", "repository", "service", "handler"}
	}
	if kind == "all" {
		kinds = append(kinds, "frontend")
	}
	files := []outputFile{}
	for _, current := range kinds {
		paths := [][2]string{}
		if current == "frontend" || current == "page" {
			src := "frontend/apps/web-ele/src/"
			if current == "frontend" {
				paths = append(paths, [2]string{"frontend/api.ts.tpl", src + "api/business/" + data.Name + ".ts"})
				if data.Page == nil {
					view := src + "views/business/" + data.Name + "/"
					paths = append(paths, [2]string{"frontend/data.ts.tpl", view + "data.ts"}, [2]string{"frontend/form.vue.tpl", view + "form.vue"}, [2]string{"frontend/index.vue.tpl", view + "index.vue"})
				}
			}
			paths = append(paths, [2]string{"frontend/route.ts.tpl", src + "router/routes/modules/business/" + data.Name + ".ts"}, [2]string{"create/menu.sql.tpl", "backend/internal/" + data.Domain + "/seed/" + data.SnakeName() + ".sql"})
		} else {
			paths = [][2]string{{"create/" + current + ".tpl", "backend/internal/" + data.Domain + "/" + current + "/" + data.SnakeName() + ".go"}}
		}
		for _, pair := range paths {
			source, err := tpl.CreateTemplateFS.ReadFile(pair[0])
			if err != nil {
				return nil, err
			}
			if templatePath != "" {
				path := filepath.Join(templatePath, filepath.FromSlash(pair[0]))
				custom, err := os.ReadFile(path)
				if err == nil {
					source = custom
				} else if !os.IsNotExist(err) {
					return nil, fmt.Errorf("读取自定义模板：%w", err)
				}
			}
			t, err := template.New(pair[0]).Funcs(template.FuncMap{"json": jsonValue, "sql": sqlQuote}).Option("missingkey=error").Parse(string(source))
			if err != nil {
				return nil, fmt.Errorf("解析模板 %s：%w", pair[0], err)
			}
			var rendered bytes.Buffer
			if err := t.Execute(&rendered, data); err != nil {
				return nil, fmt.Errorf("执行模板 %s：%w", pair[0], err)
			}
			content := rendered.Bytes()
			if strings.HasSuffix(pair[1], ".go") {
				content, err = format.Source(content)
				if err != nil {
					return nil, fmt.Errorf("生成 Go 语法错误 %s：%w", pair[1], err)
				}
			}
			files = append(files, outputFile{Path: pair[1], Data: content})
		}
	}
	return files, nil
}

const (
	newFile      = "新增"
	sameFile     = "一致"
	conflictFile = "冲突"
)

// 生成器和本地配置器共享同一套判断，不以页面传来的状态决定写入。
func inspectFiles(root string, files []outputFile, check bool, report func(outputFile, string, []byte)) ([]outputFile, error) {
	var pending []outputFile
	var problems []error
	for _, file := range files {
		if err := safePath(root, file.Path); err != nil {
			return nil, err
		}
		path := filepath.Join(root, file.Path)
		if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("目标不是普通文件 %s", file.Path)
		}
		existing, err := os.ReadFile(path)
		state := newFile
		switch {
		case err == nil && bytes.Equal(existing, file.Data):
			state = sameFile
		case err == nil:
			state = conflictFile
			problems = append(problems, fmt.Errorf("%s 已有不同内容，请手动合并或调整名称", file.Path))
		case os.IsNotExist(err):
			pending = append(pending, file)
			if check {
				problems = append(problems, fmt.Errorf("缺少生成文件 %s", file.Path))
			}
		default:
			return nil, fmt.Errorf("读取目标 %s：%w", file.Path, err)
		}
		report(file, state, existing)
	}
	return pending, errors.Join(problems...)
}

func publishFiles(root string, files []outputFile, preview, check bool, out io.Writer) error {
	pending, err := inspectFiles(root, files, check, func(file outputFile, state string, _ []byte) {
		if state == conflictFile {
			state += "（保留原文件）"
		}
		fmt.Fprintf(out, "%s %s\n", state, file.Path)
		if preview {
			fmt.Fprintf(out, "--- %s ---\n%s\n", file.Path, file.Data)
		}
	})
	if err != nil || preview || check {
		return err
	}
	return writeNewFiles(root, pending)
}

// 仅以独占创建写入，任一文件失败时撤销本批新建的文件。
func writeNewFiles(root string, pending []outputFile) (err error) {
	created := []string{}
	defer func() {
		if err != nil {
			for _, path := range created {
				if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
					err = errors.Join(err, fmt.Errorf("撤销新文件 %s：%w", path, removeErr))
				}
			}
		}
	}()
	for _, file := range pending {
		if err := safePath(root, file.Path); err != nil {
			return err
		}
		path := filepath.Join(root, file.Path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		// 再检查一次新建目录，拒绝经过符号链接写到项目之外。
		if err := safePath(root, file.Path); err != nil {
			return err
		}
		handle, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return fmt.Errorf("独占创建 %s：%w", file.Path, err)
		}
		created = append(created, path)
		_, writeErr := handle.Write(file.Data)
		closeErr := handle.Close()
		if err := errors.Join(writeErr, closeErr); err != nil {
			return fmt.Errorf("写入 %s：%w", file.Path, err)
		}
	}
	return nil
}

func safePath(root, relative string) error {
	if filepath.IsAbs(relative) || !filepath.IsLocal(relative) {
		return fmt.Errorf("拒绝项目外路径 %s", relative)
	}
	current := root
	for _, part := range strings.Split(filepath.FromSlash(relative), string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("目标路径包含符号链接：%s", current)
		}
	}
	return nil
}
