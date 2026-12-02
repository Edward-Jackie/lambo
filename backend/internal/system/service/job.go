package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var jobCron = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
var jobZone, _ = time.LoadLocation("Asia/Shanghai")

type jobTask struct {
	label string
	run   func(*gorm.DB) (string, error)
}

var jobTasks = map[string]jobTask{
	"database_ping": {"数据库连通性检查", repository.PingJob},
	"session_cleanup": {"过期会话清理", func(tx *gorm.DB) (string, error) {
		result := tx.Where("expires_at <= ?", time.Now().UTC()).Delete(&model.Session{})
		return fmt.Sprintf("已清理 %d 个过期会话", result.RowsAffected), result.Error
	}},
}

func JobTasks() map[string]string {
	labels := make(map[string]string, len(jobTasks))
	for key, task := range jobTasks {
		labels[key] = task.label
	}
	return labels
}

type JobService struct {
	*repository.JobRepository
	logger *log.Logger
}

func NewJobService(repo *repository.JobRepository, logger *log.Logger) *JobService {
	return &JobService{repo, logger}
}

func nextJobTime(spec string, now time.Time) (int64, error) {
	invalid := fmt.Errorf("%w：请输入上海时区有效的五段 Cron 表达式", model.ErrIAMInvalid)
	if len(spec) > 96 || len(strings.Fields(spec)) != 5 {
		return 0, invalid
	}
	schedule, err := jobCron.Parse(spec)
	if err != nil {
		return 0, invalid
	}
	next := schedule.Next(now.In(jobZone))
	if next.IsZero() {
		return 0, invalid
	}
	return next.Unix(), nil
}

func (s *JobService) Save(ctx context.Context, id uint64, spec model.JobSpec) (model.ScheduledJob, error) {
	spec.Name = strings.TrimSpace(spec.Name)
	spec.Schedule = strings.TrimSpace(spec.Schedule)
	job := model.ScheduledJob{JobSpec: spec}
	if _, ok := jobTasks[spec.Task]; !ok || spec.Name == "" || utf8.RuneCountInString(spec.Name) > 64 {
		return job, fmt.Errorf("%w：请输入任务名称并选择内置处理器", model.ErrIAMInvalid)
	}
	next, err := nextJobTime(spec.Schedule, time.Now())
	if err != nil {
		return job, err
	}
	if id == 0 {
		err = s.Create(ctx, &job)
		return job, err
	}
	err = s.Locked(ctx, id, func(tx *gorm.DB, current *model.ScheduledJob) error {
		if current.Enabled && current.Schedule != spec.Schedule {
			current.NextRun = next
		}
		current.JobSpec = spec
		err := tx.Save(current).Error
		job = *current
		return err
	})
	return job, err
}

func (s *JobService) Enable(ctx context.Context, id uint64, enabled bool) error {
	return s.Locked(ctx, id, func(tx *gorm.DB, job *model.ScheduledJob) error {
		if job.Enabled == enabled {
			return nil
		}
		var next int64
		if enabled {
			var err error
			next, err = nextJobTime(job.Schedule, time.Now())
			if err != nil {
				return err
			}
		}
		return tx.Model(job).Updates(map[string]any{"enabled": enabled, "next_run": next}).Error
	})
}

// execute 将处理器的数据库副作用、执行记录和下次执行时间作为一笔事务提交。
// 自动触发时在锁内再次比对到期时间，多个实例只消费一次同一周期。
func (s *JobService) execute(ctx context.Context, id, actor uint64, due *int64) (model.JobRun, error) {
	var run model.JobRun
	err := s.Locked(ctx, id, func(tx *gorm.DB, job *model.ScheduledJob) error {
		now := time.Now()
		source := "manual"
		if due != nil {
			if !job.Enabled || job.NextRun != *due || job.NextRun > now.Unix() {
				return nil
			}
			next, err := nextJobTime(job.Schedule, now)
			if err != nil {
				return err
			}
			if err = tx.Model(job).Update("next_run", next).Error; err != nil {
				return err
			}
			source = "scheduled"
		}
		run = model.JobRun{JobID: id, Name: job.Name, Task: job.Task, Source: source, ActorID: actor, StartedAt: now.UnixMilli()}
		err := tx.Transaction(func(work *gorm.DB) error {
			task, ok := jobTasks[job.Task]
			if !ok {
				return errors.New("处理器不存在")
			}
			message, err := task.run(work)
			run.Message = message
			return err
		})
		run.Success = err == nil
		run.FinishedAt = time.Now().UnixMilli()
		if err != nil {
			s.logger.Error("定时任务执行失败", zap.Uint64("jobID", id), zap.Error(err))
			run.Message = "执行失败，请查看服务日志"
		}
		return tx.Create(&run).Error
	})
	return run, err
}

func (s *JobService) RunNow(ctx context.Context, id, actor uint64) (model.JobRun, error) {
	return s.execute(ctx, id, actor, nil)
}

func (s *JobService) Tick(ctx context.Context) error {
	jobs, err := s.Due(ctx, time.Now())
	if err != nil {
		return err
	}
	var failures []error
	for _, job := range jobs {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, err = s.execute(ctx, job.ID, 0, &job.NextRun)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			failures = append(failures, fmt.Errorf("任务 %d：%w", job.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *JobService) Start() func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := s.Tick(ctx); err != nil && ctx.Err() == nil {
					s.logger.Error("调度定时任务失败", zap.Error(err))
				}
			}
		}
	}()
	return func() { cancel(); <-done }
}
