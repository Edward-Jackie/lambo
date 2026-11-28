package httpserver

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
)

const readinessTimeout = 2 * time.Second

// PingFromDB 把 *sql.DB 适配为带超时的就绪检查函数，可注入 NewEngineWithChecks。
func PingFromDB(db *sql.DB) func() error {
	return func() error {
		if db == nil {
			return errors.New("数据库连接未初始化")
		}
		ctx, cancel := context.WithTimeout(context.Background(), readinessTimeout)
		defer cancel()
		return db.PingContext(ctx)
	}
}

// readyzHandler 构造就绪检查处理函数：未注入或 Ping 失败返回 degraded，成功返回 ready。
func readyzHandler(ping func() error) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ping == nil {
			resp.HandleError(ctx, http.StatusServiceUnavailable, resp.CodeInternal, "服务未就绪", gin.H{
				"status": "degraded",
				"reason": "未注入就绪检查",
			})
			return
		}
		if err := ping(); err != nil {
			resp.HandleError(ctx, http.StatusServiceUnavailable, resp.CodeInternal, "服务未就绪", gin.H{
				"status": "degraded",
				"reason": err.Error(),
			})
			return
		}
		resp.HandleSuccess(ctx, gin.H{"status": "ready"})
	}
}
