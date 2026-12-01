package contract

import (
	"fmt"
	"regexp"
)

// PageDef 由菜单所属模块声明组合页面，参与模块仍使用各自的接口权限。
type PageDef struct {
	Path      string   `json:"path"`
	RouteName string   `json:"routeName"`
	Component string   `json:"component"`
	Modules   []string `json:"modules,omitempty"`
}

var businessPath = regexp.MustCompile(`^/business/[a-zA-Z0-9_-]+(/[a-zA-Z0-9_-]+)*$`)
var routeIdentifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`)

func (p *PageDef) Validate(owner string) error {
	if p == nil {
		return nil
	}
	if !businessPath.MatchString(p.Path) || !businessPath.MatchString(p.Component) || !routeIdentifier.MatchString(p.RouteName) {
		return fmt.Errorf("page 需要合法的 routeName，以及 /business/ 下的静态 path 和组件标识（省略 .vue）")
	}
	seen := map[string]bool{owner: true}
	for _, name := range p.Modules {
		if !namePattern.MatchString(name) || seen[name] {
			return fmt.Errorf("page.modules 中的协作模块 %q 非法、重复或与所属模块相同", name)
		}
		seen[name] = true
	}
	return nil
}

func (p PageDef) ViewFile() string {
	return "frontend/apps/web-ele/src/views" + p.Component + ".vue"
}
