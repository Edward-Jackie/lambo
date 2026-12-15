package repository

import (
	"context"
	"crypto/md5"
	"fmt"
	"sort"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
)

// seedButton 把权限码与中文按钮名一起交给菜单创建逻辑，
// 让流程动作等非标准按钮也能随种子入库并授予管理员。
type seedButton struct {
	Code  string
	Label string
}

const (
	iamBootstrapKey  = "rbac-v1"
	menuSeedFreshKey = "menu-seed-fresh-v3"
)

// MenuSeedDefinition 是生成器和后端运维命令共用的种子身份。
type MenuSeedDefinition struct {
	ParentRouteName string `json:"parentRouteName,omitempty"`
	Domain          string `json:"domain"`
	Name            string `json:"name"`
	Title           string `json:"title"`
	RouteName       string `json:"routeName"`
	Permission      string `json:"permission"`
	Path            string `json:"path,omitempty"`
	Component       string `json:"component,omitempty"`
}

func iamMarked(tx *gorm.DB, key string) (bool, error) {
	var count int64
	err := tx.Model(&model.IAMMigration{}).Where(&model.IAMMigration{Key: key}).Count(&count).Error
	return count > 0, err
}

// ApplyMenuSeed 由持有数据库凭据的运维命令调用，使用 IAM 的事务、目录和菜单校验。
func (r *Repository) ApplyMenuSeed(ctx context.Context, spec MenuSeedDefinition, confirmNew bool) (string, error) {
	if (spec.Domain != "business" && spec.Domain != "system") || !iamCodePattern.MatchString(spec.Name) || !iamCodePattern.MatchString(spec.RouteName) || spec.Title == "" || spec.Permission == "" {
		return "", iamInvalid("菜单种子定义无效")
	}
	if spec.ParentRouteName != "" && (!iamCodePattern.MatchString(spec.ParentRouteName) || spec.ParentRouteName == spec.RouteName) {
		return "", iamInvalid("菜单上级路由名称无效")
	}
	hash := fmt.Sprintf("%x", md5.Sum([]byte("menu-seed:"+spec.Domain+":"+spec.Name)))
	key := "menu-seed-v3:" + hash
	path, component := spec.Path, spec.Component
	if path == "" && component == "" {
		path = "/business/" + spec.Name
		component = path + "/index"
	} else if !validSeedPath(path) || !validSeedPath(component) {
		return "", iamInvalid("菜单种子的 path 与 component 必须是 /business/ 下成对的静态路径")
	}
	// 页面权限固定为 <permission>:query；其余按钮权限（含流程动作、文件上传/下载
	// 等非标准权限码）全部从模块注册目录读取，不硬编码成 query/create/update/delete。
	pageCode := spec.Permission + ":query"
	registration, registered := r.menuCatalog.Registrations[component]
	if spec.Path != "" && !registered {
		return "", iamInvalid(fmt.Sprintf("组合页面组件 %s 尚未在 Wire 注册", component))
	}
	allCodes := []string{pageCode}
	buttons := make([]seedButton, 0)
	if registered {
		if _, ok := registration.Permissions[pageCode]; !ok {
			return "", iamInvalid("菜单页面权限与已注册模块不一致")
		}
		standardLabels := map[string]string{
			spec.Permission + ":create": "新增",
			spec.Permission + ":update": "编辑",
			spec.Permission + ":delete": "删除",
			spec.Permission + ":import": "导入",
			spec.Permission + ":export": "导出",
		}
		for code, label := range registration.Permissions {
			if code == pageCode {
				continue
			}
			// 协作模块已有自己的查询入口，组合页只安装本页拥有的权限。
			if strings.HasSuffix(code, ":query") {
				return "", iamInvalid(fmt.Sprintf("查询权限 %s 应在所属模块注册；组合页的协作模块分别授权", code))
			}
			if name, ok := standardLabels[code]; ok {
				label = name
			}
			if label == "" {
				label = code
			}
			buttons = append(buttons, seedButton{Code: code, Label: label})
		}
		priority := func(code string) int {
			switch code {
			case spec.Permission + ":create":
				return 0
			case spec.Permission + ":update":
				return 1
			case spec.Permission + ":delete":
				return 2
			default:
				return 3
			}
		}
		sort.SliceStable(buttons, func(i, j int) bool {
			pi, pj := priority(buttons[i].Code), priority(buttons[j].Code)
			if pi != pj {
				return pi < pj
			}
			return buttons[i].Code < buttons[j].Code
		})
		for _, button := range buttons {
			allCodes = append(allCodes, button.Code)
		}
	}
	status := "菜单已安装，保留现有菜单及授权"
	err := r.withIAMLock(ctx, func(tx *gorm.DB) error {
		initialized, err := iamMarked(tx, iamBootstrapKey)
		if err != nil {
			return err
		}
		if !initialized {
			return iamInvalid("请先完成 IAM 初始化")
		}
		applied, err := iamMarked(tx, key)
		if err != nil {
			return err
		}
		if spec.Path != "" {
			// 检查已有菜单的实际绑定。保留管理员授权和删除决定，入口变更须显式迁移。
			var current []model.SystemMenu
			if err := tx.Where("kind = ? AND permission = ?", model.MenuPage, pageCode).Find(&current).Error; err != nil {
				return err
			}
			for _, m := range current {
				if textValue(m.Path) != path || textValue(m.RouteName) != spec.RouteName || textValue(m.Component) != component {
					return iamConflict(fmt.Sprintf("菜单 %s 的现有入口与契约不一致，请核对菜单 ID %d 并显式迁移路由路径、名称和组件", pageCode, m.ID))
				}
			}
		}
		// 已安装的模块仅补一次新版按钮，保留用户删除页面、停用按钮和手工撤权的决定。
		if registered && spec.Path == "" {
			changed, err := r.seedExcelButtons(tx, "menu-xlsx-v1:"+hash, component, spec.Permission, registration.Permissions)
			if err != nil {
				return err
			}
			if changed {
				status = "已补齐导入导出按钮，已有授权保留，请重新登录"
			}
		}
		if applied {
			return nil
		}
		// 系统骨架自 rbac-v1 起已包含这些模块，即便管理员后来删除，也保留原决策。
		if isBootstrapMenu(spec) {
			return tx.Create(&model.IAMMigration{Key: key}).Error
		}
		menus, err := allMenus(tx)
		if err != nil {
			return err
		}
		for _, menu := range menus {
			if menu.Kind == model.MenuPage && textValue(menu.Component) == component && textValue(menu.Permission) == pageCode {
				return tx.Create(&model.IAMMigration{Key: key}).Error
			}
		}
		for _, menu := range menus {
			if textValue(menu.Path) == path || textValue(menu.RouteName) == spec.RouteName || textValue(menu.Component) == component || containsCode(allCodes, textValue(menu.Permission)) {
				return iamConflict(fmt.Sprintf("菜单种子与现有菜单 ID %d 冲突", menu.ID))
			}
		}
		oldMarker, err := iamMarked(tx, "menu-seed:"+hash)
		if err != nil {
			return err
		}
		fresh, err := iamMarked(tx, menuSeedFreshKey)
		if err != nil {
			return err
		}
		if !confirmNew && (oldMarker || !fresh) {
			return iamConflict("无法确认旧库中该模块从未安装，已保留现有授权状态。确认是首次安装后使用 --new")
		}
		if !registered {
			return iamInvalid("请先在 Wire 注册该模块的菜单组件与权限")
		}
		if len(menus)+1+len(buttons) > maxIAMMenus {
			return iamConflict(fmt.Sprintf("安装后菜单将超过 %d 项上限", maxIAMMenus))
		}
		var admin model.SystemRole
		if err := tx.Where("code = ? AND enabled", model.RoleAdmin).First(&admin).Error; err != nil {
			return fmt.Errorf("查找启用的管理员角色：%w", err)
		}
		if err := upgradeIAMSequences(tx); err != nil {
			return err
		}
		parentID, err := seedParent(tx, menus, spec, admin.ID)
		if err != nil {
			return err
		}
		icon := "lucide:folder"
		page := model.SystemMenu{
			Name: spec.Title, Kind: model.MenuPage, ParentId: float64(parentID), Enabled: true,
			RouteName: &spec.RouteName, Path: &path, Component: &component, Permission: &pageCode, Icon: &icon,
		}
		if err := r.createSeedMenus(tx, &page, buttons, admin.ID); err != nil {
			return err
		}
		if err := ensureManager(tx); err != nil {
			return err
		}
		if err := revokeRole(tx, admin.ID); err != nil {
			return err
		}
		if err := tx.Create(&model.IAMMigration{Key: key}).Error; err != nil {
			return err
		}
		status = "已安装菜单并授予管理员权限，请重新登录"
		return nil
	})
	return status, err
}

