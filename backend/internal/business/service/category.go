// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package service

import (
	"context"
	"fmt"
	"github.com/Edward-Jackie/lambo/backend/pkg/excel"

	"github.com/Edward-Jackie/lambo/backend/internal/business/model"
	"github.com/Edward-Jackie/lambo/backend/internal/business/repository"
)

type CategoryService interface {
	ListCategory(ctx context.Context, query model.CategoryQuery) (*model.CategoryPage, error)
	ExportCategory(ctx context.Context, query model.CategoryQuery, ids []uint64) ([]byte, int, error)
	CategoryImportTemplate() ([]byte, error)
	ImportCategory(ctx context.Context, data []byte) (int, error)
	BatchDeleteCategory(ctx context.Context, ids []uint64) error
	GetCategory(ctx context.Context, id uint64) (*model.Category, error)
	CreateCategory(ctx context.Context, payload model.CategoryPayload) (*model.Category, error)
	UpdateCategory(ctx context.Context, id uint64, payload model.CategoryPayload) (*model.Category, error)
	DeleteCategory(ctx context.Context, id uint64) error
}

type categoryService struct {
	*Service
	categoryRepository repository.CategoryRepository
}

func NewCategoryService(service *Service, repo repository.CategoryRepository) CategoryService {
	return &categoryService{Service: service, categoryRepository: repo}
}

func (s *categoryService) ListCategory(ctx context.Context, query model.CategoryQuery) (*model.CategoryPage, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.categoryRepository.ListCategory(ctx, query)
}

func (s *categoryService) GetCategory(ctx context.Context, id uint64) (*model.Category, error) {
	if err := model.ValidateCategoryID(id); err != nil {
		return nil, err
	}
	return s.categoryRepository.GetCategory(ctx, id)
}

func (s *categoryService) CreateCategory(ctx context.Context, payload model.CategoryPayload) (*model.Category, error) {
	item, err := prepareCategory(payload)
	if err != nil {
		return nil, err
	}
	if err := s.categoryRepository.CreateCategory(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

// 手动新增与整表导入采用同一套默认值、只读字段和校验规则。
func prepareCategory(payload model.CategoryPayload) (*model.Category, error) {
	payload.ApplyDefaults()
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	item := &model.Category{

		Name:   *payload.Name,
		Status: *payload.Status,
		Sort:   *payload.Sort,
		Remark: payload.Remark,
	}
	return item, nil
}

func (s *categoryService) UpdateCategory(ctx context.Context, id uint64, payload model.CategoryPayload) (*model.Category, error) {
	if err := model.ValidateCategoryID(id); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	return s.categoryRepository.UpdateCategory(ctx, id, payload)
}

func (s *categoryService) DeleteCategory(ctx context.Context, id uint64) error {
	if err := model.ValidateCategoryID(id); err != nil {
		return err
	}
	return s.categoryRepository.DeleteCategory(ctx, id)
}

func (s *categoryService) BatchDeleteCategory(ctx context.Context, ids []uint64) error {
	if err := validateCategorySelection(ids); err != nil {
		return err
	}
	return s.categoryRepository.BatchDeleteCategory(ctx, ids)
}

func validateCategorySelection(ids []uint64) error {
	if len(ids) == 0 || len(ids) > model.CategoryMaxPageSize {
		return fmt.Errorf("%w: 请选择 1 至 %d 条记录", model.ErrCategoryInvalid, model.CategoryMaxPageSize)
	}
	seen := make(map[uint64]bool, len(ids))
	for _, id := range ids {
		if err := model.ValidateCategoryID(id); err != nil {
			return err
		}
		if seen[id] {
			return fmt.Errorf("%w: 选择的记录重复", model.ErrCategoryInvalid)
		}
		seen[id] = true
	}
	return nil
}

var categoryImportColumns = []excel.Column{
	{Name: "name", Label: "分类名称", Kind: "string", Widget: "", Required: true},
	{Name: "status", Label: "状态", Kind: "number", Widget: "", Required: true,
		Options: []excel.Option{
			{Label: "启用", Value: float64(1), Disabled: false},
			{Label: "停用", Value: float64(0), Disabled: false},
		}},
	{Name: "sort", Label: "排序", Kind: "number", Widget: "", Required: true},
	{Name: "remark", Label: "备注", Kind: "string", Widget: "", Required: false},
}

func (s *categoryService) CategoryImportTemplate() ([]byte, error) {
	return excel.Template(categoryImportColumns)
}

func (s *categoryService) ImportCategory(ctx context.Context, data []byte) (int, error) {
	items, err := excel.Import(ctx, data, categoryImportColumns, prepareCategory)
	if err != nil {
		return 0, err
	}
	if err = s.categoryRepository.ImportCategory(ctx, items); err != nil {
		return 0, err
	}
	return len(items), nil
}

func (s *categoryService) ExportCategory(ctx context.Context, query model.CategoryQuery, ids []uint64) ([]byte, int, error) {
	query.Page, query.PageSize = 1, model.CategoryDefaultPageSize
	if err := query.Validate(); err != nil {
		return nil, 0, err
	}
	if ids != nil {
		if err := validateCategorySelection(ids); err != nil {
			return nil, 0, err
		}
	}
	items, err := s.categoryRepository.ExportCategory(ctx, query, ids)
	if err != nil {
		return nil, 0, err
	}
	columns := []excel.Column{
		{Name: "id", Label: "ID"},
		{Name: "name", Label: "分类名称", Kind: "string", Widget: "", Required: true},
		{Name: "status", Label: "状态", Kind: "number", Widget: "", Required: true,
			Options: []excel.Option{
				{Label: "启用", Value: float64(1), Disabled: false},
				{Label: "停用", Value: float64(0), Disabled: false},
			}},
		{Name: "sort", Label: "排序", Kind: "number", Widget: "", Required: true},
		{Name: "remark", Label: "备注", Kind: "string", Widget: "", Required: false},
	}
	data, err := excel.Export(ctx, columns, items, func(item *model.Category) []any {
		return []any{item.ID, item.Name, item.Status, item.Sort, item.Remark}
	})
	return data, len(items), err
}
