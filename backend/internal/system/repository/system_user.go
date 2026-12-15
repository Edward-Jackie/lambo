// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SystemUserRepository interface {
	UserOrgOptions(ctx context.Context) (*model.UserOrgOptions, error)
	ListSystemUser(ctx context.Context, query model.SystemUserQuery) (*model.SystemUserPage, error)
	GetSystemUser(ctx context.Context, id uint64) (*model.SystemUser, error)
	CreateSystemUser(ctx context.Context, item *model.SystemUser) error
	UpdateSystemUser(ctx context.Context, id uint64, payload model.SystemUserPayload) (*model.SystemUser, error)
	DeleteSystemUser(ctx context.Context, id uint64) error
	ResetSystemUserPassword(ctx context.Context, id uint64, hash string, matches func(string) bool) error
}

type systemUserRepository struct{ *Repository }

func NewSystemUserRepository(repository *Repository) SystemUserRepository {
	return &systemUserRepository{Repository: repository}
}

func (r *systemUserRepository) ListSystemUser(ctx context.Context, query model.SystemUserQuery) (*model.SystemUserPage, error) {
	db, err := ApplyDataScope(ctx, r.db.WithContext(ctx).Model(&model.SystemUser{}), "dept_id", "id")
	if err != nil {
		return nil, err
	}
	if query.RoleID != nil {
		db = db.Where("id IN (?)", r.db.Model(&model.AccountRole{}).Select("account_id").Where("role_id=?", *query.RoleID))
	}
	if query.PostID != nil {
		db = db.Where("id IN (?)", r.db.WithContext(ctx).Model(&model.AccountPost{}).Select("account_id").Where("post_id=?", *query.PostID))
	}
	if query.DeptID != nil && *query.DeptID == 0 {
		db = db.Where("dept_id = ?", 0)
	} else if query.DeptID != nil {
		// 按部门筛选含「本部门及以下」：祖先路径前缀匹配，参数全部绑定。
		var ancestors []string
		if err := r.db.WithContext(ctx).Table("system_dept").Where("id=?", *query.DeptID).Pluck("ancestors", &ancestors).Error; err != nil {
			return nil, err
		}
		value := ""
		if len(ancestors) > 0 {
			value = ancestors[0]
		}
		expr, err := deptTreeCondition("dept_id", *query.DeptID, value)
		if err != nil {
			return nil, err
		}
		db = db.Where(expr)
	}
	if query.Username != nil {

		// 固定转义符使用户输入中的通配符按字面匹配，条件值始终参数化。
		value := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(*query.Username)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "username"}, "%" + value + "%"}})

	}
	if query.RealName != nil {

		// 固定转义符使用户输入中的通配符按字面匹配，条件值始终参数化。
		value := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(*query.RealName)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "real_name"}, "%" + value + "%"}})

	}
	if query.Enabled != nil {
		db = db.Where(clause.Eq{Column: "enabled", Value: *query.Enabled})
	}
	result := &model.SystemUserPage{Items: make([]model.SystemUser, 0)}
	if err := db.Count(&result.Total).Error; err != nil {
		return nil, err
	}
	err = db.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true}).
		Scopes(pagination.Scope(query.Page, query.PageSize)).Find(&result.Items).Error
	if err == nil {
		err = enrichUsers(r.db.WithContext(ctx), result.Items)
	}
	return result, err
}

func (r *systemUserRepository) GetSystemUser(ctx context.Context, id uint64) (*model.SystemUser, error) {
	var item model.SystemUser
	db, err := ApplyDataScope(ctx, r.db.WithContext(ctx).Model(&model.SystemUser{}), "dept_id", "id")
	if err != nil {
		return nil, err
	}
	err = db.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	if err == nil {
		items := []model.SystemUser{item}
		err = enrichUsers(r.db.WithContext(ctx), items)
		item = items[0]
	}
	return &item, systemUserRepositoryError(err)
}

// 在 IAM 写锁内分别按唯一索引查重，包含停用用户。个人资料不修改登录账号。
func checkAccountUnique(tx *gorm.DB, selfID uint64, username, realName string) error {
	for _, field := range []struct {
		column, value string
		conflict      error
	}{
		{"username", username, model.ErrUsernameExists},
		{"real_name", realName, model.ErrRealNameExists},
	} {
		if field.value == "" {
			continue
		}
		query := tx.Model(&model.SystemUser{}).Select("1").Where(clause.Eq{Column: clause.Column{Name: field.column}, Value: field.value})
		if selfID != 0 {
			query = query.Where("id <> ?", selfID)
		}
		var exists bool
		if err := tx.Raw("SELECT EXISTS (?)", query).Scan(&exists).Error; err != nil {
			return err
		}
		if exists {
			return field.conflict
		}
	}
	return nil
}

