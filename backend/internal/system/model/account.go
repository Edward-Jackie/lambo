package model

import "time"

const (
	RoleAdmin       = "admin"
	RoleReader      = "reader"
	SessionLifetime = 8 * time.Hour
)

// Account 与用户管理的 SystemUser 共用账号表和两个唯一索引。
// 数据范围相关字段是 loadAccess 在鉴权时计算出的内存投影（gorm:"-"），
// 不参与迁移与扫描；持久化由 SystemUser 的 dept_id 列负责。
type Account struct {
	Version      uint64 `json:"version" gorm:"not null;default:1"`
	ID           uint64 `gorm:"primaryKey"`
	Username     string `gorm:"size:64;not null;uniqueIndex:ux_lambo_accounts_username"`
	PasswordHash string `gorm:"size:100;not null" json:"-"`
	RealName     string `gorm:"size:64;not null;uniqueIndex:ux_lambo_accounts_real_name"`
	Role         string `gorm:"size:32;not null;default:''" json:"-"`

	ExecutionScopes  map[string][]ScopeContext `gorm:"-" json:"-"`
	DelegationScopes map[string][]ScopeContext `gorm:"-" json:"-"`
	Enabled          bool                      `gorm:"not null"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Roles            []SystemRole `gorm:"-" json:"-"`
	Codes            []string     `gorm:"-" json:"-"`
	Menus            []SystemMenu `gorm:"-" json:"-"`
	// 数据范围快照：多角色合并结果、账号归属部门、自定义部门列表与部门路径。
	DataScope     DataScope `gorm:"-" json:"-"`
	DeptID        uint64    `gorm:"-" json:"-"`
	DeptAncestors string    `gorm:"-" json:"-"`
	CustomDeptIDs []uint64  `gorm:"-" json:"-"`
}

func (*Account) TableName() string { return "lambo_accounts" }

// Scope 把账号的数据范围快照转换为可注入请求 context 的描述，
// 供 repository.ApplyDataScope 在后端执行过滤。
func (a *Account) Scope() ScopeContext {
	return ScopeContext{
		ActorID:       a.ID,
		Scope:         a.DataScope,
		DeptID:        a.DeptID,
		DeptAncestors: a.DeptAncestors,
		CustomDeptIDs: append([]uint64(nil), a.CustomDeptIDs...),
	}
}

// Session 仅持久化令牌摘要，登出后立即撤销服务端会话。
type Session struct {
	TokenHash string    `gorm:"size:64;primaryKey;not null" json:"-"`
	AccountID uint64    `gorm:"not null;index"`
	ExpiresAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time
}

func (*Session) TableName() string { return "lambo_sessions" }

// PermissionScope 只合并实际授予该动作的角色；账号总范围仅用于诊断展示。
func (a *Account) PermissionScope(code string) ScopeContext {
	scopes := a.ExecutionScopes[code]
	if len(scopes) == 0 {
		return ScopeContext{ActorID: a.ID, Scope: DataScopeSelf, DeptID: a.DeptID, DeptAncestors: a.DeptAncestors}
	}
	if len(scopes) == 1 {
		return scopes[0]
	}
	result := scopes[0]
	for _, scope := range scopes[1:] {
		rank, _ := scope.Scope.Rank()
		best, _ := result.Scope.Rank()
		if rank > best {
			result = scope
		}
	}
	result.Alternatives = scopes
	return result
}
