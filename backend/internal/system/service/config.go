package service

import (
	"context"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
)

// ConfigService 参数配置的读取与维护。
type ConfigService interface {
	ListConfig(ctx context.Context, query model.ConfigQuery) (*model.ConfigPage, error)
	GetConfig(ctx context.Context, id uint64) (*model.SystemConfig, error)
	CreateConfig(ctx context.Context, payload model.ConfigPayload) (*model.SystemConfig, error)
	UpdateConfig(ctx context.Context, id uint64, payload model.ConfigPayload) (*model.SystemConfig, error)
	DeleteConfig(ctx context.Context, id uint64) error
	// GetByKey 按 key 读取完整记录（后端维护用）。
	GetByKey(ctx context.Context, query model.ConfigReadQuery) (*model.SystemConfig, error)
	// ListByPrefix 按前缀批量读取完整记录（后端维护用）。
	ListByPrefix(ctx context.Context, query model.ConfigReadQuery) ([]model.SystemConfig, error)
	// Public 可下发前端参数：强制剔除运行密钥，仅返回最小视图。
	Public(ctx context.Context, query model.ConfigReadQuery) ([]model.PublicConfig, error)
}

type configService struct {
	*Service
	configRepository repository.ConfigRepository
}

func NewConfigService(service *Service, repo repository.ConfigRepository) ConfigService {
	return &configService{Service: service, configRepository: repo}
}

func (s *configService) ListConfig(ctx context.Context, query model.ConfigQuery) (*model.ConfigPage, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.configRepository.ListConfig(ctx, query)
}

func (s *configService) GetConfig(ctx context.Context, id uint64) (*model.SystemConfig, error) {
	if err := model.ValidateConfigID(id); err != nil {
		return nil, err
	}
	return s.configRepository.GetConfig(ctx, id)
}

func (s *configService) CreateConfig(ctx context.Context, payload model.ConfigPayload) (*model.SystemConfig, error) {
	payload.ApplyDefaults()
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	item := &model.SystemConfig{
		Key: *payload.Key, Value: *payload.Value, DefaultValue: *payload.DefaultValue,
		ValueType: *payload.ValueType, Kind: *payload.Kind, Remark: payload.Remark,
	}
	if err := s.configRepository.CreateConfig(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *configService) UpdateConfig(ctx context.Context, id uint64, payload model.ConfigPayload) (*model.SystemConfig, error) {
	if err := model.ValidateConfigID(id); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	return s.configRepository.UpdateConfig(ctx, id, payload)
}

func (s *configService) DeleteConfig(ctx context.Context, id uint64) error {
	if err := model.ValidateConfigID(id); err != nil {
		return err
	}
	return s.configRepository.DeleteConfig(ctx, id)
}

func (s *configService) GetByKey(ctx context.Context, query model.ConfigReadQuery) (*model.SystemConfig, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	if query.Key == "" {
		return nil, model.ErrConfigInvalid
	}
	return s.configRepository.GetConfigByKey(ctx, query.Key)
}

func (s *configService) ListByPrefix(ctx context.Context, query model.ConfigReadQuery) ([]model.SystemConfig, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	prefix := query.Prefix
	if prefix == "" {
		prefix = query.Key
	}
	return s.configRepository.ListByPrefix(ctx, prefix)
}

// Public 只暴露非密钥的可下发参数，运行密钥绝不进入此接口。
func (s *configService) Public(ctx context.Context, query model.ConfigReadQuery) ([]model.PublicConfig, error) {
	// Public 允许空前缀（取全部），故不套用要求必填的 Validate。
	prefix := query.Prefix
	if prefix == "" {
		prefix = query.Key
	}
	configs, err := s.configRepository.ListPublic(ctx)
	if err != nil {
		return nil, err
	}
	return model.FilterPublicConfigs(configs, prefix), nil
}
