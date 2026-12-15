# Domain 契约与生成前草图

仓库中的 `category/` 和 `leave-request/` 保留 v1.0.0 审核与冻结时的快照。其中分类曾登记“生成器不生成行级范围过滤”，当前普通 CRUD 的标准归属过滤已落地。新模块按当前生成器重新派生 Schema，旧快照用于核对当时的设计和摘要。详见 [生成器说明](../generator.md)。

本目录是「AI 快速开发脚手架」的设计态产物。业务流程固定为：

```text
需求分析、功能规划、展示形式与验收场景
  → Domain 契约（docs/contracts/<名称>.json，唯一真源）
  → lambo blueprint draft     出草图、Schema 草稿、Codemap 设计态与本地 HTML
  → 用项目技能 diagram-design 根据同版契约与草图绘制开发图，向需求方展示本地 HTML
  → lambo blueprint review    第一次审核，输出阻断项与能力缺口
  → 人工决定要不要生成
  → lambo blueprint freeze    冻结契约，建立可追溯基线
  → lambo blueprint generate --dry-run   预览产物
  → lambo blueprint generate  生成起始代码 + 具名枚举 + 前端字典类型 + 字典数据
  → 手写业务动作、迁移旧数据、回填 Codemap 与实测证据
  → lambo blueprint publish <名称> --evidence <验收.json> 记录已发布基线
```

## 目录约定

| 路径 | 作用 | 是否可写 |
| --- | --- | --- |
| `docs/contracts/<名称>.json` | Domain 契约唯一真源，业务语义只在这里维护 | 可写，变更后必须重新 draft/review/freeze |
| `docs/blueprints/<名称>/draft.md` | 人类可读设计草图，含字段、枚举、状态流转、接口、验收场景、能力缺口与生成预览 | 生成物，不手改 |
| `tools/lambo/.artifacts/<名称>/draft.html` | 离线审阅页面，展示同版契约、主体权限、可展开流转、可筛选字段、冗余与升级方案 | 由 `draft` 或 `preview` 刷新 |
| `docs/blueprints/<名称>/schema.json` | 蓝图内部投影，带契约版本和摘要。由 `blueprint generate` 使用，不能直接传给 `create --schema` 或 Studio | 生成物 |
| `docs/blueprints/<名称>/review.json` | 第一次审核的结构化结论（通过/需修订、阻断项、六维覆盖） | 生成物 |
| `docs/blueprints/<名称>/codemap.md` | Codemap 设计态与实现导航，实现锚点待业务接线后回填 | 生成物 + 人工回填 |
| `docs/blueprints/<名称>/frozen.json` | 候选快照：契约原文、Schema、工具版本、审核结论 | 只读快照 |
| `docs/blueprints/<名称>/generation.json` | 生成记录：输入版本、契约摘要、命令、产物清单 | 生成物 |
| `docs/blueprints/<名称>/released.json` | 上次发布的完整契约及验收证据，后续起草以此比较 | 由 `publish` 更新，建议随实现保存到 Git |

## 使用示例

查看已有分类示例时，使用 `lambo blueprint preview category --open` 和 `lambo blueprint status category` 即可。以下是修改契约并进入新一轮审核时的命令，重新起草会使旧审核和冻结失效。

```bash
lambo blueprint draft category --open
# 根据该版契约和草图展示开发图，解决影响权限、交互和数据的分歧
lambo blueprint review category
lambo blueprint freeze category
lambo blueprint generate category --dry-run
lambo blueprint generate category
lambo blueprint status category
```

- `draft` 只写设计文档。契约中的 `actions` 或 `transactionRules` 只要有一项非空，生成时就会跳过普通 CRUD，改为输出契约产物与流程骨架。声明了组合页时还会处理对应路由与菜单种子。业务动作、事务与数据范围需手写并实测。
- 已冻结或只需查看时用 `lambo blueprint preview category --open`。它从当前契约和发布基线生成 HTML，只写本地展示文件。macOS 和有桌面的 Linux 支持 `--open`，也可以直接打开命令打印的路径。
- `review` 未通过时不能冻结；`generate` 要求冻结快照、契约摘要一致且无破坏性漂移。
- `--dry-run` 只预览，`--check` 核对契约专属生成区；显式声明组合页时还检查其路由、种子与组件。业务行为由角色和真实数据库验收。

## 起草规范

1. 先填 `design.subjects`。按主要业务主体 `primary`、执行角色 `actor`、关联主体 `related` 记录名称、标识与职责。角色授权继续写入 `accessRules`，每项分别关联允许和拒绝场景。
2. 填 `design.flows`。至少写主流程 `main` 和拒绝或失败 `denied`。存在条件分支时写 `branch`，需要撤回、补偿或回退时写 `recovery`。每条注明执行主体、页面或接口入口、步骤及可观察结果。状态和事务规则仍写入 `workflow`、`actions`、`transactionRules`。
3. 草稿列出 `id`、`createdAt`、`updatedAt`，声明归属时也列出创建人和部门。声明 `design` 后，Schema 在 `baseFields` 提供同一组字段说明。普通 CRUD 由模板持久化这些字段。业务时间、领域状态和版本字段按场景声明，写清赋值方、空值与保留规则。每个业务字段用 `description` 记录含义、来源或写入规则，生成的 Go 字段注释会携带说明。
4. 在 `design.redundancy` 记录有保留价值的历史快照或查询冗余，写清字段、权威来源、保留原因和同步规则。没有冗余用空数组表示。草稿会列出待补内容。已有未声明 `design` 的契约可继续使用，破坏性升级需要补齐设计和过渡方案。

