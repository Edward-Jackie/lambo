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

const maxSystemPosts = 1000

type SystemPostRepository interface {
	ListSystemPost(ctx context.Context, query model.SystemPostQuery) (*model.SystemPostPage, error)
	GetSystemPost(ctx context.Context, id uint64) (*model.SystemPost, error)
	CreateSystemPost(ctx context.Context, item *model.SystemPost) error
	UpdateSystemPost(ctx context.Context, id uint64, payload model.SystemPostPayload) (*model.SystemPost, error)
	DeleteSystemPost(ctx context.Context, id uint64) error
}

type systemPostRepository struct{ *Repository }

func NewSystemPostRepository(repository *Repository) SystemPostRepository {
	return &systemPostRepository{Repository: repository}
}

func allPosts(tx *gorm.DB) ([]model.SystemPost, error) {
	items := make([]model.SystemPost, 0)
	if err := tx.Order("id").Limit(maxSystemPosts + 1).Find(&items).Error; err != nil {
		return nil, err
	}
	if len(items) > maxSystemPosts {
		return nil, iamConflict("岗位超过当前支持的 1000 项上限")
	}
	return items, nil
}

// checkPostCodeUnique 是编码唯一的应用层校验（数据库另有唯一索引兜底）。
// selfID 用于编辑时排除自身。
func checkPostCodeUnique(all []model.SystemPost, selfID uint64, code string) error {
	for _, p := range all {
		if p.ID != selfID && p.Code == code {
			return iamInvalid("岗位编码已存在")
		}
	}
	return nil
}

// setAccountPosts 在事务内替换账号的岗位关联。postIDs 为 nil 表示清空岗位，
// 因为账号创建流程当前不携带岗位，不能把 nil 当作错误而破坏既有创建逻辑。
func setAccountPosts(tx *gorm.DB, id uint64, postIDs []uint64) error {
	if len(postIDs) > 100 {
		return iamInvalid("岗位最多 100 个")
	}
	ids, err := uniqueIDs(postIDs)
	if err != nil {
		return err
	}
	if len(ids) > 0 {
		var count int64
		if err := tx.Model(&model.SystemPost{}).Where("id IN ? AND enabled = ?", ids, true).Count(&count).Error; err != nil {
			return err
		}
		if count != int64(len(ids)) {
			return iamInvalid("岗位不存在或已停用")
		}
	}
	if err := tx.Where("account_id=?", id).Delete(&model.AccountPost{}).Error; err != nil {
		return err
	}
	for _, pid := range ids {
		if err := tx.Create(&model.AccountPost{AccountID: id, PostID: pid}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *systemPostRepository) ListSystemPost(ctx context.Context, query model.SystemPostQuery) (*model.SystemPostPage, error) {
	db := r.db.WithContext(ctx).Model(&model.SystemPost{})
	if query.Code != nil {
		// 固定转义符使用户输入中的通配符按字面匹配，条件值始终参数化。
		value := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(*query.Code)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "code"}, "%" + value + "%"}})
	}
	if query.Name != nil {
		value := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(*query.Name)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "name"}, "%" + value + "%"}})
	}
	if query.Enabled != nil {
		db = db.Where(clause.Eq{Column: "enabled", Value: *query.Enabled})
	}
	result := &model.SystemPostPage{Items: make([]model.SystemPost, 0)}
	if err := db.Count(&result.Total).Error; err != nil {
		return nil, err
	}
	err := db.Order(clause.OrderByColumn{Column: clause.Column{Name: "sort"}}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}}).
		Scopes(pagination.Scope(query.Page, query.PageSize)).Find(&result.Items).Error
	return result, err
}

func (r *systemPostRepository) GetSystemPost(ctx context.Context, id uint64) (*model.SystemPost, error) {
	var item model.SystemPost
	err := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	return &item, systemPostRepositoryError(err)
}

func (r *systemPostRepository) CreateSystemPost(ctx context.Context, item *model.SystemPost) error {
	return r.iamWrite(ctx, func(tx *gorm.DB) error {
		if !iamCodePattern.MatchString(item.Code) {
			return iamInvalid("岗位编码格式无效")
		}
		all, err := allPosts(tx)
		if err != nil {
			return err
		}
		if len(all) >= maxSystemPosts {
			return iamConflict("岗位最多 1000 项")
		}
		if err := checkPostCodeUnique(all, 0, item.Code); err != nil {
			return err
		}
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		return model.ValidateSystemPostID(item.ID)
	})
}

func (r *systemPostRepository) UpdateSystemPost(ctx context.Context, id uint64, payload model.SystemPostPayload) (*model.SystemPost, error) {
	var item model.SystemPost
	err := r.iamWrite(ctx, func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error; err != nil {
			return err
		}
		if !iamCodePattern.MatchString(*payload.Code) {
			return iamInvalid("岗位编码格式无效")
		}
		all, err := allPosts(tx)
		if err != nil {
			return err
		}
		if err := checkPostCodeUnique(all, id, *payload.Code); err != nil {
			return err
		}
		// 使用字段白名单和 map 保留零值；不修改只读字段。
		values := map[string]interface{}{
			"code":    payload.Code,
			"name":    payload.Name,
			"sort":    payload.Sort,
			"enabled": payload.Enabled,
			"remark":  payload.Remark,
		}
		if err := tx.Model(&item).Updates(values).Error; err != nil {
			return err
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	})
	return &item, systemPostRepositoryError(err)
}

func (r *systemPostRepository) DeleteSystemPost(ctx context.Context, id uint64) error {
	return r.iamWrite(ctx, func(tx *gorm.DB) error {
		var item model.SystemPost
		if err := tx.First(&item, id).Error; err != nil {
			return systemPostRepositoryError(err)
		}
		if err := tx.Where("post_id=?", id).Delete(&model.AccountPost{}).Error; err != nil {
			return err
		}
		return tx.Delete(&item).Error
	})
}

func systemPostRepositoryError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrSystemPostNotFound
	}
	return err
}
