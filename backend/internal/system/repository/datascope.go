package repository

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// scopeColumnPattern 限制列名只含标识符与可选表别名，杜绝在 SQL 中拼接外部输入。
// deptColumn/ownerColumn 由调用方代码提供，仍做白名单校验以形成纵深防御。
var scopeColumnPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)

func validateScopeColumn(name string) error {
	if !scopeColumnPattern.MatchString(name) {
		return fmt.Errorf("%w: 数据范围列名 %q 无效", model.ErrDataScopeInvalid, name)
	}
	return nil
}

// ancestorPrefix 生成「本部门及以下」的 ancestors 前缀。
// ancestors 形如 "0,1,3"；子孙部门的 ancestors 一定以 "<父ancestors>,<父ID>," 开头，
// 末尾追加逗号可避免把 ID 3 误匹配成 30、300。返回的前缀供 LIKE 追加 '%' 使用。
func ancestorPrefix(ancestors string, deptID uint64) string {
	return strings.TrimSuffix(ancestors, ",") + "," + strconv.FormatUint(deptID, 10) + ","
}

// scopeInExpr 生成全参数化的 IN 条件，列名以 clause.Column 占位、ID 全部用 ? 绑定。
func scopeInExpr(column clause.Column, ids []uint64) clause.Expr {
	vars := make([]interface{}, 0, len(ids)+1)
	vars = append(vars, column)
	placeholders := make([]string, 0, len(ids))
	for _, id := range ids {
		vars = append(vars, id)
		placeholders = append(placeholders, "?")
	}
	return clause.Expr{SQL: "? IN (" + strings.Join(placeholders, ",") + ")", Vars: vars}
}

// deptTreeExpr 生成「指定部门及其子孙」的部门 ID 子查询条件。
// 子查询只引用固定的 system_dept 列，外部值（部门 ID 与前缀）全部参数化。
// 部门记录缺失或 ID 为 0 时退化为恒假条件，遵循默认拒绝。
func deptTreeExpr(column clause.Column, deptID uint64, ancestors string) clause.Expr {
	if deptID == 0 {
		return clause.Expr{SQL: "1 = 0"}
	}
	prefix := ancestorPrefix(ancestors, deptID)
	return clause.Expr{
		SQL:  "? IN (SELECT id FROM system_dept WHERE id = ? OR ancestors = ? OR ancestors LIKE ?)",
		Vars: []interface{}{column, deptID, strings.TrimSuffix(prefix, ","), prefix + "%"},
	}
}

// dataScopeClause 是按范围快照生成过滤条件的纯函数，便于单测逐档校验 SQL 与参数。
// 返回 nil 表示「全部数据」不附加条件；未知范围返回错误而不是静默放行。
func dataScopeClause(scope model.ScopeContext, deptColumn, ownerColumn string) (clause.Expression, error) {
	if err := validateScopeColumn(deptColumn); err != nil {
		return nil, err
	}
	if err := validateScopeColumn(ownerColumn); err != nil {
		return nil, err
	}
	if len(scope.Alternatives) > 0 {
		alternatives := make([]clause.Expression, 0, len(scope.Alternatives))
		for _, group := range scope.Alternatives {
			expr, err := dataScopeClause(group, deptColumn, ownerColumn)
			if err != nil {
				return nil, err
			}
			if expr == nil {
				return nil, nil
			}
			alternatives = append(alternatives, expr)
		}
		return clause.Or(alternatives...), nil
	}
	dept := clause.Column{Name: deptColumn}
	owner := clause.Column{Name: ownerColumn}
	switch scope.Scope {
	case model.DataScopeAll:
		return nil, nil
	case model.DataScopeCustom:
		if len(scope.CustomDeptIDs) == 0 {
			return clause.Expr{SQL: "1 = 0"}, nil
		}
		return scopeInExpr(dept, scope.CustomDeptIDs), nil
	case model.DataScopeDept:
		if scope.DeptID == 0 {
			return clause.Expr{SQL: "1 = 0"}, nil
		}
		return clause.Expr{SQL: "? = ?", Vars: []interface{}{dept, scope.DeptID}}, nil
	case model.DataScopeDeptAndChild:
		return deptTreeExpr(dept, scope.DeptID, scope.DeptAncestors), nil
	case model.DataScopeSelf:
		if scope.ActorID == 0 {
			return clause.Expr{SQL: "1 = 0"}, nil
		}
		return clause.Expr{SQL: "? = ?", Vars: []interface{}{owner, scope.ActorID}}, nil
	default:
		return nil, fmt.Errorf("%w: %q", model.ErrDataScopeUnknown, string(scope.Scope))
	}
}