func validSeedPath(value string) bool {
	return strings.HasPrefix(value, "/business/") && iamPathPattern.MatchString(value) && !strings.Contains(value, "//") && !strings.HasSuffix(value, "/")
}

func isBootstrapMenu(spec MenuSeedDefinition) bool {
	switch spec.Domain {
	case "business":
		return spec.Name == "category"
	case "system":
		return spec.Name == "system-user" || spec.Name == "system-role" || spec.Name == "system-menu"
	}
	return false
}

func containsCode(codes []string, value string) bool {
	for _, code := range codes {
		if value == code {
			return true
		}
	}
	return false
}

func (r *Repository) createSeedMenus(tx *gorm.DB, page *model.SystemMenu, buttons []seedButton, adminID uint64) error {
	insert := func(item *model.SystemMenu) error {
		if err := r.validateMenu(tx, item); err != nil {
			return err
		}
		return persistSystemMenu(tx, item)
	}
	if err := insert(page); err != nil {
		return err
	}
	grants := []model.RoleMenu{{RoleID: adminID, MenuID: page.ID}}
	for _, item := range buttons {
		code := item.Code
		button := model.SystemMenu{Name: item.Label, Kind: model.MenuButton, ParentId: float64(page.ID), Permission: &code, Enabled: true}
		if err := insert(&button); err != nil {
			return err
		}
		grants = append(grants, model.RoleMenu{RoleID: adminID, MenuID: button.ID})
	}
	return tx.Create(&grants).Error
}

