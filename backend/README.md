# Lambo 后端

模块：`github.com/Edward-Jackie/lambo/backend`。沿用 Gin、GORM、Viper、Zap 和 Wire 的显式分层，源自 Nunu Basic；原版权保留于 [LICENSE](LICENSE)。

安装、开发流程和常用命令见 [项目 README](../README.md)。字段与产物契约见 [代码生成器说明](../docs/generator.md)。

后端按 `internal/<域>/model → repository → service → handler` 分层生成，域为 `business`（默认）或 `system`。普通模块含 9 个接口，覆盖增删改查、批量删除、Excel 模板、导入和导出。以分类为例，在 [Wire](cmd/server/wire/wire.go) 注册构造函数，在 [providers.go](cmd/server/wire/providers.go) 接入会话路由、数据范围和菜单目录。表结构另写版本迁移，按动作过滤行数据需配置 `dataScope` 或手写仓储规则。

`internal/` 分三区：`platform/` 只放数据库连接与 HTTP 底座，`system/` 放系统表模型与认证授权，`business/` 放业务模块；依赖方向为 `business → system → platform`，`system` 不引用 `business`。路由与迁移清单在 `cmd/server/wire/` 装配。

本目录可独立执行 `go build ./...` 和 `go vet ./...`。命令中的 `run` 只在开发者明确需要运行时使用。

## 分页与请求解析

