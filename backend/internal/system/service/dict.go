package service

import (
	"context"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
)

// DictService 字典类型与字典成员的业务接口。
type DictService interface {
	ListDictTypes(ctx context.Context, query model.DictTypeQuery) (*model.DictTypePage, error)
	GetDictType(ctx context.Context, id uint64) (*model.DictType, error)
	CreateDictType(ctx context.Context, payload model.DictTypePayload) (*model.DictType, error)
	UpdateDictType(ctx context.Context, id uint64, payload model.DictTypePayload) (*model.DictType, error)
	DeleteDictType(ctx context.Context, id uint64) error

	ListDictItems(ctx context.Context, query model.DictItemQuery) (*model.DictItemPage, error)
	GetDictItem(ctx context.Context, id uint64) (*model.DictItem, error)
	CreateDictItem(ctx context.Context, payload model.DictItemPayload) (*model.DictItem, error)
	UpdateDictItem(ctx context.Context, id uint64, payload model.DictItemPayload) (*model.DictItem, error)
	DeleteDictItem(ctx context.Context, id uint64) error

	Options(ctx context.Context, codes []string) (*model.DictOptionBatch, error)
	Resolve(ctx context.Context, payload model.DictResolvePayload) ([]model.ResolvedDictValue, error)
}

type dictService struct {
	*Service
	dictRepository repository.DictRepository
}

func NewDictService(service *Service, repo repository.DictRepository) DictService {
	return &dictService{Service: service, dictRepository: repo}
}

func (s *dictService) ListDictTypes(ctx context.Context, query model.DictTypeQuery) (*model.DictTypePage, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.dictRepository.ListDictTypes(ctx, query)
}

func (s *dictService) GetDictType(ctx context.Context, id uint64) (*model.DictType, error) {
	if err := model.ValidateDictID(id); err != nil {
		return nil, err
	}
	return s.dictRepository.GetDictType(ctx, id)
}

func (s *dictService) CreateDictType(ctx context.Context, payload model.DictTypePayload) (*model.DictType, error) {
	payload.ApplyDefaults()
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	item := &model.DictType{
		Code: *payload.Code, Name: *payload.Name, Enabled: *payload.Enabled, Remark: payload.Remark,
	}
	if err := s.dictRepository.CreateDictType(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *dictService) UpdateDictType(ctx context.Context, id uint64, payload model.DictTypePayload) (*model.DictType, error) {
	if err := model.ValidateDictID(id); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	// 类型编码创建后不可变，避免破坏按编码批量读取的既有引用。
	return s.dictRepository.UpdateDictType(ctx, id, payload)
}

func (s *dictService) DeleteDictType(ctx context.Context, id uint64) error {
	if err := model.ValidateDictID(id); err != nil {
		return err
	}
	return s.dictRepository.DeleteDictType(ctx, id)
}

func (s *dictService) ListDictItems(ctx context.Context, query model.DictItemQuery) (*model.DictItemPage, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.dictRepository.ListDictItems(ctx, query)
}

func (s *dictService) GetDictItem(ctx context.Context, id uint64) (*model.DictItem, error) {
	if err := model.ValidateDictID(id); err != nil {
		return nil, err
	}
	return s.dictRepository.GetDictItem(ctx, id)
}

func (s *dictService) CreateDictItem(ctx context.Context, payload model.DictItemPayload) (*model.DictItem, error) {
	payload.ApplyDefaults()
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	item := &model.DictItem{
		TypeCode: *payload.TypeCode, ItemKey: *payload.ItemKey, Value: *payload.Value,
		Label: *payload.Label, ValueType: *payload.ValueType, Tone: *payload.Tone,
		Sort: *payload.Sort, Enabled: *payload.Enabled, Remark: payload.Remark,
	}
	if err := s.dictRepository.CreateDictItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *dictService) UpdateDictItem(ctx context.Context, id uint64, payload model.DictItemPayload) (*model.DictItem, error) {
	if err := model.ValidateDictID(id); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	return s.dictRepository.UpdateDictItem(ctx, id, payload)
}

func (s *dictService) DeleteDictItem(ctx context.Context, id uint64) error {
	if err := model.ValidateDictID(id); err != nil {
		return err
	}
	return s.dictRepository.DeleteDictItem(ctx, id)
}

func (s *dictService) Options(ctx context.Context, codes []string) (*model.DictOptionBatch, error) {
	return s.dictRepository.Options(ctx, codes)
}

// Resolve 读取历史值：先取该类型全部成员（含停用），再用纯逻辑给出可诊断回显结果。
func (s *dictService) Resolve(ctx context.Context, payload model.DictResolvePayload) ([]model.ResolvedDictValue, error) {
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	items, err := s.dictRepository.ItemsByType(ctx, payload.TypeCode)
	if err != nil {
		return nil, err
	}
	return model.ResolveDictValues(items, payload.Values), nil
}
