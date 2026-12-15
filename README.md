# Lambo

基于 Vben Admin、Element Plus 和 Nunu Basic 的 Go / Vue 业务脚手架，面向「AI 快速开发」。内置 PostgreSQL、账号会话、角色/菜单/按钮授权、RuoYi 风格部门岗位与数据范围、字典/参数/日志审计/文件能力，以及一个部门申请审批流程示例。使用 `lambo` 完成契约草图、审核冻结、单向生成、菜单种子、Wire 装配与版本化迁移。

**[项目使用指南](docs/guide.md)** · [分类批量操作与 Excel](docs/guide.md#使用分类管理) · [可视化与批量生成](docs/generator.md#可视化与批量生成) · [接入工程](docs/guide.md#接入已有工程) · [核对权限](docs/iam.md#核对角色授权) · [当前待补项](docs/guide.md#当前待补项)

## 本地使用

后端、CLI 和默认容器构建均使用 Go `1.27.1`。前端的 Vue `3.5.41` 由 [pnpm catalog](frontend/pnpm-workspace.yaml) 和 [锁文件](frontend/pnpm-lock.yaml) 固定。另需 PostgreSQL、Node.js `^22.18.0 || ^24.12.0` 和 `pnpm@11.16.0`。以下命令从仓库根目录执行。

```bash
export GOTOOLCHAIN=go1.27.1
go -C tools/lambo install ./cmd/lambo
lambo --help
(cd frontend && pnpm install --frozen-lockfile)
```

将 `go env GOBIN` 指向的目录加入 `PATH`。未指定 `GOBIN` 时使用 `$(go env GOPATH)/bin`。

1. 创建 PostgreSQL 数据库。将 [后端开发配置](backend/config/local.yml) 复制到仓库外的私有路径，填写连接，设置 `data.auto_migrate: false`。HTTP 配置可以保持 `bootstrap.enabled: false`。
2. 从仓库根目录执行初始化，随后用同一配置运行后端。前端开发默认地址为 `http://localhost:5777`，代理转发到后端的 8000 端口。

```bash
export APP_CONF=/绝对路径/lambo.local.yml
lambo db init
lambo run
# 在另一个终端启动前端
(cd frontend && pnpm --filter @vben/web-ele run dev)
```

### 数据库初始化与健康检查

- `lambo db init` 直接执行版本迁移，随后在同一事务内初始化账号、IAM、部门岗位、字典和业务菜单，全程无需监听 HTTP 端口。新库默认账号 `admin` 和 `reader` 的初始密码均为 `12345678`。重复执行保留已有密码和人工撤权。对外开放前请[分别设置私有密码](docs/guide.md#初始账号与密码)。
- `lambo db` 的连接串优先使用 `--dsn`，其次是 `LAMBO_DB_DSN`、驱动专用变量（如 `LAMBO_POSTGRES_DSN`），最后读取 `APP_CONF` 指定的 JSON/YAML 或默认 `backend/config/local.yml`。驱动由 `LAMBO_DB_DRIVER` 或 `data.driver` 选择。迁移、菜单和运行环境应指向同一目标。仅执行版本迁移可用 `go -C backend run ./cmd/server migrate`，备份及恢复见[部署说明](deploy/README.md)。
- 只使用 psql 时，可执行 [docs/sql/postgresql/init.sql](docs/sql/postgresql/init.sql)：在一个事务内建好全部表与索引，登记迁移版本，并写入角色、基础菜单骨架和字典数据，可重复执行。它依次合并了同目录下的 `platform.sql`、`system.sql`、`business.sql`，三者分别对应平台、系统和业务模块，由 `tools/sql/build_init_sql.py` 从版本迁移和种子文件生成，划分规则见 [SQL 文件与模块边界](AGENTS.md#sql-文件与模块边界)。之后仍需运行 `lambo db init` 创建初始账号，并补齐按钮、授权、侧栏目录和各模块页面。
- [docs/init.sql](docs/init.sql) 保留为已建表环境的 IAM 骨架种子，其内容已包含在上述全量脚本中。完整初始化使用上述 CLI 入口。
- HTTP 启动会校验端口、数据库连接和日志配置。`GET /healthz` 检查进程响应，`GET /readyz` 检查数据库连接；响应带 `X-Request-ID`。具体接口见 [后端说明](backend/README.md)。

### 远程数据库连接

公网直连非标准端口（如 `9003`）时，部分网络会干扰 PostgreSQL 协议数据：TCP 握手与 `psql` 建连正常，但认证后查询挂起十几秒并返回 `unexpected EOF`，服务端日志对应 `could not receive data from client: Connection reset by peer`。这不是数据库或本项目配置问题。推荐走 SSH 隧道：

```bash
ssh -N -L 127.0.0.1:15432:127.0.0.1:9003 <主机别名>
# 之后 DSN 使用 127.0.0.1:15432
```

## 开发流程

1. 按[新功能开发规范](AGENTS.md#新功能先设计再开发)明确主体、状态、数据、展示方式及权限矩阵，展示开发图并核对成功和拒绝场景。
2. 根据[生成入口](docs/guide.md#选择生成入口)选择流程。完整契约走[蓝图审核与冻结](docs/blueprints/README.md)，普通字段定义可使用 [Studio 或批量清单](docs/generator.md#可视化与批量生成)。先预览再写入。
3. 按[接入清单](docs/guide.md#接入已有工程)补业务规则、版本迁移、Wire 构造函数、会话路由和菜单目录。安装种子后核对[实际角色授权](docs/iam.md#核对角色授权)。
4. 执行下列工程检查，按[交付验收](docs/guide.md#交付验收)复核真实页面、接口、数据和权限，记录验证边界并更新相关 Codemap 锚点。

```bash
go -C backend test ./...
go -C backend vet ./...
go -C backend build ./...
go -C tools/lambo test ./...
go -C tools/lambo vet ./...
go -C tools/lambo build ./...
(cd frontend && pnpm --filter @vben/web-ele run typecheck)
(cd frontend && pnpm --filter @vben/web-ele run build)
```

### 常用命令

| 命令 | 用途 |
| --- | --- |
| `lambo new shop --module github.com/example/shop` | 拉取 Lambo 模板并替换两个 Go 模块路径 |
| `lambo create studio` | 打开本机可视化配置器，预览并生成一个或多个模块 |
| `lambo create batch --schema modules.json --dry-run` | 批量预览[示例清单](docs/generator.md#可视化与批量生成)，去掉 `--dry-run` 写入，换为 `--check` 核对 |
| `lambo create all category --schema tools/lambo/examples/category.json --check` | 检查现有分类模块的生成产物 |
| `lambo create handler <模块>` | 只生成后端处理器 |
| `lambo run backend/cmd/server -- -conf config/local.yml` | 运行热重载并透传后端配置参数 |
| `lambo blueprint draft/review/freeze/generate/status <名称>` | 契约草图、第一次审核、冻结、单向生成与漂移检查 |
| `go -C backend run ./cmd/server migrate` | 执行 `backend/migrations/` 版本化迁移（需数据库连接） |
| `lambo db init` | 一键安装全部初始化种子：部门岗位页、系统字典、契约字典与所有模块菜单 |
| `lambo db seed <模块> --dry-run` | 预览单个模块菜单种子；去掉 `--dry-run` 安装页面、按钮与管理员授权 |
| `lambo wire backend/cmd/server/wire` | 手动注册构造函数和路由后，更新指定目录的 Wire 装配 |
| `lambo upgrade` | 更新 CLI，业务项目仍由自己的仓库维护 |

## 部署与项目文档

- [Docker 部署](deploy/README.md) 包含镜像构建、外部 PostgreSQL 配置、Compose 运行与验证边界。
- [工程约定](AGENTS.md) 描述代码边界和验收规则。[架构说明](docs/architecture/0001-foundation.md) 记录技术决策。
- [项目计划](plan.md) 记录阶段进度与验收。P0–P3 的源码、构建、单测与真实 PostgreSQL 16 联调已收口（版本化迁移、bootstrap、菜单/字典种子、API 权限与四档数据范围）；权限矩阵与浏览器验收按 [工程约定](AGENTS.md) 执行。镜像部署与 P4 视觉改造另行验收。

主要目录为 `backend/` 业务服务、`frontend/` 前端工作区、`tools/lambo/` CLI 与模板、`deploy/` 部署配置和 `docs/` 技术文档。

[MIT 许可证](LICENSE) · [上游来源与版权](THIRD_PARTY_NOTICES.md)