分页列表的模型用 `pagination.Validate` 校验参数，仓储在权限过滤和总数统计后调用 `Scopes(pagination.Scope(page, size))`。默认每页 20 条，最多 100 条。严格 JSON 写接口用 `request.JSONFields` 读取一个对象，再按模块的可写字段解码。数值路径参数用 `request.UintID` 解析。分类模块及生成模板可作为接入示例。分页与数值主键的设计参考 gin-vue-admin 的公开请求模型。[上游请求模型](https://github.com/flipped-aurora/gin-vue-admin/blob/dcac232afb56d17c167840f69864d2765c2ca512/server/model/common/request/common.go#L7-L37)

## 真实接口运行配置

通过 `APP_CONF` 指向仓库外的私有 YAML/JSON 文件。驱动与连接串按[配置加载逻辑](pkg/config/config.go)选择，留意 `LAMBO_DB_DRIVER`、`LAMBO_DB_DSN` 和各驱动专用环境变量是否覆盖文件。迁移、种子与联调使用同一目标配置。私有 DSN、自定义密码与运行产物不得提交。

空库使用仓库根目录的 `lambo db init`，通过 `APP_CONF` 指定数据源配置。该命令执行版本迁移及全部种子，无需先启动 HTTP。使用版本迁移时将 `data.auto_migrate` 设为 false。首次创建的 `admin` 和 `reader` 默认密码均为 `12345678`，可在私有配置中分别覆盖。重复执行会保留已有账号密码和授权。

所有初始化项也支持环境变量：`LAMBO_AUTO_MIGRATE`、`LAMBO_BOOTSTRAP_ENABLED`、`LAMBO_ADMIN_USERNAME`、`LAMBO_ADMIN_PASSWORD`、`LAMBO_READER_USERNAME`、`LAMBO_READER_PASSWORD`。例如按需在 `backend/` 执行 `APP_CONF=/绝对路径/私有配置.json go run ./cmd/server`；程序会在连接、迁移、账号初始化和路由装配成功后报告就绪。

使用 [PostgreSQL 汇总脚本](../docs/sql/postgresql/init.sql) 建表后仍需执行 `lambo db init` 补齐账号、菜单和授权。[旧版骨架脚本](../docs/init.sql) 仅用于已建表的环境。单模块安装和旧库补授权的适用条件见 [IAM 初始化](../docs/iam.md#初始化数据)。

[账号密码](pkg/helper/password/password.go)使用 bcrypt。超过 72 字节的密码先对完整内容计算 SHA-256，再用 Base64 编码后交给 bcrypt，存储时以 `sha256:` 标记。已有 bcrypt 密码无需迁移。随机访问令牌有效期 8 小时，数据库只保存令牌的 SHA-256 摘要，退出登录立即撤销。每次请求检查会话有效期与账号启用状态。用户支持多个角色，角色配置目录、页面和按钮权限，权限取并集；菜单及其上级停用后不再授权。权限分配读取数据库，接口权限码常量只声明所需权限。前端按钮和后端路由使用同一组权限码。

| 接口 | 用途 |
| --- | --- |
| `POST /api/auth/login` | 真实账号登录，返回 accessToken |
| `POST /api/auth/logout` | 幂等撤销当前令牌 |
| `GET /api/user/info` | 当前账号信息，含个人资料的编辑版本 `version` |
| `PUT /api/user/profile` | 保存个人资料，必须回传 `version`，与用户管理共用账号版本 |
| `GET /api/auth/codes` | 当前账号权限码 |
| `GET /api/menu/all` | 当前账号动态菜单 |
| `/api/categories`、`/api/categories/:id` | 分页、详情、新增、编辑和删除，需 Bearer 令牌及相应权限 |
| `POST /api/categories/batch-delete` | 批删复用 `catalog:category:delete` |
| `GET /api/categories/import-template`、`POST /api/categories/import` | 下载模板和仅新增导入共用 `catalog:category:import` |
| `GET /api/categories/export` | 按筛选或勾选导出，独立校验 `catalog:category:export`。请求格式见[生成接口契约](../docs/generator.md#api-契约) |

前端 `@vben/web-ele` 已关闭 Mock，默认 API baseURL 为 `/`；开发代理将完整 `/api/...` 路径交给 `127.0.0.1:8000`。页面入口为 `/business/category`。登录页不预填密码，未提供注册、短信或刷新令牌接口。用户、角色和菜单管理已接入真实接口；部门、岗位及角色数据范围配置见 [IAM 契约](../docs/iam.md)。

## 用户、角色与菜单管理

契约与生成输入见 [IAM 契约](../docs/iam.md)。三个管理模块先由 `lambo create all` 生成，再扩展多角色关系、授权树、菜单树及密码动作。页面位于 `/business/system-user`、`/business/system-role`、`/business/system-menu`，通过数据库菜单下发。

| 接口 | 管理内容 |
| --- | --- |
| `/api/system/users`、`/:id` | 分页查询、新增、详情、编辑、删除。通过 `roleIds`、`deptId`、`postIds` 分配角色、部门和岗位，可筛选登录账号、姓名、启停、角色、部门和岗位 |
| `GET /api/system/users/org-options` | `usage` 为 `query`、`create` 或 `update`，按该用户管理动作的权限和范围返回归属选项 |
| `POST /api/system/users/:id/password` | 重置密码，单独检查 `system:user:password`，撤销该账号会话 |
| `/api/system/roles`、`/:id` | 角色增删改查、启停；通过 `menuIds` 配置执行权限，使用可选的 `delegableMenuIds` 配置委派权限，自动补齐上级菜单 |
| `/api/system/menus`、`/:id` | 菜单增删改查、类型与启停筛选；目录、页面、按钮关系校验 |
| `GET /api/system/options` | 管理表单使用的角色、完整菜单树输入、接口权限与组件目录、当前授权范围 |
| `GET /api/system/dict/options` | 按字典查询权限或参数、审计页面的限定类型授权，详见 [IAM 接口与权限码](../docs/iam.md#接口与权限码) |

用户和角色编辑回传读取详情时的 `version`。收到 HTTP 409 且 `data.field` 为 `version` 时，保留输入并提示重新核对数据。角色启停单独调用 `PATCH /api/system/roles/:id/status`，只提交 `enabled`。详见[编辑冲突](../docs/iam.md#编辑冲突)。

新建用户需提供初始密码，普通编辑不能修改密码。新建、重置和个人改密都只要求至少 8 个字符。个人改密仍须校验旧密码。新建/编辑用户须提供 `roleIds` 数组，允许空数组；角色须提供 `menuIds` 数组，允许空授权。没有可访问页面的用户进入“暂无访问权限”页面。

角色授权、启停或成员关系改变后，关联用户必须重新登录；菜单编辑撤销关联角色用户的会话。分配角色时同时校验管理者的可分配权限、动作范围和接收账号。同一动作的多个角色各自贡献数据范围。删除已分配的角色、已授权的菜单或有子节点的菜单返回 409。系统在事务内串行校验，必须保留至少一个可登录、可访问管理页面且拥有完整用户/角色/菜单管理权限的账号。

首次兼容初始化会把旧 `admin`、`reader` 角色转换为关系表：管理员拥有明确的全部初始权限，只读用户拥有分类查询。初始化由数据库标记 `rbac-v1` 控制，后续启动不会恢复已撤销权限，也不会覆盖现有密码。旧单角色列只为兼容保留，不参与运行时鉴权。菜单当前支持最多 1000 项，页面组件和接口权限从已注册目录选择；新增业务接口需同时补充权限目录及相应初始化/迁移，不能凭空在 UI 填入接口权限绕过后端。
