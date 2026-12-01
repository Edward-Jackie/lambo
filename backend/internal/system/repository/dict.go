package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DictRepository 字典类型与字典成员的持久化接口。
type DictRepository interface {
	ListDictTypes(ctx context.Context, query model.DictTypeQuery) (*model.DictTypePage, error)
	GetDictType(ctx context.Context, id uint64) (*model.DictType, error)
	CreateDictType(ctx context.Context, item *model.DictType) error
	UpdateDictType(ctx context.Context, id uint64, payload model.DictTypePayload) (*model.DictType, error)
	DeleteDictType(ctx context.Context, id uint64) error

	ListDictItems(ctx context.Context, query model.DictItemQuery) (*model.DictItemPage, error)
	GetDictItem(ctx context.Context, id uint64) (*model.DictItem, error)
	CreateDictItem(ctx context.Context, item *model.DictItem) error
	UpdateDictItem(ctx context.Context, id uint64, payload model.DictItemPayload) (*model.DictItem, error)
	DeleteDictItem(ctx context.Context, id uint64) error

	Options(ctx context.Context, codes []string) (*model.DictOptionBatch, error)
	ItemsByType(ctx context.Context, typeCode string) ([]model.DictItem, error)
}

type dictRepository struct{ *Repository }

func NewDictRepository(repository *Repository) DictRepository {
	return &dictRepository{Repository: repository}
}

func (r *dictRepository) ListDictTypes(ctx context.Context, query model.DictTypeQuery) (*model.DictTypePage, error) {
	db := r.db.WithContext(ctx).Model(&model.DictType{})
	if query.Code != nil {
		db = db.Where(clause.Eq{Column: "code", Value: *query.Code})
	}
	if query.Name != nil {
		value := p1EscapeLike(*query.Name)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "name"}, "%" + value + "%"}})
	}
	if query.Enabled != nil {
		db = db.Where(clause.Eq{Column: "enabled", Value: *query.Enabled})
	}
	result := &model.DictTypePage{Items: make([]model.DictType, 0)}
	if err := db.Count(&result.Total).Error; err != nil {
		return nil, err
	}
	err := db.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true}).
		Scopes(pagination.Scope(query.Page, query.PageSize)).Find(&result.Items).Error
	return result, err
}

func (r *dictRepository) GetDictType(ctx context.Context, id uint64) (*model.DictType, error) {
	var item model.DictType
	err := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	return &item, dictRepositoryError(err)
}

func (r *dictRepository) CreateDictType(ctx context.Context, item *model.DictType) error {
	return dictRepositoryError(r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		return model.ValidateDictID(item.ID)
	}))
}

func (r *dictRepository) UpdateDictType(ctx context.Context, id uint64, payload model.DictTypePayload) (*model.DictType, error) {
	var item model.DictType
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error; err != nil {
			return err
		}
		values := map[string]interface{}{
			"name":    payload.Name,
			"enabled": payload.Enabled,
			"remark":  payload.Remark,
		}
		if err := tx.Model(&item).Updates(values).Error; err != nil {
			return err
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	})
	return &item, dictRepositoryError(err)
}

func (r *dictRepository) DeleteDictType(ctx context.Context, id uint64) error {
	return dictRepositoryError(r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.DictItem{}).Where("type_code = (SELECT code FROM system_dict_type WHERE id = ?)", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: 字典类型下仍有成员，请先删除全部成员", model.ErrDictInvalid)
		}
		result := tx.Where(clause.Eq{Column: "id", Value: id}).Delete(&model.DictType{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return model.ErrDictNotFound
		}
		return nil
	}))
}

func (r *dictRepository) ListDictItems(ctx context.Context, query model.DictItemQuery) (*model.DictItemPage, error) {
	db := r.db.WithContext(ctx).Model(&model.DictItem{})
	if query.TypeCode != nil {
		db = db.Where(clause.Eq{Column: "type_code", Value: *query.TypeCode})
	}
	if query.Keyword != nil {
		value := "%" + p1EscapeLike(*query.Keyword) + "%"
		db = db.Where(clause.Expr{SQL: "(? LIKE ? ESCAPE '!' OR ? LIKE ? ESCAPE '!' OR ? LIKE ? ESCAPE '!')",
			Vars: []interface{}{
				clause.Column{Name: "label"}, value,
				clause.Column{Name: "value"}, value,
				clause.Column{Name: "item_key"}, value,
			}})
	}
	if query.ValueType != nil {
		db = db.Where(clause.Eq{Column: "value_type", Value: *query.ValueType})
	}
	if query.Enabled != nil {
		db = db.Where(clause.Eq{Column: "enabled", Value: *query.Enabled})
	}
	result := &model.DictItemPage{Items: make([]model.DictItem, 0)}
	if err := db.Count(&result.Total).Error; err != nil {
		return nil, err
	}
	err := db.Order(clause.OrderByColumn{Column: clause.Column{Name: "sort"}}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}}).
		Scopes(pagination.Scope(query.Page, query.PageSize)).Find(&result.Items).Error
	return result, err
}

func (r *dictRepository) GetDictItem(ctx context.Context, id uint64) (*model.DictItem, error) {
	var item model.DictItem
	err := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	return &item, dictRepositoryError(err)
}