// resolveScope 从请求 context 取范围快照；缺失时按「默认拒绝」退化为仅本人，
// 绝不因范围缺失而放行全部数据。抽成纯函数便于单测覆盖默认拒绝分支。
func resolveScope(ctx context.Context) model.ScopeContext {
	if scope, ok := model.DataScopeFromContext(ctx); ok {
		return scope
	}
	return model.ScopeContext{ActorID: model.ActorID(ctx), Scope: model.DataScopeSelf}
}

// ApplyDataScope 给业务列表查询追加当前账号的数据范围条件，是统一的 repository 层入口。
//
// 用法：db := r.db.WithContext(ctx).Model(&BizModel{}); db, err := repository.ApplyDataScope(ctx, db, "dept_id", "owner_id")
//
// 范围快照来自 model.WithDataScope 注入的请求 context（由鉴权后的 require 闭包写入），
// 不接受前端参数，保证过滤在后端执行。ctx 中拿不到范围时默认拒绝（仅本人），
// actorID 为 0 时进一步退化为恒假条件，绝不因范围缺失而放行全部数据。
func ApplyDataScope(ctx context.Context, db *gorm.DB, deptColumn, ownerColumn string) (*gorm.DB, error) {
	scope := resolveScope(ctx)
	expr, err := dataScopeClause(scope, deptColumn, ownerColumn)
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return db, nil
	}
	return db.Where(expr), nil
}

// deptTreeCondition 是「按部门筛选（含本部门及以下）」的复用条件，供用户列表等查询使用。
func deptTreeCondition(deptColumn string, deptID uint64, ancestors string) (clause.Expr, error) {
	if err := validateScopeColumn(deptColumn); err != nil {
		return clause.Expr{}, err
	}
	return deptTreeExpr(clause.Column{Name: deptColumn}, deptID, ancestors), nil
}

// loadDataScope 在每次鉴权时计算账号的数据范围快照，写入 Account 的内存字段。
// 读取启用角色（loadAccess 已填充 account.Roles）的 data_scope，按最宽松优先合并，
// 并聚合自定义范围的部门 ID；未知枚举值直接返回错误，不静默降级。
func loadDataScope(db *gorm.DB, account *model.Account, custom []model.RoleDept) error {
	account.DataScope = model.DataScopeSelf
	account.DeptID = 0
	account.DeptAncestors = ""
	account.CustomDeptIDs = make([]uint64, 0)

	// 账号归属部门及其 ancestors 路径，用于「本部门及以下」的前缀匹配。
	var deptRows []struct {
		ID        uint64
		Ancestors string
	}
	if err := db.Table("lambo_accounts a").
		Select("COALESCE(d.id, 0) AS id, COALESCE(d.ancestors, '') AS ancestors").
		Joins("LEFT JOIN system_dept d ON d.id = a.dept_id").
		Where("a.id = ?", account.ID).Scan(&deptRows).Error; err != nil {
		return err
	}
	if len(deptRows) > 0 {
		account.DeptID = deptRows[0].ID
		account.DeptAncestors = deptRows[0].Ancestors
	}

	scopes := make([]model.DataScope, 0, len(account.Roles))
	customRoles := map[uint64]bool{}
	for _, role := range account.Roles {
		parsed, err := model.ParseDataScope(string(role.DataScope))
		if err != nil {
			return fmt.Errorf("%w: 角色 %d 的 data_scope 无效", err, role.ID)
		}
		scopes = append(scopes, parsed)
		if parsed == model.DataScopeCustom {
			customRoles[role.ID] = true
		}
	}
	merged, err := model.MergeDataScopes(scopes)
	if err != nil {
		return err
	}
	account.DataScope = merged

	seen := map[uint64]bool{}
	for _, row := range custom {
		if customRoles[row.RoleID] && row.DeptID != 0 && !seen[row.DeptID] {
			seen[row.DeptID] = true
			account.CustomDeptIDs = append(account.CustomDeptIDs, row.DeptID)
		}
	}
	return nil
}

// DataScopeConfigRepository 管理角色的数据范围配置与自定义部门关联。
type DataScopeConfigRepository interface {
	ListDataScopeConfig(ctx context.Context) ([]model.DataScopeConfig, error)
	GetDataScopeConfig(ctx context.Context, roleID uint64) (*model.DataScopeConfig, error)
	SetDataScopeConfig(ctx context.Context, roleID uint64, payload model.DataScopeConfigPayload) (*model.DataScopeConfig, error)
	ResetDataScopeConfig(ctx context.Context, roleID uint64) error
}

type dataScopeConfigRepository struct{ *Repository }

func NewDataScopeConfigRepository(repository *Repository) DataScopeConfigRepository {
	return &dataScopeConfigRepository{Repository: repository}
}

