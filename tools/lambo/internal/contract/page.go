package contract

import (
	"fmt"
	"regexp"

	"github.com/duke-git/lancet/v2/strutil"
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

// MenuPage 返回组合页入口或按模块名生成的默认入口。
func (p *PageDef) MenuPage(owner string) PageDef {
	if p != nil {
		return *p
	}
	path := "/business/" + owner
	return PageDef{Path: path, RouteName: "Business" + strutil.UpperFirst(strutil.CamelCase(owner)), Component: path + "/index"}
}

// ValidateParentRoute 校验父目录名，并阻止页面将自己登记为上级。
func (p *PageDef) ValidateParentRoute(name, owner string) error {
	if name == "" {
		return nil
	}
	if !routeIdentifier.MatchString(name) {
		return fmt.Errorf("parentRouteName 需要有效的路由名称")
	}
	if p.MenuPage(owner).RouteName == name {
		return fmt.Errorf("parentRouteName 不能与当前页面路由名相同")
	}
	return nil
}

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
