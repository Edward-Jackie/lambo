package repository

import (
	"fmt"
	"slices"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
)

const (
	businessMenuGroup = "BusinessWorkspace"
	toolsMenuGroup    = "SystemTools"
	sidebarUpgradeKey = "sidebar-directories-v1"
)

type sidebarGroup struct {
	name, route, path, icon string
	order                   float64
	// 只移动仍在根级且权限码、路径与原始种子一致的内置页面。
	pages map[string]string
}

var defaultSidebarGroups = []sidebarGroup{
	{"业务管理", businessMenuGroup, "/business/workspace", "lucide:briefcase-business", 10, map[string]string{
		"catalog:category:query": "/business/category", "leave:request:query": "/business/leave-request",
	}},
	{"系统工具", toolsMenuGroup, "/business/system-tools", "lucide:wrench", 30, map[string]string{
		"system:dict:query": "/business/dict", "system:config:query": "/business/config", "system:audit:query": "/business/audit", "system:file:query": "/business/file",
	}},
}

// upgradeSidebar 在 IAM 写锁内执行一次。旧页面、按钮与角色使用原来的主键。
func (r *Repository) upgradeSidebar(tx *gorm.DB) error {
	done, err := iamMarked(tx, sidebarUpgradeKey)
	if err != nil || done {
		return err
	}
	menus, err := allMenus(tx)
	if err != nil {
		return err
	}
	var pending []sidebarGroup
	for _, group := range defaultSidebarGroups {
		// 已占用的路由可能由管理员维护，保留其结构及授权。
		if !slices.ContainsFunc(menus, func(m model.SystemMenu) bool {
			return textValue(m.RouteName) == group.route || textValue(m.Path) == group.path
		}) {
			pending = append(pending, group)
		}
	}
	if len(menus)+len(pending) > maxIAMMenus {
		// 已达菜单上限的旧库仍可登录管理。腾出位置后，下次初始化继续升级。
		tx.Logger.Warn(tx.Statement.Context, "侧栏目录升级暂缓，当前 %d 项，需预留 %d 项目录空间", len(menus), len(pending))
		return nil
	}
	for _, group := range pending {
		if err := r.installSidebarGroup(tx, menus, group); err != nil {
			return err
		}
	}
	return tx.Create(&model.IAMMigration{Key: sidebarUpgradeKey}).Error
}

func (r *Repository) installSidebarGroup(tx *gorm.DB, menus []model.SystemMenu, group sidebarGroup) error {
	var pages []uint64
	for _, m := range menus {
		if m.Kind == model.MenuPage && m.ParentId == 0 {
			if path, ok := group.pages[textValue(m.Permission)]; ok && textValue(m.Path) == path {
				pages = append(pages, m.ID)
			}
		}
	}
	directory := model.SystemMenu{Name: group.name, Kind: model.MenuDirectory, RouteName: &group.route, Path: &group.path, Icon: &group.icon, Sort: group.order, Enabled: true}
	if err := r.validateMenu(tx, &directory); err != nil {
		return err
	}
	if err := persistSystemMenu(tx, &directory); err != nil {
		return err
	}
	if len(pages) > 0 {
		if err := tx.Model(&model.SystemMenu{}).Where("id IN ?", pages).Update("parent_id", directory.ID).Error; err != nil {
			return err
		}
	}
	// 新目录只授权给管理员及已获子页面授权的角色，保留现有模块的撤权结果。
	return tx.Exec(`INSERT INTO lambo_role_menus(role_id,menu_id)
		SELECT recipients.role_id, ? FROM (
			SELECT role_id FROM lambo_role_menus WHERE menu_id IN ?
			UNION SELECT id FROM system_role WHERE code=?
		) recipients
		LEFT JOIN lambo_role_menus existing ON existing.role_id=recipients.role_id AND existing.menu_id=?
		WHERE existing.role_id IS NULL`, directory.ID, pages, model.RoleAdmin, directory.ID).Error
}

// seedParent 在已授权目录中安装新页；禁止因装菜单而恢复被撤销的上级授权。
func seedParent(tx *gorm.DB, menus []model.SystemMenu, spec MenuSeedDefinition, adminID uint64) (uint64, error) {
	name := spec.ParentRouteName
	if name == "" {
		name = businessMenuGroup
		if spec.Domain == "system" {
			name = toolsMenuGroup
		}
	}
	var ids []uint64
	if err := tx.Model(&model.RoleMenu{}).Where("role_id=?", adminID).Pluck("menu_id", &ids).Error; err != nil {
		return 0, err
	}
	grants := map[uint64]bool{}
	for _, id := range ids {
		grants[id] = true
	}
	for _, m := range activeMenus(menus, grants) {
		if textValue(m.RouteName) == name && m.Kind == model.MenuDirectory {
			return m.ID, nil
		}
	}
	return 0, iamInvalid(fmt.Sprintf("菜单上级 %s 需要是管理员可访问的启用目录，请核对目录与授权", name))
}
