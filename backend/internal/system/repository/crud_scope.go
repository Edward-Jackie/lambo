package repository

import (
	"context"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
)

// ApplyCRUDScope 只使用当前动作的授权快照，防止列表授权被用作写入授权。
func ApplyCRUDScope(ctx context.Context, db *gorm.DB, permission string) (*gorm.DB, error) {
	scope, ok := model.DataScopeFromContext(ctx)
	if !ok || scope.ActorID == 0 || scope.ActorID != model.ActorID(ctx) || model.RequiredCode(ctx) != permission {
		return nil, model.ErrIAMForbidden
	}
	return ApplyDataScope(ctx, db, "dept_id", "created_by")
}

// CRUDOwnership 在写入前用相同的范围条件校验新记录，归属来自已认证账号。
// 自定义可管理的部门不包含本人部门时，禁止在本人部门创建数据。
func CRUDOwnership(ctx context.Context, db *gorm.DB, permission string) (*uint64, *uint64, error) {
	scope, _ := model.DataScopeFromContext(ctx)
	var dept *uint64
	if scope.DeptID != 0 {
		dept = &scope.DeptID
	}
	ownership := "(SELECT ? AS created_by, ? AS dept_id) AS ownership"
	if db.Dialector.Name() == "postgres" {
		// PostgreSQL 的预编译参数需要明确可空归属列的类型。
		ownership = "(SELECT ?::bigint AS created_by, ?::bigint AS dept_id) AS ownership"
	}
	proposed := db.Table(ownership, scope.ActorID, dept)
	query, err := ApplyCRUDScope(ctx, proposed, permission)
	if err != nil {
		return nil, nil, err
	}
	var visible int64
	if err := query.Count(&visible).Error; err != nil {
		return nil, nil, err
	}
	if visible == 0 {
		return nil, nil, model.ErrIAMForbidden
	}
	return &scope.ActorID, dept, nil
}