func (r *systemUserRepository) CreateSystemUser(ctx context.Context, item *model.SystemUser) error {
	return r.iamWrite(ctx, func(tx *gorm.DB) error {
		if err := checkUserDept(tx, ctx, item.DeptID); err != nil {
			return err
		}
		if err := checkAccountUnique(tx, 0, item.Username, item.RealName); err != nil {
			return err
		}
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		// 数字 ID 超出前端安全范围时回滚，避免保存后产生无法精确读取的记录。
		if err := model.ValidateSystemUserID(item.ID); err != nil {
			return err
		}
		if err := rememberCredential(tx, ctx, item.ID, true); err != nil {
			return err
		}
		if err := setAccountRoles(tx, ctx, item.ID, item.RoleIDs); err != nil {
			return err
		}
		return setAccountPosts(tx, item.ID, item.PostIDs)
	})
}

func (r *systemUserRepository) UpdateSystemUser(ctx context.Context, id uint64, payload model.SystemUserPayload) (*model.SystemUser, error) {
	var item model.SystemUser
	err := r.iamWrite(ctx, func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error; err != nil {
			return err
		}
		var oldRoles []uint64
		if err := tx.Model(&model.AccountRole{}).Where("account_id=?", id).Pluck("role_id", &oldRoles).Error; err != nil {
			return err
		}
		if err := userRolesAllowed(tx, ctx, id, oldRoles, false); err != nil {
			return err
		}
		if item.Username != *payload.Username || item.RealName != *payload.RealName {
			if err := checkAccountUnique(tx, id, *payload.Username, *payload.RealName); err != nil {
				return err
			}
		}
		// 使用字段白名单和 map 保留零值，缺省的可选字段写入 NULL；不修改只读字段。
		// dept_id/postIds 缺省时保持原关联，避免尚未携带新字段的客户端误清空归属。
		values := map[string]interface{}{
			"username":  payload.Username,
			"real_name": payload.RealName,
			"enabled":   payload.Enabled,
			"remark":    payload.Remark,
		}
		if payload.DeptID != nil && *payload.DeptID != item.DeptID {
			if err := checkUserDept(tx, ctx, *payload.DeptID); err != nil {
				return err
			}
			values["dept_id"] = *payload.DeptID
		}
		if err := updateIAMVersion(tx, &item, id, payload.Version, values); err != nil {
			return err
		}
		if err := setAccountRoles(tx, ctx, id, payload.RoleIDs); err != nil {
			return err
		}
		if payload.PostIDs != nil {
			if err := setAccountPosts(tx, id, payload.PostIDs); err != nil {
				return err
			}
		}
		if err := revokeAccount(tx, id); err != nil {
			return err
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	})
	if err == nil {
		items := []model.SystemUser{item}
		err = enrichUsers(r.db.WithContext(ctx), items)
		item = items[0]
	}
	return &item, systemUserRepositoryError(err)
}

func (r *systemUserRepository) DeleteSystemUser(ctx context.Context, id uint64) error {
	return r.iamWrite(ctx, func(tx *gorm.DB) error {
		var item model.SystemUser
		if err := tx.First(&item, id).Error; err != nil {
			return systemUserRepositoryError(err)
		}
		var ids []uint64
		if err := tx.Model(&model.AccountRole{}).Where("account_id=?", id).Pluck("role_id", &ids).Error; err != nil {
			return err
		}
		if err := userRolesAllowed(tx, ctx, id, ids, false); err != nil {
			return err
		}
		if err := tx.Where("account_id=?", id).Delete(&model.AccountRole{}).Error; err != nil {
			return err
		}
		if err := tx.Where("account_id=?", id).Delete(&model.AccountPost{}).Error; err != nil {
			return err
		}
		if err := revokeAccount(tx, id); err != nil {
			return err
		}
		if err := tx.Where("account_id=? OR holder_id=?", id, id).Delete(&model.AccountCredentialHolder{}).Error; err != nil {
			return err
		}
		if err := tx.Where("account_id=?", id).Delete(&model.AccountProfile{}).Error; err != nil {
			return err
		}
		return tx.Delete(&item).Error
	})
}
func (r *systemUserRepository) ResetSystemUserPassword(ctx context.Context, id uint64, hash string, matches func(string) bool) error {
	return r.iamWrite(ctx, func(tx *gorm.DB) error {
		var item model.SystemUser
		if err := tx.First(&item, id).Error; err != nil {
			return systemUserRepositoryError(err)
		}
		var ids []uint64
		if err := tx.Model(&model.AccountRole{}).Where("account_id=?", id).Pluck("role_id", &ids).Error; err != nil {
			return err
		}
		if err := userRolesAllowed(tx, ctx, id, ids, true); err != nil {
			return err
		}
		// 密码摘要含随机盐，必须用锁内读出的原摘要判断密码是否真的改变。
		changed := !matches(item.PasswordHash)
		if err := tx.Model(&item).Update("password_hash", hash).Error; err != nil {
			return err
		}
		if err := rememberCredential(tx, ctx, id, changed); err != nil {
			return err
		}
		return revokeAccount(tx, id)
	})
}

func systemUserRepositoryError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrSystemUserNotFound
	}
	return err
}
