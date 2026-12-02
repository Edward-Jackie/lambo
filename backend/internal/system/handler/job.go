package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/request"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type JobHandler struct {
	*Handler
	jobs *service.JobService
}

func NewJobHandler(handler *Handler, jobs *service.JobService) *JobHandler {
	return &JobHandler{handler, jobs}
}

func (h *JobHandler) RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error {
	require := p1Require(authorize)
	group := router.Group("/api/system/jobs")
	group.GET("", require(model.JobQuery), h.list)
	group.GET("/runs", require(model.JobQuery), h.runs)
	group.GET("/tasks", require(model.JobQuery), func(c *gin.Context) { resp.HandleSuccess(c, service.JobTasks()) })
	group.POST("", require(model.JobCreate), h.save)
	group.PUT("/:id", require(model.JobUpdate), h.save)
	group.PUT("/:id/enabled", require(model.JobUpdate), h.enabled)
	group.DELETE("/:id", require(model.JobDelete), h.remove)
	group.POST("/:id/run", require(model.JobExecute), h.run)
	return nil
}

func (h *JobHandler) result(c *gin.Context, value any, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		resp.HandleError(c, 404, 1, "任务不存在", nil)
		return
	}
	if err != nil {
		h.actionError(c, err)
		return
	}
	if c.Request.Method != http.MethodGet {
		h.logger.Info("定时任务管理操作", zap.Uint64("actorID", model.ActorID(c.Request.Context())), zap.String("method", c.Request.Method), zap.String("path", c.Request.URL.Path))
	}
	resp.HandleSuccess(c, value)
}

func jobID(c *gin.Context) (uint64, error) {
	return request.UintID(c.Param("id"), model.ErrIAMInvalid, func(id uint64) error {
		if id == 0 || id > 9007199254740991 {
			return fmt.Errorf("%w：无效的任务 ID", model.ErrIAMInvalid)
		}
		return nil
	})
}

func jobQuery(c *gin.Context) (model.JobListQuery, error) {
	q := model.JobListQuery{Page: 1, PageSize: pagination.DefaultSize}
	if err := c.ShouldBindQuery(&q); err != nil {
		return q, fmt.Errorf("%w：查询参数格式有误", model.ErrIAMInvalid)
	}
	return q, nil
}

func (h *JobHandler) list(c *gin.Context) {
	q, err := jobQuery(c)
	if err != nil {
		h.result(c, nil, err)
		return
	}
	rows, err := h.jobs.List(c.Request.Context(), q)
	h.result(c, rows, err)
}

func (h *JobHandler) runs(c *gin.Context) {
	q, err := jobQuery(c)
	if err != nil {
		h.result(c, nil, err)
		return
	}
	rows, err := h.jobs.Runs(c.Request.Context(), q)
	h.result(c, rows, err)
}

func (h *JobHandler) save(c *gin.Context) {
	var id uint64
	var err error
	if c.Request.Method == http.MethodPut {
		id, err = jobID(c)
		if err != nil {
			h.result(c, nil, err)
			return
		}
	}
	var spec model.JobSpec
	if err = readObject(c, 4096, &spec, "name", "task", "schedule"); err != nil {
		h.result(c, nil, err)
		return
	}
	job, err := h.jobs.Save(c.Request.Context(), id, spec)
	h.result(c, job, err)
}

func (h *JobHandler) enabled(c *gin.Context) {
	id, err := jobID(c)
	var p struct{ Enabled bool }
	if err == nil {
		err = readObject(c, 1024, &p, "enabled")
	}
	if err == nil {
		err = h.jobs.Enable(c.Request.Context(), id, p.Enabled)
	}
	h.result(c, nil, err)
}

func (h *JobHandler) remove(c *gin.Context) {
	id, err := jobID(c)
	if err == nil {
		err = h.jobs.Delete(c.Request.Context(), id)
	}
	h.result(c, nil, err)
}

func (h *JobHandler) run(c *gin.Context) {
	id, err := jobID(c)
	if err != nil {
		h.result(c, nil, err)
		return
	}
	run, err := h.jobs.RunNow(c.Request.Context(), id, model.ActorID(c.Request.Context()))
	h.result(c, run, err)
}
