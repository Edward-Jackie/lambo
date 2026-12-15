package repository

import (
	"context"
	"strconv"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
)

type grantSubject struct {
	ID, DeptID uint64
	Ancestors  string
	Controlled bool
}

type iamGrantActorKey struct{}

func grantActor(tx *gorm.DB) (*model.Account, error) {
	a, valid := tx.Statement.Context.Value(iamGrantActorKey{}).(*model.Account)
	if !valid || a.ID == 0 {
		return nil, model.ErrIAMForbidden
	}
	return a, nil
}
func subjectQuery(tx *gorm.DB, actor uint64) *gorm.DB {
	return tx.Table("lambo_accounts a").Select(`a.id,a.dept_id,coalesce(d.ancestors,'') AS ancestors,
		(a.id=? OR EXISTS(SELECT 1 FROM lambo_account_credential_holders h WHERE h.account_id=a.id AND h.holder_id=?)) AS controlled`, actor, actor).
		Joins("LEFT JOIN system_dept d ON d.id=a.dept_id")
}
func loadSubject(tx *gorm.DB, actor, id uint64) (grantSubject, error) {
	var s grantSubject
	if err := subjectQuery(tx, actor).Where("a.id=?", id).Scan(&s).Error; err != nil {
		return s, err
	}
	if s.ID == 0 {
		return s, model.ErrIAMForbidden
	}
	return s, nil
}
func deptCovered(scope model.ScopeContext, dept uint64, ancestors string) bool {
	switch scope.Scope {
	case model.DataScopeAll:
		return true
	case model.DataScopeCustom:
		for _, id := range scope.CustomDeptIDs {
			if dept != 0 && id == dept {
				return true
			}
		}
	case model.DataScopeDept:
		return dept != 0 && scope.DeptID == dept
	case model.DataScopeDeptAndChild:
		if dept == 0 || scope.DeptID == 0 {
			return false
		}
		if scope.DeptID == dept {
			return true
		}
		id := strconv.FormatUint(scope.DeptID, 10)
		for _, part := range strings.Split(ancestors, ",") {
			if part == id {
				return true
			}
		}
	}
	return false
}
func reachable(scopes []model.ScopeContext, subject grantSubject) bool {
	for _, s := range scopes {
		if s.Scope == model.DataScopeSelf && s.ActorID == subject.ID || deptCovered(s, subject.DeptID, subject.Ancestors) {
			return true
		}
	}
	return false
}
func checkRecipient(ctx context.Context, tx *gorm.DB, s grantSubject) error {
	actor, err := grantActor(tx)
	if err != nil {
		return err
	}
	if !reachable(actor.ExecutionScopes[model.RequiredCode(ctx)], s) {
		return model.ErrIAMForbidden
	}
	return nil
}
func allowedScope(tx *gorm.DB, available []model.ScopeContext, scope model.DataScope, custom []uint64, target grantSubject) (bool, error) {
	if len(available) == 0 {
		return false, nil
	}
	for _, s := range available {
		if s.Scope == model.DataScopeAll {
			return true, nil
		}
	}
	switch scope {
	case model.DataScopeSelf:
		return target.ID == 0 || reachable(available, target), nil
	case model.DataScopeAll:
		return false, nil
	case model.DataScopeDept:
		if target.ID == 0 {
			return true, nil
		}
		return reachableDept(available, target), nil
	case model.DataScopeDeptAndChild:
		if target.ID == 0 {
			return true, nil
		}
		for _, s := range available {
			if s.Scope == model.DataScopeDeptAndChild && deptCovered(s, target.DeptID, target.Ancestors) {
				return true, nil
			}
		}
		return false, nil
	case model.DataScopeCustom:
		if len(custom) == 0 {
			return true, nil
		}
		var departments []model.SystemDept
		if err := tx.Model(&model.SystemDept{}).Select("id,ancestors").Where("id IN ?", custom).Find(&departments).Error; err != nil {
			return false, err
		}
		if len(departments) != len(custom) {
			return false, nil
		}
		for _, d := range departments {
			if !reachableDept(available, grantSubject{DeptID: d.ID, Ancestors: d.Ancestors}) {
				return false, nil
			}
		}
		return true, nil
	}
	return false, model.ErrDataScopeUnknown
}
func reachableDept(scopes []model.ScopeContext, s grantSubject) bool {
	for _, one := range scopes {
		if deptCovered(one, s.DeptID, s.Ancestors) {
			return true
		}
	}
	return false
}