func roleDeptIDs(db *gorm.DB, roleID uint64) ([]uint64, error) {
	ids := make([]uint64, 0)
	if err := db.Table("system_role_depts").Where("role_id = ?", roleID).Order("dept_id").Pluck("dept_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *dataScopeConfigRepository) ListDataScopeConfig(ctx context.Context) ([]model.DataScopeConfig, error) {
	var roles []model.SystemRole
	if err := r.db.WithContext(ctx).Order("id").Find(&roles).Error; err != nil {
		return nil, err
	}
	var rows []model.RoleDept
	if err := r.db.WithContext(ctx).Order("dept_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	byRole := make(map[uint64][]uint64, len(roles))
	for _, row := range rows {
		byRole[row.RoleID] = append(byRole[row.RoleID], row.DeptID)
	}
	configs := make([]model.DataScopeConfig, 0, len(roles))
	for _, role := range roles {
		ids := byRole[role.ID]
		if ids == nil {
			ids = make([]uint64, 0)
		}
		configs = append(configs, model.NewDataScopeConfig(role, ids))
	}
	return configs, nil
}

func (r *dataScopeConfigRepository) GetDataScopeConfig(ctx context.Context, roleID uint64) (*model.DataScopeConfig, error) {
	var role model.SystemRole
	if err := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: roleID}).First(&role).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrDataScopeNotFound
		}
		return nil, err
	}
	ids, err := roleDeptIDs(r.db.WithContext(ctx), roleID)
	if err != nil {
		return nil, err
	}
	config := model.NewDataScopeConfig(role, ids)
	return &config, nil
}

func (r *dataScopeConfigRepository) SetDataScopeConfig(ctx context.Context, roleID uint64, payload model.DataScopeConfigPayload) (*model.DataScopeConfig, error) {
	err := r.iamWrite(ctx, func(tx *gorm.DB) error {
		var role model.SystemRole
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", roleID).First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrDataScopeNotFound
			}
			return err
		}
		// 复用既有越权保护：管理者只能配置自身权限范围覆盖的角色。
		if err := roleRecipients(tx, ctx, roleID); err != nil {
			return err
		}
		// 在角色锁内重新判断，防止并发新增或旧页面覆盖其他管理员的配置。
		if model.RequiredCode(ctx) == model.PermissionDataScopeCreate {
			ids, err := roleDeptIDs(tx, roleID)
			if err != nil {
				return err
			}
			if !model.NewDataScopeConfig(role, ids).Unconfigured {
				return iamConflict("该角色已有数据范围配置，请刷新后使用「设置」修改")
			}
			if *payload.DataScope == model.DataScopeSelf {
				return iamInvalid("仅本人是默认范围，无需新增配置")
			}
		}
		if *payload.DataScope == model.DataScopeCustom && len(payload.DeptIDs) > 0 {
			var count int64
			if err := tx.Model(&model.SystemDept{}).Where("id IN ? AND enabled = ?", payload.DeptIDs, true).Count(&count).Error; err != nil {
				return err
			}
			if count != int64(len(payload.DeptIDs)) {
				return iamInvalid("自定义部门不存在或已停用")
			}
		}
		if err := updateIAMVersion(tx, &role, roleID, role.Version, map[string]any{"data_scope": *payload.DataScope}); err != nil {
			return err
		}
		if err := tx.Where("role_id=?", roleID).Delete(&model.RoleDept{}).Error; err != nil {
			return err
		}
		for _, id := range payload.DeptIDs {
			if err := tx.Create(&model.RoleDept{RoleID: roleID, DeptID: id}).Error; err != nil {
				return err
			}
		}
		if err := roleRecipients(tx, ctx, roleID); err != nil {
			return err
		}
		return revokeRole(tx, roleID)
	})
	if err != nil {
		return nil, err
	}
	return r.GetDataScopeConfig(ctx, roleID)
}

func (r *dataScopeConfigRepository) ResetDataScopeConfig(ctx context.Context, roleID uint64) error {
	return r.iamWrite(ctx, func(tx *gorm.DB) error {
		var role model.SystemRole
		if err := tx.Where("id=?", roleID).First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return model.ErrDataScopeNotFound
			}
			return err
		}
		if err := roleRecipients(tx, ctx, roleID); err != nil {
			return err
		}
		if err := updateIAMVersion(tx, &role, roleID, role.Version, map[string]any{"data_scope": model.DataScopeSelf}); err != nil {
			return err
		}
		if err := tx.Where("role_id=?", roleID).Delete(&model.RoleDept{}).Error; err != nil {
			return err
		}
		if err := roleRecipients(tx, ctx, roleID); err != nil {
			return err
		}
		return revokeRole(tx, roleID)
	})
}
