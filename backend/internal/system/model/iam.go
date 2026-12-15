package model

import (
	"context"
	"errors"
)

var (
	ErrIAMInvalid   = errors.New("权限配置无效")
	ErrIAMConflict  = errors.New("配置冲突")
	ErrEditConflict = errors.New("数据已被更新，请重新加载后再保存")
	ErrIAMForbidden = errors.New("操作超出当前授权权限或数据范围")
)

const (
	PermissionUserQuery    = "system:user:query"
	PermissionUserCreate   = "system:user:create"
	PermissionUserUpdate   = "system:user:update"
	PermissionUserDelete   = "system:user:delete"
	PermissionUserPassword = "system:user:password"
	PermissionRoleQuery    = "system:role:query"
	PermissionRoleCreate   = "system:role:create"
	PermissionRoleUpdate   = "system:role:update"
	PermissionRoleDelete   = "system:role:delete"
	PermissionMenuQuery    = "system:menu:query"
	PermissionMenuCreate   = "system:menu:create"
	PermissionMenuUpdate   = "system:menu:update"
	PermissionMenuDelete   = "system:menu:delete"
	// 部门、岗位与数据范围配置的接口权限码；授权关系始终来自数据库。
	PermissionDeptQuery       = "system:dept:query"
	PermissionDeptCreate      = "system:dept:create"
	PermissionDeptUpdate      = "system:dept:update"
	PermissionDeptDelete      = "system:dept:delete"
	PermissionPostQuery       = "system:post:query"
	PermissionPostCreate      = "system:post:create"
	PermissionPostUpdate      = "system:post:update"
	PermissionPostDelete      = "system:post:delete"
	PermissionDataScopeQuery  = "system:datascope:query"
	PermissionDataScopeCreate = "system:datascope:create"
	PermissionDataScopeUpdate = "system:datascope:update"
	PermissionDataScopeDelete = "system:datascope:delete"
	MenuDirectory             = "directory"
	MenuPage                  = "page"
	MenuButton                = "button"
)

// 权限目录只声明接口需求，授权关系始终来自数据库。
func PermissionCatalog() map[string]string {
	catalog := map[string]string{
		"catalog:category:query": "分类查询", "catalog:category:create": "分类新增", "catalog:category:update": "分类编辑", "catalog:category:delete": "分类删除",
		PermissionUserQuery: "用户查询", PermissionUserCreate: "用户新增", PermissionUserUpdate: "用户编辑与角色分配", PermissionUserDelete: "用户删除", PermissionUserPassword: "用户密码重置",
		PermissionRoleQuery: "角色查询", PermissionRoleCreate: "角色新增", PermissionRoleUpdate: "角色编辑与授权", PermissionRoleDelete: "角色删除",
		PermissionMenuQuery: "菜单查询", PermissionMenuCreate: "菜单新增", PermissionMenuUpdate: "菜单编辑", PermissionMenuDelete: "菜单删除",
		PermissionDeptQuery: "部门查询", PermissionDeptCreate: "部门新增", PermissionDeptUpdate: "部门编辑", PermissionDeptDelete: "部门删除",
		PermissionPostQuery: "岗位查询", PermissionPostCreate: "岗位新增", PermissionPostUpdate: "岗位编辑", PermissionPostDelete: "岗位删除",
		PermissionDataScopeQuery: "数据范围查询", PermissionDataScopeCreate: "数据范围配置新增", PermissionDataScopeUpdate: "数据范围配置编辑", PermissionDataScopeDelete: "数据范围配置重置",
	}
	// 字典、参数、日志审计与文件能力的权限码由各自模块声明，此处统一汇入权威目录。
	for code, label := range ExtraPermissionCatalog() {
		catalog[code] = label
	}
	// 部门申请审批流程示例：页面查询 + 四个动作权限码。
	for code, label := range map[string]string{
		"leave:request:query":    "申请查询",
		"leave:request:create":   "申请新增",
		"leave:request:update":   "申请编辑",
		"leave:request:delete":   "申请删除",
		"leave:request:submit":   "提交申请",
		"leave:request:withdraw": "撤回申请",
		"leave:request:approve":  "通过申请",
		"leave:request:reject":   "驳回申请",
	} {
		catalog[code] = label
	}
	return catalog
}