## 已发布模块升级

在编辑已有模块之前，用对应的冻结快照和实测证据运行 `publish` 登记上线基线。此命令写本地发布记录。进入新一轮后，`draft`、`review` 和 `freeze` 处理候选契约，`status` 仍展示与已发布版本的差异。

- 变更比较覆盖字段与约束、枚举存储值、接口与页面、角色授权、数据范围和状态流转。破坏性变更需升级版本号，并在 `evolution` 记录 `from`（已发布摘要）、`data`、`callers`、`roles`、`upgrade` 和 `rollback`。业务方按方案实现迁移与回退。
- 预览标出已有文件的冲突。在隔离副本生成候选 CRUD，审阅后合并进已有模块。契约产物的生成标记保护手写区。合并后核对生成区、构建与实际行为。
- `publish --evidence` 核对生成产物、证据的模块、起始摘要、候选版本、候选摘要和工具版本。有破坏性变更时，还需通过的升级和回退结果。证据记录源码版本与重放入口，场景名取自契约。示例：

```json
{
  "module": "category",
  "version": "2.0.0",
  "from": "<已发布契约摘要，首次登记时为空>",
  "contractHash": "<候选冻结契约摘要>",
  "toolVersion": "lambo-blueprint/2",
  "source": "<本次测试使用的源码版本>",
  "runner": "<可重复执行的验收入口>",
  "scenarios": [{"name": "<契约场景名>", "result": "pass", "actual": "<实测结果>"}],
  "upgrade": {"name": "旧数据升级", "result": "pass", "actual": "<历史数据和授权实测结果>"},
  "rollback": {"name": "回退", "result": "pass", "actual": "<回退后实测结果>"}
}
```

分类升降级的复验入口和 SQL 在 [category-evolution](../../tools/lambo/examples/category-evolution/)。复验使用专用 PostgreSQL 库和独立 schema，从 v1 初始化开始，记录生成冲突、旧数据回填、权限、回退和重复执行结果。

## 契约与生成边界

- 契约包含字段、具名枚举、动作与状态流转、权限、数据范围与验收场景。`type: enum` 的字段引用枚举定义，选项、查询筛选与回显复用同一份成员。
- 已使用的存储值优先维持稳定。改号或删除会触发破坏性升级审核。中文名称、色调与排序变化不改变存储语义，停用成员仍可回显历史值。
- 普通 CRUD 契约复用 `lambo create` 模板生成前后端起始代码。声明状态动作或事务规则的契约走流程骨架，状态必须通过专用动作写入。组合页面按上面的使用示例单独核对路由和菜单。
- 生成结果是起始代码。动作的状态/权限/数据范围校验、事务条件更新、并发冲突、提交后刷新等仍是手写任务，已列入草图第 8 节与 Codemap 缺口。
- 字典数据写入 `backend/internal/<domain>/seed/<名称>_dict.sql`，表名与列名以后端字典模型为准，需通过数据库种子入口执行。

## 当前样例

| 契约 | 用途 | 状态 |
| --- | --- | --- |
| `docs/contracts/category.json` | 普通 CRUD + 具名枚举，验证契约派生与现有生成产物一致 | 已冻结；`--check` 全部一致 |
| `docs/contracts/leave-request.json` | 部门申请审批，覆盖提交/撤回/通过/驳回、自审拒绝、越部门、并发冲突 | 已冻结；手写四层、前端页面与动作单测已落地，Codemap 自动回填 |

`blueprint generate` 会检测流程契约的手写四层与单测是否齐全：齐全时自动把 Codemap 的「待手写实现」替换为真实源码锚点与单测证据，CLI 结束提示也同步更新；未齐全时保留缺口状态，避免后续 AI 误判业务已闭环。契约专属产物带生成区标记，重新生成不会覆盖手写业务动作与页面。

> 证据等级：CLI `go build`/`go vet`/`go test`、后端 `go build`/`go vet`/`go test`/`-race`、前端 `vue-tsc --noEmit` 与生产构建、`--check` 一致性、动作场景单测均通过（源码级）。**真实 PostgreSQL 16 上已联调**：版本化迁移（19 表 / 66 索引）、bootstrap、菜单与字典种子、登录态 401/403、四档数据范围、提交/审核/自审拒绝/并发冲突与流转后统计刷新。仍未经浏览器 UI 与生产部署验收。

权限矩阵、组合页面与跨记录事务的契约字段见 [生成器说明](../generator.md)。
