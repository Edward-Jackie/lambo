package repository

import (
	"context"
	"sort"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
)

func allMenus(db *gorm.DB) ([]model.SystemMenu, error) {
	items := make([]model.SystemMenu, 0)
	err := db.Order("sort ASC, id ASC").Limit(maxIAMMenus + 1).Find(&items).Error
	if len(items) > maxIAMMenus {
		return nil, iamConflict("菜单超过当前支持的 1000 项上限")
	}
	return items, err
}

func activeMenus(items []model.SystemMenu, grants map[uint64]bool) []model.SystemMenu {
	byID := map[uint64]model.SystemMenu{}
	for _, item := range items {
		byID[item.ID] = item
	}
	valid := func(item model.SystemMenu) bool {
		seen := map[uint64]bool{}
		for {
			if seen[item.ID] || !item.Enabled || !grants[item.ID] {
				return false
			}
			seen[item.ID] = true
			if item.ParentId == 0 {
				return true
			}
			parent, ok := byID[uint64(item.ParentId)]
			if !ok {
				return false
			}
			item = parent
		}
	}
	result := make([]model.SystemMenu, 0)
	for _, item := range items {
		if valid(item) {
			result = append(result, item)
		}
	}
	return result
}

func loadAccess(db *gorm.DB, account *model.Account) error {
	return loadMenuAccess(db, account, 0)
}

func loadMenuAccess(db *gorm.DB, account *model.Account, statusMenuID uint64) error {
	account.Roles = make([]model.SystemRole, 0)
	if err := db.Table("system_role").Select("system_role.*").Joins("JOIN lambo_account_roles ar ON ar.role_id=system_role.id").Where("ar.account_id=? AND system_role.enabled=?", account.ID, true).Order("system_role.id").Scan(&account.Roles).Error; err != nil {
		return err
	}
	grants := map[uint64]bool{}
	roleIDs := make([]uint64, 0, len(account.Roles))
	for _, role := range account.Roles {
		roleIDs = append(roleIDs, role.ID)
	}
	var permissions []model.RoleMenu
	var delegations []model.RoleDelegableMenu
	var custom []model.RoleDept
	if len(roleIDs) > 0 {
		if err := db.Where("role_id IN ?", roleIDs).Find(&permissions).Error; err != nil {
			return err
		}
		if err := db.Where("role_id IN ?", roleIDs).Find(&delegations).Error; err != nil {
			return err
		}
		if err := db.Where("role_id IN ?", roleIDs).Find(&custom).Error; err != nil {
			return err
		}
	}
	for _, entry := range permissions {
		grants[entry.MenuID] = true
	}
	menus, err := allMenus(db)
	if err != nil {
		return err
	}
	if statusMenuID != 0 {
		// 用目标节点启用时的原授权校验启停，角色及祖先菜单仍须有效。
		for i := range menus {
			if menus[i].ID == statusMenuID {
				menus[i].Enabled = true
				break
			}
		}
	}
	account.Menus = activeMenus(menus, grants)
	codes := map[string]bool{}
	account.Codes = make([]string, 0)
	for _, m := range account.Menus {
		if code := textValue(m.Permission); code != "" {
			codes[code] = true
		}
	}
	for code := range codes {
		account.Codes = append(account.Codes, code)
	}
	sort.Strings(account.Codes)
	// 数据范围与角色、菜单、权限码在同一次鉴权加载中计算，保证后续过滤用的是最新授权。
	if err := loadDataScope(db, account, custom); err != nil {
		return err
	}
	roleScopes := map[uint64]model.ScopeContext{}
	departments := map[uint64][]uint64{}
	for _, row := range custom {
		departments[row.RoleID] = append(departments[row.RoleID], row.DeptID)
	}
	for _, role := range account.Roles {
		scope, err := model.ParseDataScope(string(role.DataScope))
		if err != nil {
			return err
		}
		roleScopes[role.ID] = model.ScopeContext{ActorID: account.ID, Scope: scope, DeptID: account.DeptID, DeptAncestors: account.DeptAncestors, CustomDeptIDs: departments[role.ID]}
	}
	active := map[uint64]string{}
	for _, m := range account.Menus {
		active[m.ID] = textValue(m.Permission)
	}
	// 委派不要求持有菜单执行权，但菜单及其完整祖先链必须有效。
	all := map[uint64]bool{}
	for _, m := range menus {
		all[m.ID] = true
	}
	enabled := map[uint64]string{}
	for _, m := range activeMenus(menus, all) {
		enabled[m.ID] = textValue(m.Permission)
	}
	if statusMenuID != 0 {
		// 角色全量校验还包含其它停用项。只补全仍未生效的权限码，
		// 避免同码的停用菜单扩大本次操作可用的数据范围。
		live := map[string]bool{}
		for _, code := range enabled {
			live[code] = true
		}
		for i, m := range menus {
			menus[i].Enabled = true
			if code := textValue(m.Permission); !live[code] {
				enabled[m.ID] = code
			}
		}
		for _, m := range activeMenus(menus, grants) {
			active[m.ID] = enabled[m.ID]
		}
	}
	account.ExecutionScopes = map[string][]model.ScopeContext{}
	for _, row := range permissions {
		if c := active[row.MenuID]; c != "" {
			account.ExecutionScopes[c] = append(account.ExecutionScopes[c], roleScopes[row.RoleID])
		}
	}
	account.DelegationScopes = map[string][]model.ScopeContext{}
	for _, row := range delegations {
		if c := enabled[row.MenuID]; c != "" {
			account.DelegationScopes[c] = append(account.DelegationScopes[c], roleScopes[row.RoleID])
		}
	}
	return nil
}

