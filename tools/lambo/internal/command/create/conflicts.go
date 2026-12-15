package create

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

const (
	apiPathPrefix    = "API 路径 "
	permissionPrefix = "权限码 "
)

// Go 标识按包检查，路由和权限在整个服务内唯一。
func declarationKey(dir, name string) string {
	if strings.HasPrefix(name, apiPathPrefix) || strings.HasPrefix(name, permissionPrefix) {
		return name
	}
	return dir + "/" + name
}

// 先核对同一批次的声明，再按目录扫描已存在的代码。每份源码只解析一次。
func checkGoConflicts(root string, files []outputFile) error {
	targets := make(map[string]string)
	dirs := make(map[string]bool)
	paths := make(map[string]bool)
	for _, file := range files {
		if paths[file.Path] {
			return fmt.Errorf("批量生成目标路径重复：%s", file.Path)
		}
		paths[file.Path] = true
		if filepath.Ext(file.Path) != ".go" {
			continue
		}
		if err := safePath(root, file.Path); err != nil {
			return err
		}
		names, err := goDeclarations(file.Path, file.Data)
		if err != nil {
			return err
		}
		dir := filepath.Dir(file.Path)
		for name := range names {
			key := declarationKey(dir, name)
			if other, ok := targets[key]; ok {
				return fmt.Errorf("%s 在 %s 与 %s 中重复", name, other, file.Path)
			}
			targets[key] = file.Path
		}
		dirs[dir] = true
		if filepath.Base(dir) == "handler" {
			for _, domain := range []string{"business", "system"} {
				dirs[filepath.Join("backend", "internal", domain, "handler")] = true
				dirs[filepath.Join("backend", "internal", domain, "model")] = true
			}
			dirs[filepath.Join("backend", "cmd", "server", "wire")] = true
			dirs[filepath.Join("backend", "internal", "platform", "httpserver")] = true
		}
	}
	for dir := range dirs {
		if err := checkGoDir(root, dir, targets, paths); err != nil {
			return err
		}
	}
	return nil
}

func checkGoDir(root, dir string, targets map[string]string, paths map[string]bool) error {
	if err := safePath(root, dir); err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() || paths[filepath.ToSlash(path)] || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			continue
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("拒绝读取非普通文件 %s", path)
		}
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		existing, err := goDeclarations(path, data)
		if err != nil {
			return err
		}
		for name := range existing {
			target, found := targets[declarationKey(dir, name)]
			if found {
				return fmt.Errorf("%s 已由 %s 使用，拒绝生成 %s", name, path, target)
			}
		}
	}
	return nil
}

func goDeclarations(path string, data []byte) (map[string]bool, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, data, 0)
	if err != nil {
		return nil, fmt.Errorf("解析 Go 声明 %s：%w", path, err)
	}
	names := make(map[string]bool)
	values := make(map[string]string)
	for _, declaration := range file.Decls {
		switch value := declaration.(type) {
		case *ast.FuncDecl:
			if value.Recv == nil {
				names["Go 标识 "+value.Name.Name] = true
			}
		case *ast.GenDecl:
			for _, spec := range value.Specs {
				switch value := spec.(type) {
				case *ast.TypeSpec:
					names["Go 标识 "+value.Name.Name] = true
				case *ast.ValueSpec:
					for i, name := range value.Names {
						if name.Name == "_" {
							continue
						}
						names["Go 标识 "+name.Name] = true
						if i < len(value.Values) {
							if literal, ok := routeString(value.Values[i], values); ok {
								values[name.Name] = literal
								if strings.HasSuffix(name.Name, "APIPath") {
									names[apiPathPrefix+literal] = true
								}
								if strings.Contains(name.Name, "Permission") && strings.Contains(literal, ":") {
									names[permissionPrefix+literal] = true
								}
							}
						}
					}
				}
			}
		}
	}
	collectGoRoutes(file, values, names)
	return names, nil
}
