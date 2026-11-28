// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package service

import (
	"context"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
)

type SystemPostService interface {
	ListSystemPost(ctx context.Context, query model.SystemPostQuery) (*model.SystemPostPage, error)
	GetSystemPost(ctx context.Context, id uint64) (*model.SystemPost, error)
	CreateSystemPost(ctx context.Context, payload model.SystemPostPayload) (*model.SystemPost, error)
	UpdateSystemPost(ctx context.Context, id uint64, payload model.SystemPostPayload) (*model.SystemPost, error)
	DeleteSystemPost(ctx context.Context, id uint64) error
}

type systemPostService struct {
	*Service
	systemPostRepository repository.SystemPostRepository
}

func NewSystemPostService(service *Service, repo repository.SystemPostRepository) SystemPostService {
	return &systemPostService{Service: service, systemPostRepository: repo}
}

func (s *systemPostService) ListSystemPost(ctx context.Context, query model.SystemPostQuery) (*model.SystemPostPage, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.systemPostRepository.ListSystemPost(ctx, query)
}

func (s *systemPostService) GetSystemPost(ctx context.Context, id uint64) (*model.SystemPost, error) {
	if err := model.ValidateSystemPostID(id); err != nil {
		return nil, err
	}
	return s.systemPostRepository.GetSystemPost(ctx, id)
}

func (s *systemPostService) CreateSystemPost(ctx context.Context, payload model.SystemPostPayload) (*model.SystemPost, error) {
	payload.ApplyDefaults()
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	item := &model.SystemPost{
		Code:    *payload.Code,
		Name:    *payload.Name,
		Sort:    *payload.Sort,
		Enabled: *payload.Enabled,
		Remark:  payload.Remark,
	}
	if err := s.systemPostRepository.CreateSystemPost(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *systemPostService) UpdateSystemPost(ctx context.Context, id uint64, payload model.SystemPostPayload) (*model.SystemPost, error) {
	if err := model.ValidateSystemPostID(id); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	return s.systemPostRepository.UpdateSystemPost(ctx, id, payload)
}

func (s *systemPostService) DeleteSystemPost(ctx context.Context, id uint64) error {
	if err := model.ValidateSystemPostID(id); err != nil {
		return err
	}
	return s.systemPostRepository.DeleteSystemPost(ctx, id)
}