func prepareMenuStatusScope(tx *gorm.DB, ctx context.Context, id uint64, statusOnly bool) error {
	actor, err := grantActor(tx)
	if err != nil {
		return err
	}
	assigned := model.Account{ID: actor.ID}
	if err := loadMenuAccess(tx, &assigned, id); err != nil {
		return err
	}
	for _, menu := range assigned.Menus {
		if menu.ID != id {
			continue
		}
		if !statusOnly {
			return nil
		}
		// 纯启停没有修改分配关系。角色成员和防自提权检查以变更前的分配为准，
		// 管理动作本身仍只允许覆盖操作者当前可管理的账号。
		required := model.RequiredCode(ctx)
		assigned.ExecutionScopes[required] = actor.ExecutionScopes[required]
		actor.ExecutionScopes = assigned.ExecutionScopes
		actor.DelegationScopes = assigned.DelegationScopes
		return nil
	}
	return model.ErrIAMForbidden
}

func checkScope(db *gorm.DB, ctx context.Context, menus []model.SystemMenu) error {
	actor := model.Account{ID: model.ActorID(ctx)}
	if err := loadAccess(db, &actor); err != nil {
		return err
	}
	owned := map[string]bool{}
	for _, c := range actor.Codes {
		owned[c] = true
	}
	for _, m := range menus {
		if code := textValue(m.Permission); code != "" && !owned[code] {
			return model.ErrIAMForbidden
		}
	}
	return nil
}

// 批量读取关系，避免检查最后管理员时逐个账号查询数据库。
func ensureManager(tx *gorm.DB) error {
	var accounts []model.Account
	var roles []model.SystemRole
	var ar []model.AccountRole
	var rm []model.RoleMenu
	if err := tx.Where("enabled=?", true).Find(&accounts).Error; err != nil {
		return err
	}
	if err := tx.Where("enabled=?", true).Find(&roles).Error; err != nil {
		return err
	}
	if err := tx.Find(&ar).Error; err != nil {
		return err
	}
	if err := tx.Find(&rm).Error; err != nil {
		return err
	}
	menus, err := allMenus(tx)
	if err != nil {
		return err
	}
	enabled := map[uint64]bool{}
	for _, r := range roles {
		enabled[r.ID] = true
	}
	grants := map[uint64]map[uint64]bool{}
	for _, row := range rm {
		if enabled[row.RoleID] {
			if grants[row.RoleID] == nil {
				grants[row.RoleID] = map[uint64]bool{}
			}
			grants[row.RoleID][row.MenuID] = true
		}
	}
	for _, a := range accounts {
		own := map[uint64]bool{}
		for _, row := range ar {
			if row.AccountID == a.ID {
				for mid := range grants[row.RoleID] {
					own[mid] = true
				}
			}
		}
		codes := map[string]bool{}
		pages := map[string]bool{}
		for _, m := range activeMenus(menus, own) {
			codes[textValue(m.Permission)] = true
			if m.Kind == model.MenuPage {
				pages[textValue(m.Component)] = true
			}
		}
		good := true
		for _, c := range model.ManagementCodes() {
			if !codes[c] {
				good = false
			}
		}
		for _, c := range []string{"/business/system-user/index", "/business/system-role/index", "/business/system-menu/index"} {
			if !pages[c] {
				good = false
			}
		}
		if good {
			return nil
		}
	}
	return iamConflict("必须保留至少一个可登录且拥有完整用户、角色、菜单管理权限的账号")
}

