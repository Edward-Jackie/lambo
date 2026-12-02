package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ConfigRepository 参数配置的持久化接口。
type ConfigRepository interface {
	ListConfig(ctx context.Context, query model.ConfigQuery) (*model.ConfigPage, error)
	GetConfig(ctx context.Context, id uint64) (*model.SystemConfig, error)
	GetConfigByKey(ctx context.Context, key string) (*model.SystemConfig, error)
	CreateConfig(ctx context.Context, item *model.SystemConfig) error
	UpdateConfig(ctx context.Context, id uint64, payload model.ConfigPayload) (*model.SystemConfig, error)
	DeleteConfig(ctx context.Context, id uint64) error
	// ListByPrefix 按前缀批量读取（后端维护用，返回完整记录）。
	ListByPrefix(ctx context.Context, prefix string) ([]model.SystemConfig, error)
	// ListPublic 读取全部可下发参数，密钥过滤在 service 层统一完成。
	ListPublic(ctx context.Context) ([]model.SystemConfig, error)
}

type configRepository struct{ *Repository }

func NewConfigRepository(repository *Repository) ConfigRepository {
	return &configRepository{Repository: repository}
}

func (r *configRepository) ListConfig(ctx context.Context, query model.ConfigQuery) (*model.ConfigPage, error) {
	db := r.db.WithContext(ctx).Model(&model.SystemConfig{})
	if query.Key != nil {
		db = db.Where(clause.Eq{Column: "config_key", Value: *query.Key})
	}
	if query.Prefix != nil {
		value := p1EscapeLike(*query.Prefix)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "config_key"}, value + "%"}})
	}
	if query.Kind != nil {
		db = db.Where(clause.Eq{Column: "kind", Value: *query.Kind})
	}
	result := &model.ConfigPage{Items: make([]model.SystemConfig, 0)}
	if err := db.Count(&result.Total).Error; err != nil {
		return nil, err
	}
	err := db.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true}).
		Scopes(pagination.Scope(query.Page, query.PageSize)).Find(&result.Items).Error
	return result, err
}

func (r *configRepository) GetConfig(ctx context.Context, id uint64) (*model.SystemConfig, error) {
	var item model.SystemConfig
	err := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	return &item, configRepositoryError(err)
}

func (r *configRepository) GetConfigByKey(ctx context.Context, key string) (*model.SystemConfig, error) {
	var item model.SystemConfig
	err := r.db.WithContext(ctx).Where("config_key = ?", key).First(&item).Error
	return &item, configRepositoryError(err)
}

func (r *configRepository) CreateConfig(ctx context.Context, item *model.SystemConfig) error {
	return configRepositoryError(r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		return model.ValidateConfigID(item.ID)
	}))
}

func (r *configRepository) UpdateConfig(ctx context.Context, id uint64, payload model.ConfigPayload) (*model.SystemConfig, error) {
	var item model.SystemConfig
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error; err != nil {
			return err
		}
		// 参数键创建后不可修改，避免破坏按 key 读取的既有引用。
		values := map[string]interface{}{
			"config_value":  payload.Value,
			"default_value": payload.DefaultValue,
			"value_type":    payload.ValueType,
			"kind":          payload.Kind,
			"remark":        payload.Remark,
		}
		if err := tx.Model(&item).Updates(values).Error; err != nil {
			return err
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	})
	return &item, configRepositoryError(err)
}

func (r *configRepository) DeleteConfig(ctx context.Context, id uint64) error {
	result := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).Delete(&model.SystemConfig{})
	if result.Error != nil {
		return configRepositoryError(result.Error)
	}
	if result.RowsAffected == 0 {
		return model.ErrConfigNotFound
	}
	return nil
}

func (r *configRepository) ListByPrefix(ctx context.Context, prefix string) ([]model.SystemConfig, error) {
	items := make([]model.SystemConfig, 0)
	db := r.db.WithContext(ctx).Model(&model.SystemConfig{})
	if prefix != "" {
		value := p1EscapeLike(prefix)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "config_key"}, value + "%"}})
	}
	err := db.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}}).Find(&items).Error
	return items, err
}

func (r *configRepository) ListPublic(ctx context.Context) ([]model.SystemConfig, error) {
	items := make([]model.SystemConfig, 0)
	err := r.db.WithContext(ctx).Where("kind = ?", model.ConfigKindPublic).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}}).Find(&items).Error
	return items, err
}

func configRepositoryError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrConfigNotFound
	}
	if constraintError(err) == gorm.ErrDuplicatedKey {
		return fmt.Errorf("%w: 参数键已存在", model.ErrConfigInvalid)
	}
	return err
}
