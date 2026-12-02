//go:build wireinject
// +build wireinject

package wire

import (
	bizhandler "github.com/Edward-Jackie/lambo/backend/internal/business/handler"
	bizrepository "github.com/Edward-Jackie/lambo/backend/internal/business/repository"
	bizservice "github.com/Edward-Jackie/lambo/backend/internal/business/service"
	syshandler "github.com/Edward-Jackie/lambo/backend/internal/system/handler"
	sysrepository "github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	sysservice "github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/spf13/viper"
)

var ServerSet = wire.NewSet(provideEngine)

var RepositorySet = wire.NewSet(
	provideDb,
	provideMenuCatalog,
	sysrepository.NewRepository,
	sysrepository.NewAuthRepository,
	sysrepository.NewSystemUserRepository,
	sysrepository.NewSystemRoleRepository,
	sysrepository.NewSystemMenuRepository,
	// 部门、岗位、数据范围与字典、参数、日志、文件能力。
	sysrepository.NewSystemDeptRepository,
	sysrepository.NewSystemPostRepository,
	sysrepository.NewDataScopeConfigRepository,
	sysrepository.NewDictRepository,
	sysrepository.NewConfigRepository,
	sysrepository.NewAuditRepository,
	sysrepository.NewFileRepository,
	sysrepository.NewJobRepository,
	bizrepository.NewRepository,
	bizrepository.NewCategoryRepository,
	// 部门申请审批流程示例。
	bizrepository.NewLeaveRequestRepository,
)

var ServiceSet = wire.NewSet(
	sysservice.NewService,
	sysservice.NewAuthService,
	sysservice.NewSystemUserService,
	sysservice.NewSystemRoleService,
	sysservice.NewSystemMenuService,
	sysservice.NewSystemDeptService,
	sysservice.NewSystemPostService,
	sysservice.NewDataScopeService,
	sysservice.NewDictService,
	sysservice.NewConfigService,
	sysservice.NewAuditService,
	sysservice.NewFileService,
	sysservice.NewJobService,
	bizservice.NewService,
	bizservice.NewCategoryService,
	bizservice.NewLeaveRequestService,
)

var HandlerSet = wire.NewSet(
	syshandler.NewHandler,
	syshandler.NewAuthHandler,
	syshandler.NewSystemUserHandler,
	syshandler.NewSystemRoleHandler,
	syshandler.NewSystemMenuHandler,
	syshandler.NewSystemDeptHandler,
	syshandler.NewSystemPostHandler,
	syshandler.NewSystemDataScopeHandler,
	syshandler.NewDictHandler,
	syshandler.NewConfigHandler,
	syshandler.NewAuditHandler,
	syshandler.NewFileHandler,
	syshandler.NewJobHandler,
	bizhandler.NewHandler,
	bizhandler.NewCategoryHandler,
	bizhandler.NewLeaveRequestHandler,
)

func NewWire(*viper.Viper, *log.Logger) (*gin.Engine, func(), error) {
	panic(wire.Build(
		ServerSet,
		RepositorySet,
		ServiceSet,
		HandlerSet,
	))
}