// seedExcelButtons 与页面安装共用 IAM 锁和事务。首次安装由完整种子分配权限。
func (r *Repository) seedExcelButtons(tx *gorm.DB, key, component, prefix string, permissions map[string]string) (bool, error) {
	if permissions[prefix+":import"] == "" || permissions[prefix+":export"] == "" {
		return false, nil
	}
	if marked, err := iamMarked(tx, key); err != nil || marked {
		return false, err
	}
	menus, err := allMenus(tx)
	if err != nil {
		return false, err
	}
	var pageID uint64
	existing := map[string]bool{}
	for _, menu := range menus {
		code := textValue(menu.Permission)
		existing[code] = true
		if menu.Kind == model.MenuPage && code == prefix+":query" && textValue(menu.Component) == component {
			pageID = menu.ID
		}
	}
	added := 0
	var adminID uint64
	if pageID != 0 {
		// 只给仍持有该页面权限的管理员追加新按钮，不修改任何已有按钮的授权。
		if err := tx.Model(&model.SystemRole{}).Where("code=? AND enabled AND id IN (?)", model.RoleAdmin,
			tx.Model(&model.RoleMenu{}).Select("role_id").Where("menu_id=?", pageID)).Select("id").Scan(&adminID).Error; err != nil {
			return false, err
		}
		for _, action := range []string{":import", ":export"} {
			code := prefix + action
			if existing[code] {
				continue
			}
			if len(menus)+added >= maxIAMMenus {
				return false, iamConflict("补齐导入导出按钮后菜单数量超限")
			}
			button := model.SystemMenu{Name: permissions[code], Kind: model.MenuButton, ParentId: float64(pageID), Permission: &code, Enabled: true}
			if err := r.validateMenu(tx, &button); err != nil {
				return false, err
			}
			if err := persistSystemMenu(tx, &button); err != nil {
				return false, err
			}
			if adminID != 0 {
				if err := tx.Create(&model.RoleMenu{RoleID: adminID, MenuID: button.ID}).Error; err != nil {
					return false, err
				}
			}
			added++
		}
	}
	if added != 0 && adminID != 0 {
		if err := revokeRole(tx, adminID); err != nil {
			return false, err
		}
	}
	return added != 0, tx.Create(&model.IAMMigration{Key: key}).Error
}
