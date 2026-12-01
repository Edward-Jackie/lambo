// 手写业务 repository：列表与审核范围复用系统区统一的 ApplyDataScope，
// 保证「后端执行、不依赖前端隐藏」的数据范围只有一份实现。
package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/business/model"
	sysmodel "github.com/Edward-Jackie/lambo/backend/internal/system/model"
	sysrepository "github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type LeaveRequestRepository interface {
	ListLeaveRequest(ctx context.Context, query model.LeaveRequestQuery) (*model.LeaveRequestPage, error)
	GetLeaveRequest(ctx context.Context, id uint64) (*model.LeaveRequest, error)
	CreateLeaveRequest(ctx context.Context, item *model.LeaveRequest) error
	UpdateLeaveRequest(ctx context.Context, id uint64, payload model.LeaveRequestPayload) (*model.LeaveRequest, error)
	RunLeaveRequestAction(ctx context.Context, id uint64, expectedVersion uint64, from, to string, values map[string]interface{}) (*model.LeaveRequest, error)
	LeaveRequestWithinScope(ctx context.Context, id uint64) (bool, error)
	LeaveRequestStats(ctx context.Context) (model.LeaveRequestStats, error)
}

type leaveRequestRepository struct{ *Repository }

func NewLeaveRequestRepository(repository *Repository) LeaveRequestRepository {
	return &leaveRequestRepository{Repository: repository}
}

// scoped 每次都从干净的 db 派生，避免 GORM 复用 Statement 时累积 WHERE 条件。
func (r *leaveRequestRepository) scoped(ctx context.Context) (*gorm.DB, error) {
	return sysrepository.ApplyDataScope(ctx,
		r.db.WithContext(ctx).Model(&model.LeaveRequest{}), "dept_id", "applicant_id")
}

func (r *leaveRequestRepository) ListLeaveRequest(ctx context.Context, query model.LeaveRequestQuery) (*model.LeaveRequestPage, error) {
	db, err := r.scoped(ctx)
	if err != nil {
		return nil, err
	}
	if query.Title != nil {
		// 固定转义符使用户输入中的通配符按字面匹配，条件值始终参数化。
		value := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(*query.Title)
		db = db.Where(clause.Expr{SQL: "? LIKE ? ESCAPE '!'", Vars: []interface{}{clause.Column{Name: "title"}, "%" + value + "%"}})
	}
	if query.Status != nil {
		db = db.Where(clause.Eq{Column: "status", Value: *query.Status})
	}
	if query.Mine != nil && *query.Mine {
		db = db.Where(clause.Eq{Column: "applicant_id", Value: sysmodel.ActorID(ctx)})
	}
	result := &model.LeaveRequestPage{Items: make([]model.LeaveRequest, 0)}
	if err := db.Count(&result.Total).Error; err != nil {
		return nil, err
	}
	if err := db.Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: true}).
		Scopes(pagination.Scope(query.Page, query.PageSize)).Find(&result.Items).Error; err != nil {
		return nil, err
	}
	// 待办统计与列表同一次请求返回，流转后刷新列表即可同步刷新统计与按钮。
	stats, err := r.LeaveRequestStats(ctx)
	if err != nil {
		return nil, err
	}
	result.Stats = stats
	return result, nil
}

func (r *leaveRequestRepository) LeaveRequestStats(ctx context.Context) (model.LeaveRequestStats, error) {
	var stats model.LeaveRequestStats
	pendingDB, err := r.scoped(ctx)
	if err != nil {
		return stats, err
	}
	if err := pendingDB.Where(clause.Eq{Column: "status", Value: string(model.LeaveRequestStatusSubmitted)}).
		Count(&stats.Pending).Error; err != nil {
		return stats, err
	}
	actorID := sysmodel.ActorID(ctx)
	if err := r.db.WithContext(ctx).Model(&model.LeaveRequest{}).
		Where(clause.Eq{Column: "applicant_id", Value: actorID}).Count(&stats.Mine).Error; err != nil {
		return stats, err
	}
	if err := r.db.WithContext(ctx).Model(&model.LeaveRequest{}).
		Where("applicant_id = ? AND status = ?", actorID, string(model.LeaveRequestStatusDraft)).
		Count(&stats.Draft).Error; err != nil {
		return stats, err
	}
	return stats, nil
}

func (r *leaveRequestRepository) GetLeaveRequest(ctx context.Context, id uint64) (*model.LeaveRequest, error) {
	var item model.LeaveRequest
	err := r.db.WithContext(ctx).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	return &item, leaveRequestRepositoryError(err)
}

// LeaveRequestWithinScope 判断单条申请是否落在当前账号的数据范围内。
// 审核动作复用与列表完全相同的后端范围条件，不另写一套部门判断。
func (r *leaveRequestRepository) LeaveRequestWithinScope(ctx context.Context, id uint64) (bool, error) {
	db, err := r.scoped(ctx)
	if err != nil {
		return false, err
	}
	var count int64
	if err := db.Where(clause.Eq{Column: "id", Value: id}).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *leaveRequestRepository) CreateLeaveRequest(ctx context.Context, item *model.LeaveRequest) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		return model.ValidateLeaveRequestID(item.ID)
	})
}

// UpdateLeaveRequest 只写白名单内的可编辑字段，并递增版本号。
// 状态、申请人、部门、审核人与版本号都不接受提交体指定。
func (r *leaveRequestRepository) UpdateLeaveRequest(ctx context.Context, id uint64, payload model.LeaveRequestPayload) (*model.LeaveRequest, error) {
	var item model.LeaveRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error; err != nil {
			return err
		}
		values := map[string]interface{}{
			"title":   payload.Title,
			"days":    payload.Days,
			"reason":  payload.Reason,
			"version": gorm.Expr("version + 1"),
		}
		if err := tx.Model(&item).Updates(values).Error; err != nil {
			return err
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	})
	return &item, leaveRequestRepositoryError(err)
}

// RunLeaveRequestAction 在事务内对状态与版本号做条件更新。
// 重复动作或并发修改会让 RowsAffected 为 0，返回冲突且状态不回退。
func (r *leaveRequestRepository) RunLeaveRequestAction(ctx context.Context, id uint64, expectedVersion uint64, from, to string, values map[string]interface{}) (*model.LeaveRequest, error) {
	var item model.LeaveRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(clause.Eq{Column: "id", Value: id}).First(&item).Error; err != nil {
			return err
		}
		if string(item.Status) != from || item.Version != expectedVersion {
			return model.ErrLeaveRequestConflict
		}
		updates := make(map[string]interface{}, len(values)+2)
		for key, value := range values {
			updates[key] = value
		}
		// 状态与版本由 repository 强制写入，业务动作不能覆盖。
		updates["status"] = to
		updates["version"] = gorm.Expr("version + 1")
		result := tx.Model(&model.LeaveRequest{}).
			Where("id = ? AND version = ? AND status = ?", id, expectedVersion, from).
			Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return model.ErrLeaveRequestConflict
		}
		return tx.Where(clause.Eq{Column: "id", Value: id}).First(&item).Error
	})
	return &item, leaveRequestRepositoryError(err)
}

func leaveRequestRepositoryError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrLeaveRequestNotFound
	}
	if errors.Is(err, model.ErrLeaveRequestConflict) {
		return fmt.Errorf("%w: 记录已被修改或状态已变更，请刷新后重试", model.ErrLeaveRequestConflict)
	}
	return err
}
