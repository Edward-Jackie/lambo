# Docker 部署

本目录统一维护 Go 后端与 Vben Element Plus 前端的镜像和 Compose 配置。默认只发布一个 HTTP 入口，后端通过容器网络访问；不启动公共 Mock，也不安装开发 CLI。

主服务已接入 PostgreSQL、账号登录、角色和菜单授权、系统工具及分类管理。运行前必须提供私有数据库与初始化配置。容器部署需单独验证数据库版本、登录、菜单和实际业务接口。

## 构建与运行

需要 Docker Engine、BuildKit 和 Docker Compose v2.20+。所有命令从仓库根目录执行：

```bash
# 可选：调整端口、镜像名和后端配置文件；.env 不提交
cp deploy/.env.example deploy/.env

# 只校验配置，不启动容器
docker compose -f deploy/compose.yaml config --quiet

# 构建镜像，不启动业务服务
docker compose -f deploy/compose.yaml build

# 由开发者或运维明确执行启动
docker compose -f deploy/compose.yaml up -d --wait
```

默认访问 `http://127.0.0.1:8080`。远程部署时按实际入口调整 `HTTP_BIND` 和 `HTTP_PORT`；HTTPS 由外部网关终止，本配置不生成或管理域名证书。

```bash
# 前端静态服务和 Go HTTP 进程的健康检查
curl --fail http://127.0.0.1:8080/healthz
curl --fail http://127.0.0.1:8080/api/healthz

docker compose -f deploy/compose.yaml ps
docker compose -f deploy/compose.yaml logs --tail=100 -f
```

启动时会检查 PostgreSQL，并按配置执行迁移和初始化；`/healthz` 本身仅表示进程可响应，不持续检查数据库或鉴权。Compose 等待后端健康后再启动前端，不会替代后续业务验收。

## 文件与配置

| 文件 | 用途 |
| --- | --- |
| `backend.Dockerfile` | Go 多阶段编译，运行镜像不含 Go 工具和 CLI，使用 UID/GID 10001 |
| `frontend.Dockerfile` | 固定 pnpm、锁文件安装、内部包编译、类型检查，只构建 `@vben/web-ele`，以非 root Nginx 提供静态资源 |
| `*.Dockerfile.dockerignore` | 按镜像限制根目录构建上下文，排除依赖、产物、本地配置、工具和无关服务代码 |
| `compose.yaml` | 镜像构建、容器网络、健康依赖、端口、日志卷、只读根文件系统和退出宽限时间 |
| `backend.yml` | 公开的容器基础配置，固定容器端口 8000，日志写 stdout 和 `/app/storage/logs/` |
| `frontend.env` | 构建期公开配置：Lambo 标题、同域 API、history 路由、关闭 Mock 和额外压缩包 |
| `nginx.conf` | 静态资源、SPA 回退、API 代理、WebSocket/SSE 转发与 Docker DNS 重解析 |
| `.env.example` | Compose 运行参数示例，复制为 `.env` 后按环境修改 |

