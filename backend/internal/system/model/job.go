package model

import "time"

const (
	JobQuery   = "system:job:query"
	JobCreate  = "system:job:create"
	JobUpdate  = "system:job:update"
	JobDelete  = "system:job:delete"
	JobExecute = "system:job:run"
)

func JobMenu() MenuRegistration {
	return MenuRegistration{Component: "/business/job/index", Title: "定时任务", Permissions: map[string]string{
		JobQuery: "查询定时任务", JobCreate: "新增任务", JobUpdate: "编辑与启停", JobDelete: "删除任务", JobExecute: "立即执行",
	}}
}

type JobSpec struct {
	Name     string `json:"name" gorm:"size:64;not null"`
	Task     string `json:"task" gorm:"size:32;not null"`
	Schedule string `json:"schedule" gorm:"size:96;not null"`
}
type ScheduledJob struct {
	ID uint64 `json:"id" gorm:"primaryKey"`
	JobSpec
	Enabled   bool      `json:"enabled" gorm:"not null;index:idx_job_due,priority:1"`
	NextRun   int64     `json:"nextRun" gorm:"not null;index:idx_job_due,priority:2"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (ScheduledJob) TableName() string { return "system_job" }

// JobRun 保留触发当时的名称与处理器，删除任务后仍可回查。
type JobRun struct {
	ID         uint64 `json:"id" gorm:"primaryKey;index:idx_job_run_history,priority:2"`
	JobID      uint64 `json:"jobId" gorm:"not null;index:idx_job_run_history,priority:1"`
	Name       string `json:"name" gorm:"size:64;not null"`
	Task       string `json:"task" gorm:"size:32;not null"`
	Source     string `json:"source" gorm:"size:12;not null"`
	ActorID    uint64 `json:"actorId" gorm:"not null"`
	StartedAt  int64  `json:"startedAt" gorm:"not null"`
	FinishedAt int64  `json:"finishedAt" gorm:"not null"`
	Success    bool   `json:"success" gorm:"not null"`
	Message    string `json:"message" gorm:"size:256;not null"`
}

func (JobRun) TableName() string { return "system_job_run" }

type JobListQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Name     string `form:"name"`
	Enabled  *bool  `form:"enabled"`
	JobID    uint64 `form:"jobId"`
}
type JobPage[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
}
