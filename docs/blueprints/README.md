# Domain 契约与生成前草图

仓库中的 `category/` 和 `leave-request/` 保留 v1.0.0 审核与冻结时的快照。其中分类曾登记“生成器不生成行级范围过滤”，当前普通 CRUD 的标准归属过滤已落地。新模块按当前生成器重新派生 Schema，旧快照用于核对当时的设计和摘要。详见 [生成器说明](../generator.md)。

本目录是「AI 快速开发脚手架」的设计态产物。业务流程固定为：

```text
需求分析、功能规划、展示形式与验收场景
  → Domain 契约（docs/contracts/<名称>.json，唯一真源）
  → lambo blueprint draft     出草图 + Schema 草稿 + Codemap 设计态（不写业务代码）
  → 用项目技能 diagram-design 根据同版契约与草图绘制开发图，向需求方展示本地 HTML
  → lambo blueprint review    第一次审核，输出阻断项与能力缺口
  → 人工决定要不要生成
  → lambo blueprint freeze    冻结契约，建立可追溯基线
  → lambo blueprint generate --dry-run   预览产物
  → lambo blueprint generate  生成起始代码 + 具名枚举 + 前端字典类型 + 字典数据
  → 手写业务动作、回填 Codemap 实现锚点与验证证据
```

## 目录约定

| 路径 | 作用 | 是否可写 |
| --- | --- | --- |
| `docs/contracts/<名称>.json` | Domain 契约唯一真源，业务语义只在这里维护 | 可写，变更后必须重新 draft/review/freeze |
| `docs/blueprints/<名称>/draft.md` | 人类可读设计草图，含字段、枚举、状态流转、接口、验收场景、能力缺口与生成预览 | 生成物，不手改 |
| `docs/blueprints/<名称>/schema.json` | 生成器可消费的 Schema 投影，引用契约版本与摘要 | 生成物 |
| `docs/blueprints/<名称>/review.json` | 第一次审核的结构化结论（通过/需修订、阻断项、六维覆盖） | 生成物 |
| `docs/blueprints/<名称>/codemap.md` | Codemap 设计态与实现导航，实现锚点待业务接线后回填 | 生成物 + 人工回填 |
| `docs/blueprints/<名称>/frozen.json` | 冻结快照：契约原文、Schema、工具版本、审核结论 | 只读快照 |
| `docs/blueprints/<名称>/generation.json` | 生成记录：输入版本、契约摘要、命令、产物清单 | 生成物 |

## 使用示例

```bash
lambo blueprint draft category
lambo blueprint review category
lambo blueprint freeze category
lambo blueprint generate category --dry-run
lambo blueprint generate category
lambo blueprint status category
```

- `draft` 只写设计文档，不写任何业务代码；重新执行 `draft` 会让旧的审核与冻结结论失效。
- `review` 未通过时不能冻结；`generate` 要求冻结快照、契约摘要一致且无破坏性漂移。
- `--dry-run` 只预览，`--check` 核对契约专属生成区；显式声明组合页时还检查其路由、种子与组件。业务行为由角色和真实数据库验收。

## 契约与生成边界

- 契约包含字段、具名枚举、动作与状态流转、权限、数据范围与验收场景。`type: enum` 的字段引用枚举定义，选项、查询筛选与回显复用同一份成员。
- 已使用的存储值不能改号或删除；`status` 会检测破坏性变更。中文名称、色调与排序变化不改变存储语义，停用成员仍可回显历史值。
- 普通 CRUD 契约复用现有 `lambo create` 模板生成前后端起始代码；含状态动作的契约**不生成**普通 CRUD，只生成具名枚举、字典数据、前端类型与流程领域骨架，避免产出允许任意状态写入的错误代码。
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
