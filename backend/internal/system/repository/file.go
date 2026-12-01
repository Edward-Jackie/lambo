package repository

import (
	"context"
	"errors"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// FileRepository 文件元数据的持久化接口；文件内容由 service 落到本地磁盘。
type FileRepository interface {
	ListFile(ctx context.Context, query model.FileQuery) (*model.FilePage, error)
	GetFile(ctx context.Context, id uint64) (*model.SystemFile, error)
	CreateFile(ctx context.Context, item *model.SystemFile) error
	DeleteFile(ctx context.Context, id uint64) error
}

type fileRepository struct{ *Repository }

func NewFileRepository(repository *Repository) FileRepository {
	return &fileRepository{Repository: repository}
}

func (r *fileRepository) ListFile(ctx context.Context, query model.FileQuery) (*model.FilePage, error) {
	db := r.db.WithContext(ctx).Model(&model.SystemFile{})
	if query.Name != nil {
		value := "%" + p1EscapeLike(*query.Name) + "%"
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "name"}, value}})
	}
	if query.Extension != nil && *query.Extension != "" {
		db = db.Where(clause.Eq{Column: "extension", Value: *query.Extension})
	}
	if query.UploaderID != nil {
		db = db.Where(clause.Eq{Column: "uploader_id", Value: *query.UploaderID})
	}
	result := &model.FilePage{Items: make([]model.SystemFile, 0)}
	if err := db.Count(&result.Total).Error; err != nil {
		return nil, err
	}
	err := db.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true}).
		Scopes(pagination.Scope(query.Page, query.PageSize)).Find(&result.Items).Error
	return result, err
}

func (r *fileRepository) GetFile(ctx context.Context, id uint64) (*model.SystemFile, error) {
	var item model.SystemFile
	err := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	return &item, fileRepositoryError(err)
}

func (r *fileRepository) CreateFile(ctx context.Context, item *model.SystemFile) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		return model.ValidateFileID(item.ID)
	})
}

func (r *fileRepository) DeleteFile(ctx context.Context, id uint64) error {
	result := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).Delete(&model.SystemFile{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return model.ErrFileNotFound
	}
	return nil
}

func fileRepositoryError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrFileNotFound
	}
	return err
}