func PageComponents() map[string]string {
	components := map[string]string{
		"/business/category/index":         "分类管理",
		"/business/system-user/index":      "用户管理",
		"/business/system-role/index":      "角色管理",
		"/business/system-menu/index":      "菜单管理",
		"/business/system-dept/index":      "部门管理",
		"/business/system-post/index":      "岗位管理",
		"/business/system-datascope/index": "数据范围配置",
		"/business/leave-request/index":    "部门申请审批",
	}
	for component, title := range ExtraPageComponents() {
		components[component] = title
	}
	return components
}

// MenuRegistration 声明接入应用的页面组件与接口权限，授权关系仍由 IAM 管理。
type MenuRegistration struct {
	Component   string
	Title       string
	Permissions map[string]string
}

type MenuCatalog struct {
	Permissions   map[string]string
	Components    map[string]string
	Registrations map[string]MenuRegistration
}

func NewMenuCatalog(modules ...MenuRegistration) MenuCatalog {
	catalog := MenuCatalog{
		Permissions:   PermissionCatalog(),
		Components:    PageComponents(),
		Registrations: make(map[string]MenuRegistration, len(modules)),
	}
	for _, module := range modules {
		catalog.Registrations[module.Component] = module
		catalog.Components[module.Component] = module.Title
		for code, label := range module.Permissions {
			if _, exists := catalog.Permissions[code]; !exists {
				catalog.Permissions[code] = label
			}
		}
	}
	return catalog
}

// ManagementCodes 是「最后一个有效管理员」判定的完整管理权限集合，
// 刻意不包含部门、岗位与数据范围权限：新增模块权限不参与该不变式，
// 避免既有管理员种子因缺少新权限码而被 ensureManager 判定失效。
func ManagementCodes() []string {
	return []string{PermissionUserQuery, PermissionUserCreate, PermissionUserUpdate, PermissionUserDelete, PermissionUserPassword, PermissionRoleQuery, PermissionRoleCreate, PermissionRoleUpdate, PermissionRoleDelete, PermissionMenuQuery, PermissionMenuCreate, PermissionMenuUpdate, PermissionMenuDelete}
}

type AccountRole struct {
	AccountID uint64 `gorm:"primaryKey;not null"`
	RoleID    uint64 `gorm:"primaryKey;not null;index"`
}

func (AccountRole) TableName() string { return "lambo_account_roles" }

// RoleDelegableMenu 只授权向其他账号分配菜单动作，不参与登录执行权限。
type RoleDelegableMenu struct {
	RoleID uint64 `gorm:"primaryKey;not null"`
	MenuID uint64 `gorm:"primaryKey;not null;index"`
}

func (RoleDelegableMenu) TableName() string { return "lambo_role_delegable_menus" }

// AccountCredentialHolder 记录限制转授权的密码管理来源，本人改密不解除该限制。
type AccountCredentialHolder struct {
	AccountID uint64 `gorm:"primaryKey;not null"`
	HolderID  uint64 `gorm:"primaryKey;not null;index"`
}

func (AccountCredentialHolder) TableName() string { return "lambo_account_credential_holders" }

type RoleMenu struct {
	RoleID uint64 `gorm:"primaryKey;not null"`
	MenuID uint64 `gorm:"primaryKey;not null;index"`
}

func (RoleMenu) TableName() string { return "lambo_role_menus" }

// 迁移标记保证旧单角色只转换一次，避免启动时恢复已撤销的授权。
type IAMMigration struct {
	Key string `gorm:"primaryKey;not null;size:64"`
}

func (IAMMigration) TableName() string { return "lambo_iam_migrations" }

type actorKey struct{}

func WithActor(ctx context.Context, id uint64) context.Context {
	return context.WithValue(ctx, actorKey{}, id)
}
func ActorID(ctx context.Context) uint64 { id, _ := ctx.Value(actorKey{}).(uint64); return id }

type permissionKey struct{}

func WithRequiredCode(ctx context.Context, code string) context.Context {
	return context.WithValue(ctx, permissionKey{}, code)
}
func RequiredCode(ctx context.Context) string {
	code, _ := ctx.Value(permissionKey{}).(string)
	return code
}
