# Lambo 代码生成器

从项目根目录执行命令。用 `go -C tools/lambo install ./cmd/lambo` 安装当前源码内嵌的模板。`lambo upgrade` 下载已发布的 CLI，不能更新业务项目或获取未推送的修改。

## 命令与产物

先用已有的[分类字段定义](../tools/lambo/examples/category.json)检查安装版本。这条命令只比对文件，不连接数据库。

```bash
lambo create all category --schema tools/lambo/examples/category.json --check
```

普通独立页面应显示 10 个文件一致。省略 `--schema` 会按模块名和一个示例字段生成，分类的实际 API 和权限前缀也会变。下表中各层命令可按需单独调用，传入同一份字段文件。

| 命令 | 产物或用途 |
| --- | --- |
| `lambo create studio` | 本机可视化编辑、预览、下载清单和确认生成 |
| `lambo create batch --schema modules.json` | 同一批次生成多个完整模块 |
| `lambo create model <名称>` | 模型、请求、查询、分页和字段校验 |
| `lambo create repository <名称>` | 查询、写入、批删、导入事务和导出取数 |
| `lambo create service <名称>` | 参数校验、默认值、批量选择校验和工作簿转换 |
| `lambo create handler <名称>` | 9 个 HTTP 接口、路由鉴权、菜单注册函数和日志 |
| `lambo create backend <名称>` | 以上 4 个后端文件，单独生成某一层可能缺少相邻层依赖 |
| `lambo create frontend <名称>` | API、字段配置、列表、表单、路由及 1 份菜单种子 |
| `lambo create all <名称>` | 普通模块合计 10 个文件。组合页面复用手写组件，省去列表、表单和字段配置 |
| `lambo db seed <名称> --dry-run` | 只显示现有菜单种子，不访问数据库，也不检查实际授权 |

`create` 从当前目录向上找项目。`--root` 可指定目标工程，`--schema` 和 `--tpl-path` 相对当前工作目录解析。单模块和批量命令可用 `--dry-run` 预览或 `--check` 核对全部目标文件，二者互斥。名称限小写英文、数字和中间的连字符或下划线。

## 可视化与批量生成

1. 在要写入的工程运行 `lambo create studio`。默认打开浏览器，`--open=false` 可只打印地址。服务仅监听本机临时端口，地址含本次凭据，请勿转发。用 `Ctrl+C` 关闭。
2. 用「导入配置」载入单模块字段 JSON 或批量清单，或在左侧「新增模块」。导入会替换编辑区，先用「下载清单」保留自己的改动。网页提交的清单上限为 2 MiB。
3. 填好模块名、后端域、权限前缀、父目录、数据范围和字段。用「设置」配置选项、默认值和长度。排序影响列表、表单及模板列顺序。
4. 点「预览全部」，先核对目标根目录和新增、一致、冲突数量，再逐文件检查差异。只有确认后才写入。清单或文件发生变化、预览失效时重新预览。此入口不接收 `--schema`、`--tpl-path`、`--check` 或 `--dry-run`。

下面是可保存为 `modules.json` 的双模块示例。每一项都要有 `name`。示例显式指定了系统模块的权限前缀，业务模块按创建人和部门过滤。

```json
{
  "modules": [
    {
      "name": "asset-card",
      "domain": "business",
      "title": "资产卡片",
      "api": "/api/asset-cards",
      "permission": "business:asset-card",
      "dataScope": {"ownerField": "created_by", "deptField": "dept_id"},
      "fields": [
        {"name": "title", "type": "string", "label": "资产名称", "required": true, "search": true, "maxLength": 128},
        {"name": "stock", "type": "number", "label": "库存", "search": true, "queryType": "gt"},
        {"name": "receivedOn", "type": "string", "label": "入库日", "widget": "date", "search": true, "queryType": "between"},
        {"name": "photo", "type": "string", "label": "照片", "widget": "image"}
      ]
    },
    {
      "name": "label-kind",
      "domain": "system",
      "title": "标签分类",
      "api": "/api/system/label-kinds",
      "permission": "system:label-kind",
      "parentRouteName": "SystemTools",
      "fields": [
        {"name": "title", "type": "string", "label": "名称", "required": true, "maxLength": 64},
        {"name": "enabled", "type": "boolean", "label": "启用", "widget": "radio", "default": true, "search": true, "queryType": "ne"}
      ]
    }
  ]
}
```