func enrichUsers(db *gorm.DB, items []model.SystemUser) error {
	ids := make([]uint64, 0, len(items))
	deptIDs := make([]uint64, 0, len(items))
	for _, u := range items {
		ids = append(ids, u.ID)
		if u.DeptID != 0 {
			deptIDs = append(deptIDs, u.DeptID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var rows []struct {
		AccountID uint64
		RoleID    uint64
		Name      string
	}
	if err := db.Table("lambo_account_roles ar").Select("ar.account_id, ar.role_id, r.name").Joins("JOIN system_role r ON r.id=ar.role_id").Where("ar.account_id IN ?", ids).Order("r.id").Scan(&rows).Error; err != nil {
		return err
	}
	// 岗位关联与名称：账号与岗位为多对多，按岗位 ID 稳定排序。
	var postRows []struct {
		AccountID uint64
		PostID    uint64
		Name      string
	}
	if err := db.Table("system_account_posts ap").Select("ap.account_id, ap.post_id, p.name").Joins("JOIN system_post p ON p.id=ap.post_id").Where("ap.account_id IN ?", ids).Order("p.id").Scan(&postRows).Error; err != nil {
		return err
	}
	// 部门名称回显：dept_id 是账号表的真实列，Find 时已填充。
	deptNames := map[uint64]string{}
	if len(deptIDs) > 0 {
		var deptRows []struct {
			ID   uint64
			Name string
		}
		if err := db.Table("system_dept").Where("id IN ?", deptIDs).Scan(&deptRows).Error; err != nil {
			return err
		}
		for _, row := range deptRows {
			deptNames[row.ID] = row.Name
		}
	}
	for i := range items {
		items[i].RoleIDs = make([]uint64, 0)
		items[i].PostIDs = make([]uint64, 0)
		names := make([]string, 0)
		postNames := make([]string, 0)
		for _, r := range rows {
			if r.AccountID == items[i].ID {
				items[i].RoleIDs = append(items[i].RoleIDs, r.RoleID)
				names = append(names, r.Name)
			}
		}
		for _, p := range postRows {
			if p.AccountID == items[i].ID {
				items[i].PostIDs = append(items[i].PostIDs, p.PostID)
				postNames = append(postNames, p.Name)
			}
		}
		items[i].RoleNames = strings.Join(names, "、")
		items[i].PostNames = strings.Join(postNames, "、")
		items[i].DeptName = deptNames[items[i].DeptID]
	}
	return nil
}

func enrichRoles(db *gorm.DB, items []model.SystemRole) error {
	ids := make([]uint64, 0, len(items))
	for _, r := range items {
		ids = append(ids, r.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	var rows []model.RoleMenu
	if err := db.Where("role_id IN ?", ids).Order("menu_id").Find(&rows).Error; err != nil {
		return err
	}
	var delegated []model.RoleDelegableMenu
	if err := db.Where("role_id IN ?", ids).Order("menu_id").Find(&delegated).Error; err != nil {
		return err
	}
	byRole := map[uint64][]uint64{}
	for _, m := range delegated {
		byRole[m.RoleID] = append(byRole[m.RoleID], m.MenuID)
	}
	for i := range items {
		items[i].DelegableMenuIDs = append([]uint64{}, byRole[items[i].ID]...)
		items[i].MenuIDs = make([]uint64, 0)
		for _, row := range rows {
			if row.RoleID == items[i].ID {
				items[i].MenuIDs = append(items[i].MenuIDs, row.MenuID)
			}
		}
	}
	return nil
}
