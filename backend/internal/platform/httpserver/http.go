package httpserver

import (
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
)

// NewEngine 只搭建 HTTP 底座（中间件与基础路由），业务与系统路由由装配层挂载。
// 保持签名与 /healthz 行为不变；未注入就绪检查时 /readyz 返回 degraded。
func NewEngine() *gin.Engine {
	return NewEngineWithChecks(nil)
}

// NewEngineWithChecks 在 HTTP 底座上注入可选的就绪检查，并把请求 ID 中间件应用到所有请求。
// ping 为 nil 表示未注入检查，/readyz 报告 degraded；注入后每次请求实时执行 Ping。
func NewEngineWithChecks(ping func() error) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	r.Use(
		RequestIDMiddleware(),
		CORSMiddleware(),
	)
	// 仅表示 HTTP 进程可响应，不代替数据库和业务就绪检查。
	r.GET("/healthz", func(ctx *gin.Context) {
		resp.HandleSuccess(ctx, map[string]interface{}{"status": "ok"})
	})
	r.GET("/readyz", readyzHandler(ping))
	r.GET("/", func(ctx *gin.Context) {
		resp.HandleSuccess(ctx, map[string]interface{}{
			"say": "Hi Lambo!",
		})
	})
	return r
}