后端通过既有 `APP_CONF` 加载配置。自定义文件可放 `deploy/backend.local.yml`，并在 `.env` 中设置 `BACKEND_CONFIG_FILE=./backend.local.yml`；此类本地配置已加入忽略规则，不会进入构建上下文。绑定文件必须已存在，并对容器 UID 10001 可读；其中 HTTP 端口仍需为 8000。请在私有配置填写数据库连接。容器默认关闭启动时自动迁移和账号初始化。首次运行 `docker compose run --rm backend init-db` 时会创建[初始账号](../docs/guide.md#初始账号与密码)。对外开放前请分别配置管理员和只读用户的私有密码。

`frontend.env` 会由构建器复制为 `apps/web-ele/.env.production.local`。Vben 的全局配置插件直接读取环境文件，因此仅给运行中的 Nginx 设置 `VITE_*` 不会生效，修改此文件后需要重建前端镜像。前端配置会下发浏览器，不存放服务端密钥。

## API 与缓存约定

浏览器统一使用同域 `/api` 入口。Nginx 保留完整 `/api/` 路径交给 Go，例如 `/api/categories?page=1` 对应后端同名路径；API 的 401、404 和 5xx 不会回退成 `index.html`。后续业务接口与生成器的 `api` 定义需使用相同的后端路径。

`/api/healthz` 单独代理到后端 `/healthz`，仅用于进程连通性验证。登录、菜单、权限码与分类接口均由真实主服务提供，客户端 baseURL 为 `/`，不会重复拼接 `/api`。反向代理关闭接口缓存、缓冲和自动重试；静态版本文件长期缓存，入口 HTML 和 `_app-config*.js` 不长期缓存，SPA 深层路径可回退到首页。

## 更新与停止

```bash
# 从当前源码重建并更新；不会删除日志卷
docker compose -f deploy/compose.yaml build
docker compose -f deploy/compose.yaml up -d --wait --remove-orphans

# 停止，保留日志卷
docker compose -f deploy/compose.yaml down
```

默认镜像名为 `lambo-backend:local`、`lambo-frontend:local`。需要发布镜像时先在 `.env` 指定带仓库和不可变版本号的 `BACKEND_IMAGE`、`FRONTEND_IMAGE`，由运维执行 `docker compose push`；本配置不会自动发布镜像或清理旧版本。使用既有镜像的服务器可执行 `docker compose pull` 后 `docker compose up -d --no-build --wait`，服务器仍需要这份 Compose 和后端配置文件。

日志同时保留容器日志轮转和后端文件轮转。Compose 不包含数据库、Redis 或备份服务；PostgreSQL 通过私有 DSN 连接外部实例。生产迁移、备份及恢复流程仍需另行落实。

## 配置校验与开发配置示例

`config.Validate`（`backend/pkg/config`）校验以下真实键，缺失或非法时返回带具体键名的错误：

| 键 | 要求 |
| --- | --- |
| `http.port` | 必填，1—65535；容器内固定 8000 |
| `data.postgres.dsn` | 必填；公开配置留空，由 `LAMBO_POSTGRES_DSN` 或私有配置注入 |
| `log.log_level` | 必填，`debug` / `info` / `warn` / `error` |
| `log.encoding` | 必填，`console` / `json` |
| `bootstrap.*` | 默认登录账号为 `admin` 和 `reader`，两个初始密码均为 `12345678`。自定义密码至少 8 个字符 |

本项目数据库连接以单个 DSN 提供，没有 `host` / `port` / `user` / `dbname` 这类独立键。本地开发示例（保存为已忽略的 `deploy/backend.local.yml`，不含任何真实凭据）：

```yaml
env: local
http:
  port: 8000
data:
  postgres:
    dsn: ""            # 占位：用环境变量 LAMBO_POSTGRES_DSN 注入，切勿写入文件
  auto_migrate: false  # 改用版本化迁移，避免启动时隐式改表
bootstrap:
  enabled: false
  admin_username: admin
  admin_password: ""   # 留空使用默认初始密码
  reader_username: reader
  reader_password: ""  # 留空使用默认初始密码
log:
  log_level: debug
  encoding: console
  log_file_name: ./storage/logs/server.log
  max_backups: 30
  max_age: 7
  max_size: 1024
  compress: true
```

示例中的 `dsn` 必须替换为实际连接。已有账号请通过个人中心或用户管理修改密码，重复执行初始化不会重置密码。

## 版本化迁移、备份与恢复

迁移文件位于 `backend/migrations/`，命名 `<版本号>_<名称>.up.sql` / `.down.sql`。`migrate` 子命令按版本号升序执行 `.up.sql`，用 `schema_migrations(version, applied_at)` 记录已应用版本，已应用的版本自动跳过（幂等）；数据库中出现目录里没有的版本，或跳过中间版本，都会报错并停止。实现未引入第三方迁移库。

新建的空库也可以不经过迁移器，直接用 psql 执行 [docs/sql/postgresql/init.sql](../docs/sql/postgresql/init.sql)。它由同一批版本迁移的建表语句按模块拼接而成，在一个事务内建好全部表与索引、登记版本 1–7，并写入角色、基础菜单骨架和字典数据。执行后仍需运行 `lambo db init` 创建初始账号并补齐按钮、授权和模块页面。需要按模块分步执行时，按 `platform.sql`、`system.sql`、`business.sql` 的顺序，各自加上 `-1` 参数放入单个事务执行。

### 升级用户和角色编辑版本

版本 7 为 `lambo_accounts` 和 `system_role` 增加 `version`，已有记录从 1 开始。升级前备份数据库，版本低于 6 时先[核对历史重名](#升级前核对姓名)。暂停旧版本写入，使用新版本在仓库根目录执行 `lambo db init`，或在 Compose 目录执行 `docker compose run --rm backend init-db`。确认 `schema_migrations` 已登记 7，两表都有版本列后再切换前后端，刷新旧页面。

自定义初始登录账号与用户管理遵循[同一格式](../docs/guide.md#初始账号与密码)。已初始化的库保持 `bootstrap.enabled: false`。上线后用两个窗口分别验证角色状态和用户资料，旧表单提交应收到 [409 编辑冲突](../docs/iam.md#编辑冲突)，重新读取后可保存。

### 升级前核对姓名

版本 6 为 `lambo_accounts.real_name` 增加唯一索引。已有库先运行以下只读查询，检查所有账号（含停用用户）是否有重复姓名。

```sql
SELECT real_name, COUNT(*) AS account_count
FROM lambo_accounts
GROUP BY real_name
HAVING COUNT(*) > 1;
```

若有结果，先按登录账号核实人员归属，通过原有用户管理页面更正重名记录，确认查询结果为空再升级。仍有重名时迁移会停止，原记录保留，不会自动合并、改名或删除用户。

### 生产迁移步骤

1. 选择业务低峰或停写窗口，先完成备份（见下）。
2. 由运维在受管环境执行，命令从 `backend/` 目录运行：

   ```bash
   export APP_CONF=/path/to/private.yml
   export LAMBO_POSTGRES_DSN='postgres://...'
   go run ./cmd/server migrate                    # 默认读取 ./migrations
   go run ./cmd/server migrate -dir ./migrations # 也可显式指定目录
   ```

   生产建议使用编译后的二进制而非 `go run`，并确保 `migrations/` 目录随镜像或发布包分发。命令会先执行 `config.Validate`，再复用与 HTTP 服务相同的数据库连接逻辑。
3. 核对输出的版本文件列表，确认 `schema_migrations` 新增了对应版本。
4. 启动服务并验证 `/healthz`（进程存活）与 `/readyz`（数据库连接池实时 Ping，不可用时返回 503）。装配层已通过 `NewEngineWithChecks(httpserver.PingFromDB(sqlDB))` 注入真实就绪检查，其中 `sqlDB` 由 `gorm.DB.DB()` 取得；所有响应带 `X-Request-ID`，启动前会执行 `config.Validate` 校验必填配置。
5. 后续变更一律新建更高版本号的文件，禁止改写已执行过的 `.up.sql`。

### 备份与恢复

```bash
# 自定义格式备份，便于校验与选择性恢复
pg_dump --format=custom --no-owner --file=lambo_$(date +%F_%H%M).dump "$LAMBO_POSTGRES_DSN"

# 恢复到同一目标库；--clean --if-exists 会先删除同名对象
pg_restore --clean --if-exists --no-owner --dbname="$LAMBO_POSTGRES_DSN" lambo_2026-01-01_1200.dump
```

`pg_dump` / `pg_restore` 需要与目标库大版本兼容的客户端工具；连接信息可通过 `DATABASE_URL` 或 `PG*` 环境变量提供，密码不要写进命令行历史。恢复前确认目标库对象可以被丢弃，建议先恢复到空库演练。

### 回滚注意事项

- `.down.sql` 不会由 `migrate` 自动执行，必须人工审核后在维护窗口执行；`000001_init.down.sql` 会按逆序 `DROP TABLE`，将丢失全部业务数据。
- 回滚前必须完成一次可验证的 `pg_dump` 备份，并确认备份文件能被 `pg_restore --list` 读取。
- 不要手工删除 `schema_migrations` 中的版本行来「重跑」迁移：执行器会把缺失的中间版本识别为乱序并拒绝执行。
- 若回滚后已有新版本数据，优先编写更高版本号的补偿迁移，而不是直接回滚基线。
- 建议在预发库完整演练「备份 → 迁移 → 回滚 → 恢复」后再上生产。

**本机未执行真实数据库验证**：当前机器没有 PostgreSQL、Docker 与 `psql`，`migrate` 命令、`.up.sql` DDL、`pg_dump` / `pg_restore` 流程都只做了代码与文档层面的检查，未在数据库上实际执行；`MigrationRunner` 的单测只覆盖版本收集、计划生成与 SQL 拆分等纯函数。

## 验证边界

本轮已验证 Compose 配置解析、后端健康接口、Linux amd64/arm64 编译、前端同等构建流程及产物 API 配置。当前机器 Docker 引擎未运行，尚未完成镜像构建、Nginx 容器语法检查和实际容器网络验证；需要在 Docker 可用的环境执行上述 `build` 与健康检查。版本化迁移、备份与恢复同样因本机缺少 PostgreSQL 而未做数据库验证，详见上一节。

配置语义参考：[构建上下文与专用忽略文件](https://docs.docker.com/build/concepts/context/)、[Compose 健康依赖](https://docs.docker.com/compose/how-tos/startup-order)、[Nginx 代理路径规则](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_pass)。
