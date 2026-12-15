package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type JobRepository struct{ db *gorm.DB }

func NewJobRepository(db *gorm.DB) *JobRepository { return &JobRepository{db: db} }

func jobPage[T any](query *gorm.DB, q model.JobListQuery) (model.JobPage[T], error) {
	result := model.JobPage[T]{Items: []T{}}
	if err := pagination.Validate(q.Page, q.PageSize, model.ErrIAMInvalid); err != nil {
		return result, err
	}
	if err := query.Count(&result.Total).Error; err != nil {
		return result, err
	}
	err := query.Order("id DESC").Scopes(pagination.Scope(q.Page, q.PageSize)).Find(&result.Items).Error
	return result, err
}

func (r *JobRepository) List(ctx context.Context, q model.JobListQuery) (model.JobPage[model.ScheduledJob], error) {
	db := r.db.WithContext(ctx).Model(&model.ScheduledJob{})
	if q.Name != "" {
		db = db.Where("name LIKE ? ESCAPE '!'", "%"+p1EscapeLike(q.Name)+"%")
	}
	if q.Enabled != nil {
		db = db.Where("enabled = ?", *q.Enabled)
	}
	return jobPage[model.ScheduledJob](db, q)
}

func (r *JobRepository) Runs(ctx context.Context, q model.JobListQuery) (model.JobPage[model.JobRun], error) {
	db := r.db.WithContext(ctx).Model(&model.JobRun{})
	if q.JobID != 0 {
		db = db.Where("job_id = ?", q.JobID)
	}
	return jobPage[model.JobRun](db, q)
}

func (r *JobRepository) Create(ctx context.Context, job *model.ScheduledJob) error {
	return r.db.WithContext(ctx).Create(job).Error
}

func (r *JobRepository) Locked(ctx context.Context, id uint64, fn func(*gorm.DB, *model.ScheduledJob) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var job model.ScheduledJob
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&job, id).Error; err != nil {
			return err
		}
		return fn(tx, &job)
	})
}

func (r *JobRepository) Due(ctx context.Context, now time.Time) ([]model.ScheduledJob, error) {
	var jobs []model.ScheduledJob
	err := r.db.WithContext(ctx).Where("enabled = ? AND next_run <= ?", true, now.Unix()).Order("next_run, id").Limit(50).Find(&jobs).Error
	return jobs, err
}

func (r *JobRepository) Delete(ctx context.Context, id uint64) error {
	return r.Locked(ctx, id, func(tx *gorm.DB, job *model.ScheduledJob) error { return tx.Delete(job).Error })
}

func PingJob(tx *gorm.DB) (string, error) {
	var result int
	err := tx.Raw("SELECT 1").Scan(&result).Error
	if err == nil && result != 1 {
		return "", errors.New("数据库探测结果异常")
	}
	return "数据库连接正常", err
}