// 核验角色现有全部授权，包含停用菜单，防止后来启用时放大授权。
// 转授委派资格和向受控账号授权只接受执行授权，不能把委派权传给自己。
func checkRoleGrants(tx *gorm.DB, roleID uint64, subjects []grantSubject, executeOnly bool) error {
	actor, err := grantActor(tx)
	if err != nil {
		return err
	}
	var role model.SystemRole
	if err = tx.First(&role, roleID).Error; err != nil {
		return err
	}
	scope, err := model.ParseDataScope(string(role.DataScope))
	if err != nil {
		return err
	}
	var custom []uint64
	if scope == model.DataScopeCustom {
		custom, err = roleDeptIDs(tx, roleID)
		if err != nil {
			return err
		}
	}
	var entries []struct {
		Code      string
		Delegable bool
	}
	err = tx.Raw(`SELECT DISTINCT m.permission AS code,false AS delegable FROM lambo_role_menus x JOIN system_menu m ON m.id=x.menu_id WHERE x.role_id=? AND m.permission IS NOT NULL
 UNION SELECT DISTINCT m.permission,true FROM lambo_role_delegable_menus x JOIN system_menu m ON m.id=x.menu_id WHERE x.role_id=? AND m.permission IS NOT NULL`, roleID, roleID).Scan(&entries).Error
	if err != nil {
		return err
	}
	for _, entry := range entries {
		execution := actor.ExecutionScopes[entry.Code]
		assignable := execution
		if !executeOnly && !entry.Delegable {
			assignable = append(append([]model.ScopeContext{}, execution...), actor.DelegationScopes[entry.Code]...)
		}
		for _, s := range subjects {
			available := assignable
			if s.Controlled {
				available = execution
			}
			ok, err := allowedScope(tx, available, scope, custom, s)
			if err != nil {
				return err
			}
			if !ok {
				return model.ErrIAMForbidden
			}
		}
	}
	return nil
}
func roleRecipients(tx *gorm.DB, ctx context.Context, id uint64) error {
	a, err := grantActor(tx)
	if err != nil {
		return err
	}
	var members []grantSubject
	if err = subjectQuery(tx, a.ID).Joins("JOIN lambo_account_roles ar ON ar.account_id=a.id").Where("ar.role_id=?", id).Scan(&members).Error; err != nil {
		return err
	}
	if len(members) == 0 {
		// 模板尚未绑定账号；首次分配时会用真实收件人的部门再校验。
		members = []grantSubject{{}}
	} else {
		for _, s := range members {
			if err := checkRecipient(ctx, tx, s); err != nil {
				return err
			}
		}
	}
	return checkRoleGrants(tx, id, members, false)
}
func userRolesAllowed(tx *gorm.DB, ctx context.Context, id uint64, roles []uint64, executeOnly bool) error {
	a, err := grantActor(tx)
	if err != nil {
		return err
	}
	s, err := loadSubject(tx, a.ID, id)
	if err != nil {
		return err
	}
	if err = checkRecipient(ctx, tx, s); err != nil {
		return err
	}
	for _, rid := range roles {
		if err = checkRoleGrants(tx, rid, []grantSubject{s}, executeOnly); err != nil {
			return err
		}
	}
	return nil
}
func setDelegableMenus(tx *gorm.DB, roleID uint64, requested []uint64) error {
	if requested == nil {
		return nil
	}
	if len(requested) > maxIAMMenus {
		return iamInvalid("委派菜单数量超出上限")
	}
	ids, err := uniqueIDs(requested)
	if err != nil {
		return err
	}
	menus, err := allMenus(tx)
	if err != nil {
		return err
	}
	byID := map[uint64]model.SystemMenu{}
	for _, m := range menus {
		byID[m.ID] = m
	}
	selected := map[uint64]bool{}
	for _, id := range ids {
		seen := map[uint64]bool{}
		for id != 0 {
			m, ok := byID[id]
			if !ok || seen[id] {
				return iamInvalid("委派菜单不存在或父级无效")
			}
			seen[id] = true
			if textValue(m.Permission) != "" {
				selected[id] = true
			}
			id = uint64(m.ParentId)
		}
	}
	if err = tx.Where("role_id=?", roleID).Delete(&model.RoleDelegableMenu{}).Error; err != nil {
		return err
	}
	rows := make([]model.RoleDelegableMenu, 0, len(selected))
	for id := range selected {
		rows = append(rows, model.RoleDelegableMenu{RoleID: roleID, MenuID: id})
	}
	if len(rows) > 0 {
		return tx.Create(&rows).Error
	}
	return nil
}

// 只有独立管理方换成不同的密码，才能接管目标账号。本人、原管理方或双方有共同
// 管理来源时保留原限制，且始终保留该账号对其他账号的管理关系。
func rememberCredential(tx *gorm.DB, ctx context.Context, id uint64, changed bool) error {
	actor := model.ActorID(ctx)
	if actor == id {
		return nil
	}
	var links []model.AccountCredentialHolder
	if err := tx.Where("account_id IN ?", []uint64{actor, id}).Find(&links).Error; err != nil {
		return err
	}
	sources := map[uint64]bool{actor: true}
	previous := map[uint64]bool{id: true}
	for _, link := range links {
		if link.AccountID == actor {
			sources[link.HolderID] = true
		} else {
			previous[link.HolderID] = true
		}
	}
	var rows []model.AccountCredentialHolder
	independent := true
	for holder := range sources {
		if previous[holder] {
			independent = false
			continue
		}
		rows = append(rows, model.AccountCredentialHolder{AccountID: id, HolderID: holder})
	}
	if changed && independent && len(previous) > 1 {
		if err := tx.Where("account_id=?", id).Delete(&model.AccountCredentialHolder{}).Error; err != nil {
			return err
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return tx.CreateInBatches(&rows, 200).Error
}

func accountGains(tx *gorm.DB, prev, after *model.Account) error {
	target := grantSubject{ID: after.ID, DeptID: after.DeptID, Ancestors: after.DeptAncestors, Controlled: true}
	for _, pair := range []struct {
		old, new map[string][]model.ScopeContext
	}{{prev.ExecutionScopes, after.ExecutionScopes}, {prev.DelegationScopes, after.DelegationScopes}} {
		for code, scopes := range pair.new {
			for _, s := range scopes {
				ok, err := allowedScope(tx, pair.old[code], s.Scope, s.CustomDeptIDs, target)
				if err != nil {
					return err
				}
				if !ok {
					return model.ErrIAMForbidden
				}
			}
		}
	}
	return nil
}

func menuRecipients(tx *gorm.DB, ctx context.Context, id uint64) error {
	var roles []uint64
	if err := affectedMenuRoles(tx, id).Scan(&roles).Error; err != nil {
		return err
	}
	for _, rid := range roles {
		if err := roleRecipients(tx, ctx, rid); err != nil {
			return err
		}
	}
	return nil
}
