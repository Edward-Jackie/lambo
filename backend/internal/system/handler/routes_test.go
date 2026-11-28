package handler

import (
	"testing"

	"github.com/gin-gonic/gin"
)

// 主服务会把三个模块注册到同一个 router；这里验证静态子路径与 :id 参数路由不冲突，
// 且未传入 authorize 时拒绝注册（不产生公开写接口）。
func TestNewHandlersRegisterRoutesTogether(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	authorize := func(*gin.Context, string) bool { return true }
	for name, register := range map[string]func(gin.IRouter, func(*gin.Context, string) bool) error{
		"dept":      (&SystemDeptHandler{}).RegisterRoutes,
		"post":      (&SystemPostHandler{}).RegisterRoutes,
		"datascope": (&SystemDataScopeHandler{}).RegisterRoutes,
	} {
		if err := register(router, authorize); err != nil {
			t.Fatalf("%s 注册失败：%v", name, err)
		}
	}
	if err := (&SystemDeptHandler{}).RegisterRoutes(router, nil); err == nil {
		t.Fatal("缺少权限判断函数时应拒绝注册")
	}
	if err := (&SystemPostHandler{}).RegisterRoutes(nil, authorize); err == nil {
		t.Fatal("缺少路由器时应拒绝注册")
	}
}
