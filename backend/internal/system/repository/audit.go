package repository

import (
	"context"
	"errors"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AuditRepository 日志审计的持久化接口（追加写、分页查询，不提供编辑）。
type AuditRepository interface {
	ListAuditLog(ctx context.Context, query model.AuditLogQuery, parsed model.ParsedTime) (*model.AuditLogPage, error)
	GetAuditLog(ctx context.Context, id uint64) (*model.AuditLog, error)
	CreateAuditLog(ctx context.Context, item *model.AuditLog) error
	DeleteAuditLog(ctx context.Context, id uint64) error
}

type auditRepository struct{ *Repository }

func NewAuditRepository(repository *Repository) AuditRepository {
	return &auditRepository{Repository: repository}
}

func (r *auditRepository) ListAuditLog(ctx context.Context, query model.AuditLogQuery, parsed model.ParsedTime) (*model.AuditLogPage, error) {
	db := r.db.WithContext(ctx).Model(&model.AuditLog{})
	if query.ActorID != nil {
		db = db.Where(clause.Eq{Column: "actor_id", Value: *query.ActorID})
	}
	if query.Category != nil {
		db = db.Where(clause.Eq{Column: "category", Value: *query.Category})
	}
	if query.Module != nil {
		db = db.Where(clause.Eq{Column: "module", Value: *query.Module})
	}
	if query.Result != nil {
		db = db.Where(clause.Eq{Column: "result", Value: *query.Result})
	}
	if parsed.StartTime != nil {
		db = db.Where("created_at >= ?", *parsed.StartTime)
	}
	if parsed.EndTime != nil {
		db = db.Where("created_at <= ?", *parsed.EndTime)
	}
	result := &model.AuditLogPage{Items: make([]model.AuditLog, 0)}
	if err := db.Count(&result.Total).Error; err != nil {
		return nil, err
	}
	err := db.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true}).
		Scopes(pagination.Scope(query.Page, query.PageSize)).Find(&result.Items).Error
	return result, err
}

func (r *auditRepository) GetAuditLog(ctx context.Context, id uint64) (*model.AuditLog, error) {
	var item model.AuditLog
	err := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	return &item, auditRepositoryError(err)
}

func (r *auditRepository) CreateAuditLog(ctx context.Context, item *model.AuditLog) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		return model.ValidateAuditID(item.ID)
	})
}

func (r *auditRepository) DeleteAuditLog(ctx context.Context, id uint64) error {
	result := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).Delete(&model.AuditLog{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return model.ErrAuditNotFound
	}
	return nil
}

func auditRepositoryError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrAuditNotFound
	}
	return err
}
