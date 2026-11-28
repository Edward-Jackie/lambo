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

1. 创建本地开发数据库，将 [后端开发配置](backend/config/local.yml) 复制到仓库外的私有路径，填写 `data.postgres.dsn`。首次启动启用 `data.auto_migrate` 和 `bootstrap.enabled`，填写管理员和只读账号的密码，每个密码为 12–72 字节。
2. 在两个终端分别运行后端和前端。后端默认端口为 8000，前端默认地址为 [http://localhost:5777](http://localhost:5777)，开发代理转发 `/api`。
3. 使用配置中指定的账号登录。完成初始化后关闭 `bootstrap.enabled`。数据库配置、环境变量和 HTTP 接口见 [后端说明](backend/README.md)。

```bash
APP_CONF=/绝对路径/lambo.local.yml lambo run
(cd frontend && pnpm --filter @vben/web-ele run dev)
```

### 使用 init.sql 初始化基础数据

本地空库默认由首次启动完成建表、账号和 IAM 初始化。需要手工装入基础数据时，在 **已建表的新库** 中执行 [docs/init.sql](docs/init.sql)，再按上面的账号配置启动后端。

```bash
psql -X -v ON_ERROR_STOP=1 -d lambo_dev -f docs/init.sql
```

`init.sql` 写入管理员与只读角色以及目录、页面骨架。首次启动继续创建账号、按钮和授权。脚本有事务锁和安装标记，对已完成基础初始化的库重复执行会保留数据。表结构迁移与业务模块菜单分别走各自的入口，详见 [IAM 说明](docs/iam.md)。

### 健康检查、配置校验与建表方式

- 启动前执行 `config.Validate`：`http.port`、`data.postgres.dsn`、`log.log_level`、`log.encoding` 必填；启用 `bootstrap.enabled` 时还需两个账号的密码，缺项会报出具体键名。
- `GET /healthz` 只表示 HTTP 进程可响应；`GET /readyz` 使用真实数据库连接池 Ping，数据库不可用时返回 503。所有响应带 `X-Request-ID`。
- 建表二选一：开发可用 `data.auto_migrate=true` 由 GORM 自动迁移；生产请用 `go -C backend run ./cmd/server migrate` 执行 `backend/migrations/`，并把 `auto_migrate` 设为 `false`，避免两套机制同时改表造成索引命名冲突。备份与恢复见 [部署说明](deploy/README.md)。
- 菜单与按钮权限通过 `lambo db seed <模块>` 安装。**完整初始化请用 `lambo db init`**：它会按序执行部门/岗位/数据范围页面（`dept_post.sql`）、系统字典（`dict_seed.sql`）、契约生成的字典数据（`*_dict.sql`）以及全部模块的第三版菜单种子。只跑 `lambo db seed` 会漏掉前三类，得到「菜单有、部门岗位页与字典为空」的半初始化状态。
- 上述链路已在真实 PostgreSQL 16 上联调：空库 → `migrate`（19 表 / 66 索引）→ 首次启动 bootstrap（账号、角色、IAM 骨架、13 个按钮、授权）→ `lambo db init`（52 个菜单项、9 个字典类型 / 26 个成员）。

### 完整初始化顺序（空库到可用后台）

```bash
# 1. 建表：生产用版本化迁移，同时把 data.auto_migrate 设为 false
go -C backend run ./cmd/server migrate

# 2. 首次启动：bootstrap.enabled=true + 四个账号配置，创建 admin/reader、
#    角色、IAM 骨架、按钮派生与管理员授权。看到「服务已就绪」后即可关闭进程。
LAMBO_BOOTSTRAP_ENABLED=true go -C backend run ./cmd/server

# 3. 一键安装其余种子：部门/岗位/数据范围页、系统字典、契约字典、全部模块菜单
lambo db init

# 4. 关闭 bootstrap.enabled，重新启动服务并登录
go -C backend run ./cmd/server
```

`lambo db init` 的每个脚本都幂等，可重复执行；已安装的模块会提示「保留现有菜单及授权」。DSN 依次来自 `--dsn`、`LAMBO_POSTGRES_DSN`、`backend/config/local.yml`。

### 远程数据库连接

公网直连非标准端口（如 `9003`）时，部分网络会干扰 PostgreSQL 协议数据：TCP 握手与 `psql` 建连正常，但认证后查询挂起十几秒并返回 `unexpected EOF`，服务端日志对应 `could not receive data from client: Connection reset by peer`。这不是数据库或本项目配置问题。推荐走 SSH 隧道：

```bash
ssh -N -L 127.0.0.1:15432:127.0.0.1:9003 <主机别名>
# 之后 DSN 使用 127.0.0.1:15432
```

## 开发流程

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
- [项目计划](plan.md) 记录阶段进度与验收。P0–P3 的源码、构建、单测与真实 PostgreSQL 16 联调已收口（版本化迁移、bootstrap、菜单/字典种子、API 权限与四档数据范围）；浏览器 UI 验收、镜像与容器部署、P4 视觉改造仍是明确的未验证边界。

主要目录为 `backend/` 业务服务、`frontend/` 前端工作区、`tools/lambo/` CLI 与模板、`deploy/` 部署配置和 `docs/` 技术文档。

[MIT 许可证](LICENSE) · [上游来源与版权](THIRD_PARTY_NOTICES.md)