```bash
lambo create batch --schema modules.json --dry-run
# 完成设计评审并确认差异后再写入
lambo create batch --schema modules.json
lambo create batch --schema modules.json --check
```

两个普通新模块合计 20 个文件。批量检查模块名、表名、API、权限前缀、路由、组件和 Go 标识冲突。遇到冲突停止整批写入，内容一致的文件跳过。写入失败时撤销本批新文件，检查错误信息确认是否存在未清理的文件。文件生成不执行迁移、Wire 注册或数据库授权。

## 契约中的权限、组合页面与流程

- `create` 使用字段定义。已有 [Domain 契约](blueprints/README.md) 时使用 `lambo blueprint generate <名称>`。蓝图的 `schema.json` 含版本、摘要等投影信息，不能直接交给 `create --schema` 或 Studio。
- `accessRules` 登记 `role`、`entry`、`permission`、`mode`、`scope`、`allowScenario` 与 `denyScenario`。模式为 `execute` 或 `delegate`，正反场景引用契约的 `success` 和 `failure` 场景。业务动作需对应相同的 `rule`。受限的普通 CRUD 同时声明 `dataScope`，共享资源明确写 `scope: "all"`。角色矩阵还需要落实到 IAM 和接口。
- 组合页面仅在入口所属模块声明。例如 `"page":{"path":"/business/team-desk","routeName":"TeamDesk","component":"/business/team-desk/overview","modules":["category"]}`。先实现 `views/business/team-desk/overview.vue`。生成时校验组件、路由和协作契约。页面使用所属模块的查询码，协作模块的 API 各自注册、授权和鉴权。已安装菜单更换入口时需要显式迁移绑定。
- `actions` 或 `transactionRules` 非空时，蓝图生成契约产物、流程骨架和手写任务。显式声明组合页时还生成路由与菜单种子。状态写入、校验、条件更新和并发控制由业务实现。多初态、分支、重开及事务场景见[席位预约示例](../tools/lambo/examples/seat-booking.json)。

## 开发期字段定义

| 属性 | 当前行为及约束 |
| --- | --- |
| `name`、`title` | 单模块命令可省略 `name`，提供时须与命令一致。标题默认使用名称 |
| `domain`、`parentRouteName` | 后端默认 `business`，父目录 `BusinessWorkspace`。选 `system` 默认挂 `SystemTools`。自定义上级填写目录的路由名，管理员须可访问该目录及其祖先 |
| `api`、`permission` | 默认 `/api/<名称>` 和 `business:<名称>`。切换到系统域时仍需显式填写 `/api/system/...` 和 `system:...`，不自动转换复数或前缀 |
| `idType` | 默认 `number`，限制在 JS 安全整数范围。`string` 使用 UUID |
| `dataScope` | 标准组合为 `{"ownerField":"created_by","deptField":"dept_id"}`。Studio 新增模块默认开启。手写字段 JSON 省略时没有通用行级过滤，仍校验动作权限 |
| `page` | 可选组合页面，指定 `path`、`routeName`、`component` 和协作模块 `modules` |
| `fields` | 至少一个可编辑字段。`name` 用小驼峰，`label` 使用中文，`description` 说明含义与赋值方。避免 `id`、时间戳、分页参数、`selectedId` 及区间派生名冲突 |
| `type`、`required`、`default` | `string`、`number`、`boolean`。默认值须匹配类型、选项和长度。`0` 和 `false` 都是有效值 |
| `readOnly`、`maxLength` | 只读字段不进入编辑表单和导入模板。普通 CRUD 的只读必填字段须有默认值。长度仅用于字符串，按 UTF-16 代码单元计算 |
| `search`、`queryType` | 开启 `search` 后才能设查询方式。每个字段在生成时确定一种操作符 |
| `sensitive` | 禁止作为查询条件，排除 Excel 导出。列表、详情及可写字段的导入不会因此自动脱敏或禁用，机密字段需单独设计输出与写入白名单 |
| `options` | 静态选项如 `[{"label":"启用","value":1},{"label":"停用","value":0,"disabled":true}]`。值与字段类型一致，已停用值可查和回显，不可作为新提交值 |