func (r *dictRepository) CreateDictItem(ctx context.Context, item *model.DictItem) error {
	return dictRepositoryError(r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := requireDictType(tx, item.TypeCode); err != nil {
			return err
		}
		var siblings []model.DictItem
		if err := tx.Where("type_code = ?", item.TypeCode).Find(&siblings).Error; err != nil {
			return err
		}
		if err := model.ValidateDictItemUniqueness(siblings, *item, 0); err != nil {
			return err
		}
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		return model.ValidateDictID(item.ID)
	}))
}

func (r *dictRepository) UpdateDictItem(ctx context.Context, id uint64, payload model.DictItemPayload) (*model.DictItem, error) {
	var item model.DictItem
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.DictItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&existing).Error; err != nil {
			return err
		}
		next := mergeDictItem(existing, payload)
		if err := model.CheckDictItemMutation(existing, next.TypeCode, next.ItemKey, next.Value); err != nil {
			return err
		}
		if err := requireDictType(tx, next.TypeCode); err != nil {
			return err
		}
		var siblings []model.DictItem
		if err := tx.Where("type_code = ?", next.TypeCode).Find(&siblings).Error; err != nil {
			return err
		}
		if err := model.ValidateDictItemUniqueness(siblings, next, id); err != nil {
			return err
		}
		values := map[string]interface{}{
			"type_code":  payload.TypeCode,
			"item_key":   payload.ItemKey,
			"value":      payload.Value,
			"label":      payload.Label,
			"value_type": payload.ValueType,
			"tone":       payload.Tone,
			"sort":       payload.Sort,
			"enabled":    payload.Enabled,
			"remark":     payload.Remark,
		}
		if err := tx.Model(&existing).Updates(values).Error; err != nil {
			return err
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	})
	return &item, dictRepositoryError(err)
}

func (r *dictRepository) DeleteDictItem(ctx context.Context, id uint64) error {
	return dictRepositoryError(r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.DictItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&existing).Error; err != nil {
			return err
		}
		if err := model.CheckDictItemDeletion(existing); err != nil {
			return err
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).Delete(&model.DictItem{}).Error
	}))
}

// Options 一次返回多个类型的全部成员（含停用项），供前端下拉与回显共用。
func (r *dictRepository) Options(ctx context.Context, codes []string) (*model.DictOptionBatch, error) {
	batch := &model.DictOptionBatch{Types: make(map[string][]model.DictOption, len(codes))}
	for _, code := range codes {
		batch.Types[code] = make([]model.DictOption, 0)
	}
	if len(codes) == 0 {
		return batch, nil
	}
	var items []model.DictItem
	if err := r.db.WithContext(ctx).Where("type_code IN ?", codes).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "sort"}}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}}).Find(&items).Error; err != nil {
		return nil, err
	}
	for _, item := range items {
		batch.Types[item.TypeCode] = append(batch.Types[item.TypeCode], model.DictOption{
			ItemKey: item.ItemKey, Value: item.Value, Label: item.Label,
			ValueType: item.ValueType, Tone: item.Tone, Sort: item.Sort, Enabled: item.Enabled,
		})
	}
	return batch, nil
}

func (r *dictRepository) ItemsByType(ctx context.Context, typeCode string) ([]model.DictItem, error) {
	items := make([]model.DictItem, 0)
	err := r.db.WithContext(ctx).Where("type_code = ?", typeCode).Find(&items).Error
	return items, err
}

// requireDictType 保证成员引用的字典类型存在。
func requireDictType(tx *gorm.DB, typeCode string) error {
	var count int64
	if err := tx.Model(&model.DictType{}).Where("code = ?", typeCode).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("%w: 所属字典类型 %s 不存在", model.ErrDictInvalid, typeCode)
	}
	return nil
}

// mergeDictItem 用载荷覆盖已有成员，得到「变更后」的完整值，供纯逻辑校验使用。
func mergeDictItem(existing model.DictItem, payload model.DictItemPayload) model.DictItem {
	next := existing
	if payload.TypeCode != nil {
		next.TypeCode = *payload.TypeCode
	}
	if payload.ItemKey != nil {
		next.ItemKey = *payload.ItemKey
	}
	if payload.Value != nil {
		next.Value = *payload.Value
	}
	if payload.Label != nil {
		next.Label = *payload.Label
	}
	if payload.ValueType != nil {
		next.ValueType = *payload.ValueType
	}
	if payload.Tone != nil {
		next.Tone = *payload.Tone
	}
	if payload.Sort != nil {
		next.Sort = *payload.Sort
	}
	if payload.Enabled != nil {
		next.Enabled = *payload.Enabled
	}
	next.Remark = payload.Remark
	return next
}

func p1EscapeLike(value string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(value)
}

// dictRepositoryError 统一把记录不存在、唯一约束冲突转成可读业务错误。
func dictRepositoryError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrDictNotFound
	}
	if p1IsUniqueViolation(err) {
		return fmt.Errorf("%w: 编码、成员稳定标识或存储值重复", model.ErrDictInvalid)
	}
	return err
}

// p1IsUniqueViolation 识别 PostgreSQL 唯一约束冲突，不引入新依赖。
func p1IsUniqueViolation(err error) bool {
	var pg interface{ SQLState() string }
	return errors.As(err, &pg) && pg.SQLState() == "23505"
}
