// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package service

import (
	"context"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
)

type SystemDeptService interface {
	ListSystemDept(ctx context.Context, query model.SystemDeptQuery) (*model.SystemDeptList, error)
	TreeSystemDept(ctx context.Context) ([]model.SystemDeptNode, error)
	GetSystemDept(ctx context.Context, id uint64) (*model.SystemDept, error)
	CreateSystemDept(ctx context.Context, payload model.SystemDeptPayload) (*model.SystemDept, error)
	UpdateSystemDept(ctx context.Context, id uint64, payload model.SystemDeptPayload) (*model.SystemDept, error)
	DeleteSystemDept(ctx context.Context, id uint64) error
}

type systemDeptService struct {
	*Service
	systemDeptRepository repository.SystemDeptRepository
}

func NewSystemDeptService(service *Service, repo repository.SystemDeptRepository) SystemDeptService {
	return &systemDeptService{Service: service, systemDeptRepository: repo}
}

func (s *systemDeptService) ListSystemDept(ctx context.Context, query model.SystemDeptQuery) (*model.SystemDeptList, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.systemDeptRepository.ListSystemDept(ctx, query)
}

func (s *systemDeptService) TreeSystemDept(ctx context.Context) ([]model.SystemDeptNode, error) {
	return s.systemDeptRepository.TreeSystemDept(ctx)
}

func (s *systemDeptService) GetSystemDept(ctx context.Context, id uint64) (*model.SystemDept, error) {
	if err := model.ValidateSystemDeptID(id); err != nil {
		return nil, err
	}
	return s.systemDeptRepository.GetSystemDept(ctx, id)
}

func (s *systemDeptService) CreateSystemDept(ctx context.Context, payload model.SystemDeptPayload) (*model.SystemDept, error) {
	payload.ApplyDefaults()
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	// ancestors 由 repository 按父链计算，service 不接受前端写入。
	item := &model.SystemDept{
		ParentID: *payload.ParentID,
		Name:     *payload.Name,
		Sort:     *payload.Sort,
		Leader:   payload.Leader,
		Enabled:  *payload.Enabled,
		Remark:   payload.Remark,
	}
	if err := s.systemDeptRepository.CreateSystemDept(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *systemDeptService) UpdateSystemDept(ctx context.Context, id uint64, payload model.SystemDeptPayload) (*model.SystemDept, error) {
	if err := model.ValidateSystemDeptID(id); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	return s.systemDeptRepository.UpdateSystemDept(ctx, id, payload)
}

func (s *systemDeptService) DeleteSystemDept(ctx context.Context, id uint64) error {
	if err := model.ValidateSystemDeptID(id); err != nil {
		return err
	}
	return s.systemDeptRepository.DeleteSystemDept(ctx, id)
}