### 控件与存储

| `widget` | 类型与用法 |
| --- | --- |
| 省略、`input`、`textarea`、`number` | 省略时按类型和选项推断。单行和多行使用字符串，数字输入使用 `number`。当前数字链路为 JS 数字和 Go `float64`，未提供精确小数 |
| `select`、`radio` | 配置 `options`，布尔值可用默认的是、否选项 |
| `checkbox` | 字符串多选，单值不能包含英文逗号。按配置顺序保存，如 `A,B`。相等查询匹配整个组合 |
| `tree` | 字符串或数值单选。子项用同类型的 `parent` 引用上级的 `value`，允许数值 `0`。不得缺少上级或形成环 |
| `date`、`datetime` | 字符串按 `YYYY-MM-DD` 或 `YYYY-MM-DD HH:mm:ss` 存储。契约确定业务时区，生成器不自动换算时区 |
| `image`、`file` | 字符串保存单个系统文件 ID。上传需 `system:file:upload`，查询文件名需 `system:file:query`，预览和下载需 `system:file:download`。移除关联保留文件本身 |
| `editor` | 富文本保存 HTML，列表提取纯文本。对外展示前按业务做内容清理，不直接渲染未经处理的 HTML |

树选择只表达字段选项。树表、主从表、远程字典联动和特殊附件归属需要另行实现。动态字典接口见[字典管理](dict.md)。

### 查询规则

- 默认对无选项的普通文本做字面包含查询，其他字段默认相等。`eq` 和 `ne` 分别表示等于和不等于。`like` 只用于无选项的可搜索文本，输入的 `%`、`_` 按字面匹配。
- `gt`、`gte`、`lt`、`lte` 用于数值和日期类字段。`between` 只用于日期或日期时间，字段名后加 `Start`、`End`，两端都包含，接口可只给一端。反向区间返回 400。日期时间选择器默认覆盖开始日零点至结束日 23:59:59，可调整具体时间。
- 例如上面的资产卡片用 `GET /api/asset-cards?stock=5&receivedOnStart=2026-12-01&receivedOnEnd=2026-12-31` 查询 12 月入库且库存大于 5 的记录。多个条件按 AND 组合。
- 列表使用 `useBusinessGrid`，按字段声明顺序显示筛选，首行以外默认折叠。没有搜索字段时省去搜索表单。分页默认第 1 页、每页 20 条，最多每页 100 条、页码 1000000，按 ID 倒序。对包含查询与总数统计按真实数据量检查索引和耗时。

## API 契约

下面是已接入的[分类接口](../backend/internal/business/handler/category.go)。权限后缀接在 `catalog:category` 后。普通成功响应从 `{code, data, message}` 取 `data`，模板和导出成功时直接返回工作簿。

| 操作 | 方法与路径 | 权限后缀 | 输入与返回 |
| --- | --- | --- | --- |
| 分页 | `GET /api/categories` | `query` | `page`、`pageSize`、`name`、`status`，返回 `{items,total}` |
| 详情 | `GET /api/categories/:id` | `query` | 返回单条记录 |
| 新增 | `POST /api/categories` | `create` | 可编辑字段 JSON，返回新增记录 |
| 编辑 | `PUT /api/categories/:id` | `update` | 完整替换可编辑字段，返回更新记录 |
| 删除 | `DELETE /api/categories/:id` | `delete` | 成功时 `data` 为空 |
| 批量删除 | `POST /api/categories/batch-delete` | `delete` | `{"ids":[1,2]}`，返回 `{count}` |
| 下载模板 | `GET /api/categories/import-template` | `import` | 返回只含可编辑列的 `.xlsx` |
| 导入 | `POST /api/categories/import` | `import` | `multipart/form-data` 的唯一文件字段 `file`，返回 `{count}` |
| 导出 | `GET /api/categories/export` | `export` | 使用列表筛选条件，可加 `selectedId=1&selectedId=2`，返回 `.xlsx` |

