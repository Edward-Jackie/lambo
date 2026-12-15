// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/business/model"
	sysrepo "github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/Edward-Jackie/lambo/backend/pkg/excel"
	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CategoryRepository interface {
	ListCategory(ctx context.Context, query model.CategoryQuery) (*model.CategoryPage, error)
	ExportCategory(ctx context.Context, query model.CategoryQuery, ids []uint64) ([]model.Category, error)
	ImportCategory(ctx context.Context, items []model.Category) error
	BatchDeleteCategory(ctx context.Context, ids []uint64) error
	GetCategory(ctx context.Context, id uint64) (*model.Category, error)
	CreateCategory(ctx context.Context, item *model.Category) error
	UpdateCategory(ctx context.Context, id uint64, payload model.CategoryPayload) (*model.Category, error)
	DeleteCategory(ctx context.Context, id uint64) error
}

type categoryRepository struct{ *Repository }

func NewCategoryRepository(repository *Repository) CategoryRepository {
	return &categoryRepository{Repository: repository}
}

// 列表与导出共享相同筛选条件，按各自的动作授权单独应用范围。
func (r *categoryRepository) filterCategory(ctx context.Context, query model.CategoryQuery, permission string) (*gorm.DB, error) {
	db := r.db.WithContext(ctx).Model(&model.Category{})
	db, err := sysrepo.ApplyCRUDScope(ctx, db, permission)
	if err != nil {
		return nil, err
	}
	if query.Name != nil {

		// 固定转义符使用户输入中的通配符按字面匹配，条件值始终参数化。
		value := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(*query.Name)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "name"}, "%" + value + "%"}})

	}
	if query.Status != nil {
		db = db.Where(clause.Eq{Column: "status", Value: *query.Status})
	}
	return db.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true}), nil
}

func (r *categoryRepository) ListCategory(ctx context.Context, query model.CategoryQuery) (*model.CategoryPage, error) {
	db, err := r.filterCategory(ctx, query, "catalog:category:query")
	if err != nil {
		return nil, err
	}
	result := &model.CategoryPage{Items: make([]model.Category, 0)}
	if err := db.Count(&result.Total).Error; err != nil {
		return nil, err
	}
	err = db.Scopes(pagination.Scope(query.Page, query.PageSize)).Find(&result.Items).Error
	return result, err
}

func (r *categoryRepository) ExportCategory(ctx context.Context, query model.CategoryQuery, ids []uint64) ([]model.Category, error) {
	db, err := r.filterCategory(ctx, query, "catalog:category:export")
	if err != nil {
		return nil, err
	}
	// 多查一行以识别超限，敏感字段不读取。
	if ids != nil {
		db = db.Where("id IN ?", ids)
	}
	var items []model.Category
	err = db.Select([]string{"id", "name", "status", "sort", "remark"}).Limit(excel.MaxExportRows + 1).Find(&items).Error
	if err == nil && ids != nil && len(items) != len(ids) {
		return nil, model.ErrCategoryNotFound
	}
	return items, err
}

func (r *categoryRepository) ImportCategory(ctx context.Context, items []model.Category) error {
	if len(items) == 0 || len(items) > excel.MaxImportRows {
		return model.ErrCategoryInvalid
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		owner, dept, err := sysrepo.CRUDOwnership(ctx, tx, "catalog:category:import")
		if err != nil {
			return err
		}
		for i := range items {
			items[i].CreatedBy, items[i].DeptID = owner, dept
		}
		// 按字段数约束每批绑定参数，任一批失败回滚全部新增。
		batchSize := max(1, min(100, 900/(4+5)))
		if err := tx.CreateInBatches(&items, batchSize).Error; err != nil {
			return err
		}
		for i := range items {
			if err := model.ValidateCategoryID(items[i].ID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *categoryRepository) GetCategory(ctx context.Context, id uint64) (*model.Category, error) {
	var item model.Category
	db, err := sysrepo.ApplyCRUDScope(ctx, r.db.WithContext(ctx), "catalog:category:query")
	if err != nil {
		return nil, err
	}
	err = db.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	return &item, categoryRepositoryError(err)
}

func (r *categoryRepository) CreateCategory(ctx context.Context, item *model.Category) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		owner, dept, err := sysrepo.CRUDOwnership(ctx, tx, "catalog:category:create")
		if err != nil {
			return err
		}
		item.CreatedBy, item.DeptID = owner, dept
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		// 数字 ID 超出前端安全范围时回滚，避免保存后产生无法精确读取的记录。
		return model.ValidateCategoryID(item.ID)
	})
}

func (r *categoryRepository) UpdateCategory(ctx context.Context, id uint64, payload model.CategoryPayload) (*model.Category, error) {
	var item model.Category
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scoped, err := sysrepo.ApplyCRUDScope(ctx, tx.Model(&model.Category{}), "catalog:category:update")
		if err != nil {
			return err
		}
		// 三次查询各自从同一个范围条件派生，避免写操作复用锁查询的语句状态。
		tx = scoped.Session(&gorm.Session{})
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error; err != nil {
			return err
		}
		// 使用字段白名单和 map 保留零值，缺省的可选字段写入 NULL；不修改只读字段。
		values := map[string]interface{}{
			"name":   payload.Name,
			"status": payload.Status,
			"sort":   payload.Sort,
			"remark": payload.Remark,
		}
		if err := tx.Model(&item).Updates(values).Error; err != nil {
			return err
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	})
	return &item, categoryRepositoryError(err)
}

func (r *categoryRepository) DeleteCategory(ctx context.Context, id uint64) error {
	return r.BatchDeleteCategory(ctx, []uint64{id})
}

func (r *categoryRepository) BatchDeleteCategory(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return model.ErrCategoryInvalid
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tx, err := sysrepo.ApplyCRUDScope(ctx, tx, "catalog:category:delete")
		if err != nil {
			return err
		}
		result := tx.Where("id IN ?", ids).Delete(&model.Category{})
		if result.Error != nil {
			return result.Error
		}
		// 不区分记录缺失与范围外数据，命中不完整即回滚本次删除。
		if result.RowsAffected != int64(len(ids)) {
			return model.ErrCategoryNotFound
		}
		return nil
	})
}

func categoryRepositoryError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrCategoryNotFound
	}
	return err
}
