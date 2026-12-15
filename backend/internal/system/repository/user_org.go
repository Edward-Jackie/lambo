package repository

import (
	"context"
	"errors"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
)

// 用户归属选项沿用当前用户动作的范围，不能借查询权限放宽新增或编辑范围。
func (r *systemUserRepository) UserOrgOptions(ctx context.Context) (*model.UserOrgOptions, error) {
	scope, ok := model.DataScopeFromContext(ctx)
	if !ok || scope.ActorID == 0 || scope.ActorID != model.ActorID(ctx) {
		return nil, model.ErrIAMForbidden
	}
	action := model.RequiredCode(ctx)
	if action != model.PermissionUserQuery && action != model.PermissionUserCreate && action != model.PermissionUserUpdate {
		return nil, model.ErrIAMForbidden
	}
	scopes := scope.Alternatives
	if len(scopes) == 0 {
		scopes = []model.ScopeContext{scope}
	}
	// 查询保留停用项以查找存量用户，新增、编辑仅可分配启用中的归属。
	query := action == model.PermissionUserQuery
	db := r.db.WithContext(ctx)
	if !query {
		db = db.Where("enabled = ?", true)
	}
	depts, err := allDepts(db.Session(&gorm.Session{}).Select("id", "name", "ancestors").Order("sort"))
	if err != nil {
		return nil, err
	}
	posts, err := allPosts(db.Session(&gorm.Session{}).Select("id", "name").Order("sort"))
	if err != nil {
		return nil, err
	}
	canSelect := func(id uint64, ancestors string) bool {
		subject := grantSubject{DeptID: id, Ancestors: ancestors}
		if query && id == scope.DeptID {
			// 仅本人可以按自己的归属筛选，但不能借此为他人分配部门。
			subject.ID = scope.ActorID
		}
		return reachable(scopes, subject)
	}
	options := &model.UserOrgOptions{
		Depts: make([]model.UserOrgOption, 0),
		Posts: make([]model.UserOrgOption, 0, len(posts)),
	}
	if canSelect(0, "") {
		options.Depts = append(options.Depts, model.UserOrgOption{ID: 0, Name: "未分配"})
		options.DefaultDeptID = new(uint64)
	}
	for _, dept := range depts {
		if !canSelect(dept.ID, dept.Ancestors) {
			continue
		}
		options.Depts = append(options.Depts, model.UserOrgOption{ID: dept.ID, Name: dept.Name})
		if options.DefaultDeptID == nil && dept.ID == scope.DeptID {
			options.DefaultDeptID = &dept.ID
		}
	}
	if len(options.Depts) == 1 {
		options.DefaultDeptID = &options.Depts[0].ID
	}
	for _, post := range posts {
		options.Posts = append(options.Posts, model.UserOrgOption{ID: post.ID, Name: post.Name})
	}
	return options, nil
}

// 与部门删除、停用共用 IAM 写锁。仅本人范围允许保留原归属，不授予调动部门的能力。
func checkUserDept(tx *gorm.DB, ctx context.Context, id uint64) error {
	actor, err := grantActor(tx)
	if err != nil {
		return err
	}
	var dept model.SystemDept
	if id != 0 {
		err := tx.Select("id", "ancestors").Where("id = ? AND enabled = ?", id, true).First(&dept).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return iamInvalid("所属部门不存在或已停用")
		}
		if err != nil {
			return err
		}
	}
	if !reachableDept(actor.ExecutionScopes[model.RequiredCode(ctx)], grantSubject{DeptID: id, Ancestors: dept.Ancestors}) {
		return model.ErrIAMForbidden
	}
	return nil
}
