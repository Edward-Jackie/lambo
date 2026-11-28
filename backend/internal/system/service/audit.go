package service

import (
	"context"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
)

// AuditService 日志审计：分页查询、按条件筛选、追加写（写入前脱敏）。
type AuditService interface {
	ListAuditLog(ctx context.Context, query model.AuditLogQuery) (*model.AuditLogPage, error)
	GetAuditLog(ctx context.Context, id uint64) (*model.AuditLog, error)
	CreateAuditLog(ctx context.Context, item *model.AuditLog) (*model.AuditLog, error)
	DeleteAuditLog(ctx context.Context, id uint64) error
}

type auditService struct {
	*Service
	auditRepository repository.AuditRepository
}

func NewAuditService(service *Service, repo repository.AuditRepository) AuditService {
	return &auditService{Service: service, auditRepository: repo}
}

func (s *auditService) ListAuditLog(ctx context.Context, query model.AuditLogQuery) (*model.AuditLogPage, error) {
	parsed, err := query.Validate()
	if err != nil {
		return nil, err
	}
	return s.auditRepository.ListAuditLog(ctx, query, parsed)
}

func (s *auditService) GetAuditLog(ctx context.Context, id uint64) (*model.AuditLog, error) {
	if err := model.ValidateAuditID(id); err != nil {
		return nil, err
	}
	return s.auditRepository.GetAuditLog(ctx, id)
}

// CreateAuditLog 写入前强制脱敏摘要，任何调用方都无法绕过。
func (s *auditService) CreateAuditLog(ctx context.Context, item *model.AuditLog) (*model.AuditLog, error) {
	if item == nil {
		return nil, model.ErrAuditInvalid
	}
	item.Summary = model.SanitizeSummary(item.Summary)
	if err := s.auditRepository.CreateAuditLog(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *auditService) DeleteAuditLog(ctx context.Context, id uint64) error {
	if err := model.ValidateAuditID(id); err != nil {
		return err
	}
	return s.auditRepository.DeleteAuditLog(ctx, id)
}
