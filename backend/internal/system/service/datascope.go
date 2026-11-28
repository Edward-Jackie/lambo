package service

import (
	"context"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
)

// DataScopeService 管理角色的数据范围配置，并提供枚举选项与当前账号范围诊断。
type DataScopeService interface {
	ListDataScopeConfig(ctx context.Context) ([]model.DataScopeConfig, error)
	GetDataScopeConfig(ctx context.Context, roleID uint64) (*model.DataScopeConfig, error)
	SetDataScopeConfig(ctx context.Context, roleID uint64, payload model.DataScopeConfigPayload) (*model.DataScopeConfig, error)
	ResetDataScopeConfig(ctx context.Context, roleID uint64) error
	DataScopeOptions() []model.DataScopeOption
	CurrentScope(ctx context.Context) model.ScopeContext
}

type dataScopeService struct {
	*Service
	dataScopeConfigRepository repository.DataScopeConfigRepository
}

func NewDataScopeService(service *Service, repo repository.DataScopeConfigRepository) DataScopeService {
	return &dataScopeService{Service: service, dataScopeConfigRepository: repo}
}

func (s *dataScopeService) ListDataScopeConfig(ctx context.Context) ([]model.DataScopeConfig, error) {
	return s.dataScopeConfigRepository.ListDataScopeConfig(ctx)
}

func (s *dataScopeService) GetDataScopeConfig(ctx context.Context, roleID uint64) (*model.DataScopeConfig, error) {
	if err := model.ValidateDataScopeRoleID(roleID); err != nil {
		return nil, err
	}
	return s.dataScopeConfigRepository.GetDataScopeConfig(ctx, roleID)
}

func (s *dataScopeService) SetDataScopeConfig(ctx context.Context, roleID uint64, payload model.DataScopeConfigPayload) (*model.DataScopeConfig, error) {
	if err := model.ValidateDataScopeRoleID(roleID); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	return s.dataScopeConfigRepository.SetDataScopeConfig(ctx, roleID, payload)
}

func (s *dataScopeService) ResetDataScopeConfig(ctx context.Context, roleID uint64) error {
	if err := model.ValidateDataScopeRoleID(roleID); err != nil {
		return err
	}
	return s.dataScopeConfigRepository.ResetDataScopeConfig(ctx, roleID)
}

func (s *dataScopeService) DataScopeOptions() []model.DataScopeOption {
	return model.DataScopeOptions()
}

// CurrentScope 返回当前请求的数据范围快照；缺失时按默认拒绝退化为仅本人。
func (s *dataScopeService) CurrentScope(ctx context.Context) model.ScopeContext {
	if scope, ok := model.DataScopeFromContext(ctx); ok {
		return scope
	}
	return model.ScopeContext{ActorID: model.ActorID(ctx), Scope: model.DataScopeSelf}
}
