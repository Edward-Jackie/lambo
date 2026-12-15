// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package service

import (
	"context"
	"fmt"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/password"
)

type SystemUserService interface {
	UserOrgOptions(ctx context.Context) (*model.UserOrgOptions, error)
	ListSystemUser(ctx context.Context, query model.SystemUserQuery) (*model.SystemUserPage, error)
	GetSystemUser(ctx context.Context, id uint64) (*model.SystemUser, error)
	CreateSystemUser(ctx context.Context, payload model.SystemUserPayload) (*model.SystemUser, error)
	UpdateSystemUser(ctx context.Context, id uint64, payload model.SystemUserPayload) (*model.SystemUser, error)
	DeleteSystemUser(ctx context.Context, id uint64) error
	ResetSystemUserPassword(ctx context.Context, id uint64, password string) error
}

func (s *systemUserService) UserOrgOptions(ctx context.Context) (*model.UserOrgOptions, error) {
	return s.systemUserRepository.UserOrgOptions(ctx)
}

type systemUserService struct {
	*Service
	systemUserRepository repository.SystemUserRepository
}

func NewSystemUserService(service *Service, repo repository.SystemUserRepository) SystemUserService {
	return &systemUserService{Service: service, systemUserRepository: repo}
}

func (s *systemUserService) ListSystemUser(ctx context.Context, query model.SystemUserQuery) (*model.SystemUserPage, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.systemUserRepository.ListSystemUser(ctx, query)
}

func (s *systemUserService) GetSystemUser(ctx context.Context, id uint64) (*model.SystemUser, error) {
	if err := model.ValidateSystemUserID(id); err != nil {
		return nil, err
	}
	return s.systemUserRepository.GetSystemUser(ctx, id)
}

func (s *systemUserService) CreateSystemUser(ctx context.Context, payload model.SystemUserPayload) (*model.SystemUser, error) {
	payload.ApplyDefaults()
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	if payload.Password == nil {
		return nil, fmt.Errorf("%w: 请提供初始密码", model.ErrIAMInvalid)
	}
	hash, err := hashAccountPassword(*payload.Password)
	if err != nil {
		return nil, err
	}
	// 部门与岗位由后端写入：DeptID 缺省为 0（未分配），PostIDs 缺省为空列表。
	// repository 会据此建立 account_post 关联，账号的数据范围也在鉴权时按此部门计算。
	deptID := uint64(0)
	if payload.DeptID != nil {
		deptID = *payload.DeptID
	}
	item := &model.SystemUser{
		PasswordHash: hash, RoleIDs: payload.RoleIDs, PostIDs: payload.PostIDs, DeptID: deptID,

		Username: *payload.Username,
		RealName: *payload.RealName,
		Enabled:  *payload.Enabled,
		Remark:   payload.Remark,
	}
	if err := s.systemUserRepository.CreateSystemUser(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *systemUserService) UpdateSystemUser(ctx context.Context, id uint64, payload model.SystemUserPayload) (*model.SystemUser, error) {
	if err := model.ValidateSystemUserID(id); err != nil {
		return nil, err
	}
	if err := payload.Validate(); err != nil {
		return nil, err
	}
	if payload.Password != nil {
		return nil, fmt.Errorf("%w: 修改密码请使用重置密码操作", model.ErrIAMInvalid)
	}
	return s.systemUserRepository.UpdateSystemUser(ctx, id, payload)
}

func (s *systemUserService) DeleteSystemUser(ctx context.Context, id uint64) error {
	if err := model.ValidateSystemUserID(id); err != nil {
		return err
	}
	return s.systemUserRepository.DeleteSystemUser(ctx, id)
}

func (s *systemUserService) ResetSystemUserPassword(ctx context.Context, id uint64, secret string) error {
	if err := model.ValidateSystemUserID(id); err != nil {
		return err
	}
	hash, err := hashAccountPassword(secret)
	if err != nil {
		return err
	}
	return s.systemUserRepository.ResetSystemUserPassword(ctx, id, hash, func(previous string) bool {
		return password.Matches(previous, secret)
	})
}
