package wire

import (
	"context"
	"fmt"
	"time"

	bizhandler "github.com/Edward-Jackie/lambo/backend/internal/business/handler"
	bizmodel "github.com/Edward-Jackie/lambo/backend/internal/business/model"
	platformdatabase "github.com/Edward-Jackie/lambo/backend/internal/platform/database"
	"github.com/Edward-Jackie/lambo/backend/internal/platform/httpserver"
	syshandler "github.com/Edward-Jackie/lambo/backend/internal/system/handler"
	sysmodel "github.com/Edward-Jackie/lambo/backend/internal/system/model"
	sysrepository "github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	sysservice "github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

// routeRegistrar 是系统模块共用的路由注册契约，装配层不感知具体模块内部实现。
type routeRegistrar interface {
	RegisterRoutes(router gin.IRouter, authorize func(*gin.Context, string) bool) error
}

// provideEngine 在装配层挂载两区路由，平台包不感知具体模块。
// 数据范围快照统一在会话组内注入，业务列表查询从 ctx 读取，不接受前端参数。
func provideEngine(
	logger *log.Logger,
	authHandler *syshandler.AuthHandler,
	categoryHandler *bizhandler.CategoryHandler,
	leaveRequestHandler *bizhandler.LeaveRequestHandler,
	userHandler *syshandler.SystemUserHandler,
	roleHandler *syshandler.SystemRoleHandler,
	menuHandler *syshandler.SystemMenuHandler,
	deptHandler *syshandler.SystemDeptHandler,
	postHandler *syshandler.SystemPostHandler,
	dataScopeHandler *syshandler.SystemDataScopeHandler,
	dictHandler *syshandler.DictHandler,
	configHandler *syshandler.ConfigHandler,
	auditHandler *syshandler.AuditHandler,
	fileHandler *syshandler.FileHandler,
	jobs *sysservice.JobService,
	jobHandler *syshandler.JobHandler,
	db *gorm.DB,
) (*gin.Engine, func(), error) {
	if logger == nil || authHandler == nil || categoryHandler == nil || leaveRequestHandler == nil ||
		userHandler == nil || roleHandler == nil || menuHandler == nil || deptHandler == nil ||
		postHandler == nil || dataScopeHandler == nil || dictHandler == nil ||
		configHandler == nil || auditHandler == nil || fileHandler == nil || jobs == nil || jobHandler == nil || db == nil {
		return nil, nil, fmt.Errorf("HTTP 服务缺少认证、业务模块或数据库依赖")
	}
	// 就绪检查使用真实连接池 Ping，未注入时 /readyz 会一直报告 degraded。
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("读取数据库连接池失败：%w", err)
	}
	r := httpserver.NewEngineWithChecks(httpserver.PingFromDB(sqlDB))
	authHandler.RegisterRoutes(r)
	// 会话组统一注入数据范围快照，保证后端行级过滤使用的是本次鉴权的最新授权。
	group := r.Group("", authHandler.RequireSession(), syshandler.InjectDataScope)
	registrars := []routeRegistrar{
		categoryHandler, leaveRequestHandler,
		userHandler, roleHandler, menuHandler,
		deptHandler, postHandler, dataScopeHandler,
		dictHandler, configHandler, auditHandler, fileHandler, jobHandler,
	}
	for _, registrar := range registrars {
		if err := registrar.RegisterRoutes(group, authHandler.Authorize); err != nil {
			return nil, nil, err
		}
	}
	group.POST("/api/system/users/:id/password", authHandler.RequireCode(sysmodel.PermissionUserPassword), userHandler.ResetPassword)
	return r, jobs.Start(), nil
}

// provideMenuCatalog 汇集已装配模块的页面和权限定义；授权关系仍由数据库维护。
func provideMenuCatalog() sysmodel.MenuCatalog {
	modules := []sysmodel.MenuRegistration{
		sysmodel.JobMenu(),
		bizhandler.CategoryMenuRegistration(),
		bizhandler.LeaveRequestMenuRegistration(),
	}
	// 部门、岗位与数据范围配置页面：权限码必须与菜单种子使用的页面码一致，
	// 否则 ApplyMenuSeed 会因「未在 Wire 注册」而拒绝安装。
	modules = append(modules,
		sysmodel.MenuRegistration{
			Component: "/business/system-dept/index", Title: "部门管理",
			Permissions: map[string]string{
				sysmodel.PermissionDeptQuery: "查询部门管理", sysmodel.PermissionDeptCreate: "新增部门管理",
				sysmodel.PermissionDeptUpdate: "编辑部门管理", sysmodel.PermissionDeptDelete: "删除部门管理",
			},
		},
		sysmodel.MenuRegistration{
			Component: "/business/system-post/index", Title: "岗位管理",
			Permissions: map[string]string{
				sysmodel.PermissionPostQuery: "查询岗位管理", sysmodel.PermissionPostCreate: "新增岗位管理",
				sysmodel.PermissionPostUpdate: "编辑岗位管理", sysmodel.PermissionPostDelete: "删除岗位管理",
			},
		},
		sysmodel.MenuRegistration{
			Component: "/business/system-datascope/index", Title: "数据范围配置",
			Permissions: map[string]string{
				sysmodel.PermissionDataScopeQuery: "查询数据范围", sysmodel.PermissionDataScopeCreate: "新增数据范围",
				sysmodel.PermissionDataScopeUpdate: "编辑数据范围", sysmodel.PermissionDataScopeDelete: "重置数据范围",
			},
		},
	)
	modules = append(modules, sysmodel.ExtraMenuRegistrations()...)
	return sysmodel.NewMenuCatalog(modules...)
}

// provideDb 建立连接，并按两区表清单执行自动迁移；迁移清单只出现在装配层。
func provideDb(conf *viper.Viper, logger *log.Logger) (*gorm.DB, func(), error) {
	db, cleanup, err := platformdatabase.NewDb(conf, logger)
	if err != nil {
		return nil, nil, err
	}
	if !conf.GetBool("data.auto_migrate") {
		return db, cleanup, nil
	}
	// 自动迁移逐表检查列和索引，远程数据库的元数据往返需要与迁移命令相当的时间。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if err := sysrepository.CheckUsernameUpgrade(ctx, db); err != nil {
		cleanup()
		return nil, nil, err
	}
	if err := platformdatabase.Migrate(ctx, db,
		// 账号、会话与 IAM 骨架。
		&sysmodel.AccountProfile{}, &sysmodel.Session{}, &sysmodel.SystemUser{}, &sysmodel.SystemRole{}, &sysmodel.SystemMenu{},
		&sysmodel.AccountRole{}, &sysmodel.RoleMenu{}, &sysmodel.RoleDelegableMenu{}, &sysmodel.AccountCredentialHolder{}, &sysmodel.IAMMigration{},
		// 部门、岗位、数据范围。
		&sysmodel.SystemDept{}, &sysmodel.SystemPost{}, &sysmodel.AccountPost{},
		&sysmodel.RoleDept{},
		// 字典、参数、日志审计与文件。
		&sysmodel.DictType{}, &sysmodel.DictItem{}, &sysmodel.SystemConfig{},
		&sysmodel.ScheduledJob{}, &sysmodel.JobRun{}, &sysmodel.AuditLog{}, &sysmodel.SystemFile{},
		// 业务模块。
		&bizmodel.Category{}, &bizmodel.LeaveRequest{},
	); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("初始化数据表失败：%w", err)
	}
	return db, cleanup, nil
}