新增对缺省字段应用默认值。编辑须提交所有可编辑的必填字段，缺省或显式 `null` 的可选字段清空为数据库 `NULL`。只读字段、ID、时间戳和未知字段禁止写入。数值零、布尔假与缺省值分别处理。

### 批量操作与 Excel

- 勾选仅限当前页，换页或重新查询会清空。批删和勾选导出各接受 1–100 个不重复的 ID。批删有确认框，任一记录不存在或不在删除范围内，整批回滚。
- 模板与导入共用 `import` 权限。工作簿仅含一张表，文件不超过 5 MiB，表头后最多 2000 行。保持模板列名和顺序，禁止公式。空行跳过，按新增规则校验，有错时按行列提示修正。所有写入共用一个事务，只新增，不执行更新或自动去重。超时后先核对入库结果再决定是否重传。
- 未勾选时，导出上次成功查询的筛选条件在**导出权限范围**内的全部结果，忽略页码。最多 10000 行，超限需缩小范围。勾选后同时应用筛选和所选 ID，未全部命中时拒绝下载。导出含 ID，模板只含可编辑字段，不能直接把导出表作为导入模板。
- JSON 写请求上限 1 MiB，Excel 另按上传限制处理。参数或表格错误返回 400，缺少操作权限返回 403，记录缺失或批量未全部命中可返回 404，请求过大返回 413。数据库错误返回 500，按请求 ID 追查日志。下载失败时前端解析二进制响应中的 JSON 错误。

## 后端装配与数据库

生成器按 `domain` 将后端文件放入 `backend/internal/business` 或 `backend/internal/system` 的 `model`、`repository`、`service`、`handler`。前端统一在 `frontend/apps/web-ele/src` 下的 `api/business`、`views/business` 和 `router/routes/modules/business`。Vben 按 `/api/menu/all` 加载实际菜单，生成的路由文件不能替代数据库页面授权。

先落实版本迁移和业务逻辑，再按[开发流程](../README.md#开发流程)登记 Wire 构造函数、会话路由和菜单目录。菜单种子保存在 `backend/internal/<域>/seed/<下划线名称>.sql`。文件中的 SQL 用于预览，实际安装和旧库补授见 [IAM 初始化](iam.md#初始化数据)。

开发环境 `VITE_GLOB_API_URL` 为 `/` 时，Vite 将完整 `/api` 路径代理到 `http://127.0.0.1:8000`。切换后端时将地址设为目标 origin，避免重复追加或删掉 `/api`。

## 模板与更新策略

后端模板位于 [tpl/create](../tools/lambo/tpl/create)，前端模板位于 [tpl/frontend](../tools/lambo/tpl/frontend)。自定义模板目录保留相同子目录，可只替换部分模板。改完内嵌模板要重装 CLI。

生成器拒绝经过符号链接的目标路径，不提供 `--force`。已有手写修改或自动格式化导致差异时，在隔离副本生成候选文件并逐项合并。仅对未手改的标准模块要求 `create ... --check` 全部一致。已扩展模块按实际契约复验功能，避免覆盖手写逻辑。

## 新建、运行与 Wire

- `lambo new shop --module github.com/example/shop` 从 Lambo 公共仓库克隆并替换 CLI 和后端模块路径。`-r` 可指定其他模板仓库。目标目录必须尚不存在，模板包含前端、`backend/go.mod` 和 `tools/lambo/go.mod`。命令不会安装依赖、重建 Git 历史或启动服务。
- `lambo run` 默认在 `backend/` 发现主程序并监控文件。可用 `lambo run backend/cmd/server -- -conf config/local.yml` 指定入口，另有 `--excludeDir`、`--includeExt`、`--buildFlags`。
- `lambo wire backend/cmd/server/wire` 更新指定目录的装配文件。`lambo wire all` 扫描后端的 Wire 入口，使用固定版本 `v0.7.0`。
