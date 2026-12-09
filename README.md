# Lambo

基于 Vben Admin、Element Plus 和 Nunu Basic 的 Go / Vue 业务脚手架，面向「AI 快速开发」。内置 PostgreSQL、账号会话、角色/菜单/按钮授权、RuoYi 风格部门岗位与数据范围、字典/参数/日志审计/文件能力，以及一个部门申请审批流程示例。使用 `lambo` 完成契约草图、审核冻结、单向生成、菜单种子、Wire 装配与版本化迁移。

## 本地使用

后端、CLI 和默认容器构建均使用 Go `1.27.1`。前端的 Vue `3.5.41` 由 [pnpm catalog](frontend/pnpm-workspace.yaml) 和 [锁文件](frontend/pnpm-lock.yaml) 固定。另需 PostgreSQL、Node.js `^22.18.0 || ^24.12.0` 和 `pnpm@11.16.0`。以下命令从仓库根目录执行。

```bash
export GOTOOLCHAIN=go1.27.1
go -C tools/lambo install ./cmd/lambo
lambo --help
(cd frontend && pnpm install --frozen-lockfile)
```

将 `go env GOBIN` 指向的目录加入 `PATH`。未指定 `GOBIN` 时使用 `$(go env GOPATH)/bin`。

1. 创建 PostgreSQL 数据库。将 [后端开发配置](backend/config/local.yml) 复制到仓库外的私有路径，填写连接及管理员、只读账号的用户名和密码，每个密码为 12–72 字节。使用版本迁移时设置 `data.auto_migrate: false`。HTTP 配置可以保持 `bootstrap.enabled: false`。
2. 从仓库根目录执行初始化，随后用同一配置运行后端。前端开发默认地址为 `http://localhost:5777`，代理转发到后端的 8000 端口。

```bash
export APP_CONF=/绝对路径/lambo.local.yml
lambo db init
lambo run
# 在另一个终端启动前端
(cd frontend && pnpm --filter @vben/web-ele run dev)
```

### 数据库初始化与健康检查

- `lambo db init` 直接执行版本迁移，随后在同一事务内初始化账号、IAM、部门岗位、字典和业务菜单，全程无需监听 HTTP 端口。首次 IAM 初始化需要私有凭据，已初始化后可移除初始密码。重复执行保留已有账号密码和人工撤销的授权。
- 连接优先级为 `--dsn`、`LAMBO_POSTGRES_DSN`、`APP_CONF` 指定的 JSON/YAML 配置、`backend/config/local.yml`。相对 `APP_CONF` 以命令启动目录为基准。部署升级可只执行 `go -C backend run ./cmd/server migrate`；单独安装模块菜单使用 `lambo db seed <模块>`。旧库先核对实际版本和配置，备份及恢复见 [部署说明](deploy/README.md)。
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

所有新功能先做需求分析、功能规划和展示形式设计，用项目技能出示本地开发图后再编码。纯接口和后台任务用图说明调用方、处理过程和可观察的结果。具体步骤见[新功能开发规范](AGENTS.md#新功能先设计再开发)。

1. **定义并验收需求**。确认角色、成功与失败场景，梳理业务流程。把字段、具名枚举、动作与状态流转、权限、数据范围和验收场景写入 `docs/contracts/<名称>.json`（唯一真源）。完整检查标准见 [开发规范](plan.md#121-流程与阶段审核) 与 [契约与草图说明](docs/blueprints/README.md)。
2. **先出草图，再决定要不要生成**。依次运行 `lambo blueprint draft <名称>`（只出设计草图、Schema 草稿与 Codemap，不写业务代码）、`review`（第一次审核）、`freeze`（冻结基线）、`generate --dry-run`（预览产物），确认后才执行 `generate`。含状态动作的契约不会生成普通 CRUD，只产出枚举、字典数据、前端类型与流程骨架；业务动作需手写。字段级起始代码仍可用 `lambo create all <模块> --schema <字段文件>`，见 [生成器说明](docs/generator.md)。
3. **接入真实业务**。补齐领域规则和数据范围，在 Wire 的迁移清单和会话路由中加入模块，并在 `provideMenuCatalog` 注册生成的 `<模块>MenuRegistration()`。运行 `lambo wire` 更新装配。
4. **安装业务菜单**。新增或改动单个模块时，运行 `lambo db seed <模块> --dry-run` 查看生成的第三版种子，再执行 `lambo db seed <模块>`；首次搭建环境请直接用 `lambo db init` 一次装完部门岗位页、字典与全部模块菜单。命令使用当前项目后端的注册目录校验，在同一事务安装菜单、按钮和默认管理员授权。对安装历史不完整的旧库，仅在核实模块从未安装后使用 `--new`。DSN 依次来自 `--dsn`、`LAMBO_POSTGRES_DSN`、`backend/config/local.yml` 中的 `data.postgres.dsn`。
5. **验证并交付**。运行下列验证，在真实开发库和页面验证操作成功、越权拒绝与持久化。生成器产物有手写修改时先预览再合并。完成后记录验证证据及剩余边界，更新相关 Codemap 源码锚点。

```bash
go -C backend test ./...
go -C backend vet ./...
go -C backend build ./...
go -C tools/lambo test ./...
(cd frontend && pnpm --filter @vben/web-ele run typecheck)
(cd frontend && pnpm --filter @vben/web-ele run build)
```

### 常用命令

| 命令 | 用途 |
| --- | --- |
| `lambo new shop --module github.com/example/shop` | 拉取 Lambo 模板并替换两个 Go 模块路径 |
| `lambo create all category --schema tools/lambo/examples/category.json --check` | 检查现有分类模块的生成产物 |
| `lambo create handler <模块>` | 只生成后端处理器 |
| `lambo run backend/cmd/server -- -conf config/local.yml` | 运行热重载并透传后端配置参数 |
| `lambo blueprint draft/review/freeze/generate/status <名称>` | 契约草图、第一次审核、冻结、单向生成与漂移检查 |
| `go -C backend run ./cmd/server migrate` | 执行 `backend/migrations/` 版本化迁移（需数据库连接） |
| `lambo db init` | 一键安装全部初始化种子：部门岗位页、系统字典、契约字典与所有模块菜单 |
| `lambo db seed <模块> --dry-run` | 预览单个模块菜单种子；去掉 `--dry-run` 安装页面、按钮与管理员授权 |
| `lambo wire all` | 用固定版本的 Wire 更新后端装配 |
| `lambo upgrade` | 更新 CLI，业务项目仍由自己的仓库维护 |

## 部署与项目文档

- [Docker 部署](deploy/README.md) 包含镜像构建、外部 PostgreSQL 配置、Compose 运行与验证边界。
- [工程约定](AGENTS.md) 描述代码边界和验收规则。[架构说明](docs/architecture/0001-foundation.md) 记录技术决策。
- [项目计划](plan.md) 记录阶段进度与验收。P0–P3 的源码、构建、单测与真实 PostgreSQL 16 联调已收口（版本化迁移、bootstrap、菜单/字典种子、API 权限与四档数据范围）；权限矩阵与浏览器验收按 [工程约定](AGENTS.md) 执行。镜像部署与 P4 视觉改造另行验收。

主要目录为 `backend/` 业务服务、`frontend/` 前端工作区、`tools/lambo/` CLI 与模板、`deploy/` 部署配置和 `docs/` 技术文档。

[MIT 许可证](LICENSE) · [上游来源与版权](THIRD_PARTY_NOTICES.md)
