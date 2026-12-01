# 分类管理 — Codemap

> 设计态记录经确认的规则；实现态依据实际源码与生成记录回填。
> 只把有源码依据的路径标为实现，未验证路径继续保留其状态。

## 契约引用

- Domain 契约：`docs/contracts/category.json`（v1.0.0，摘要 `ceb075f5f2a6a9225a957c904d2e658e8f2d0e44ab379c6de5b5ee96b7a779b3`）
- Schema 草稿：`docs/blueprints/category/schema.json`
- 审核记录：`docs/blueprints/category/review.json`
- 冻结快照：`docs/blueprints/category/frozen.json`
- 生成记录：`docs/blueprints/category/generation.json`

## 设计视图

| 业务场景 | 契约规则 | 预期流程 | 状态 |
| --- | --- | --- | --- |
| 新增分类成功 | 字段校验 | 必填与长度校验通过，状态默认启用，返回持久化记录 | 设计已确认 |
| 组合查询与回显 | 查询契约 | 名称模糊匹配与状态相等筛选同时生效，列表回显中文状态 | 设计已确认 |
| 非法状态拒绝 | 枚举校验 | 提交契约外的状态值返回 400，不落库 | 设计已确认 |
| 越权写入拒绝 | 权限码 | 缺少 catalog:category:create 返回 403 | 设计已确认 |

## 实现导航

| 场景 | 契约引用 | 源码锚点 | 验证证据 | 缺口 |
| --- | --- | --- | --- | --- |
| 新增分类成功 | 字段校验 | backend/internal/business/handler/category.go、backend/internal/business/model/category.go | 契约层单测通过 | 数据库联调、浏览器验收未执行 |
| 组合查询与回显 | 查询契约 | backend/internal/business/handler/category.go、backend/internal/business/model/category.go | 契约层单测通过 | 数据库联调、浏览器验收未执行 |
| 非法状态拒绝 | 枚举校验 | backend/internal/business/handler/category.go、backend/internal/business/model/category.go | 契约层单测通过 | 数据库联调、浏览器验收未执行 |
| 越权写入拒绝 | 权限码 | backend/internal/business/handler/category.go、backend/internal/business/model/category.go | 契约层单测通过 | 数据库联调、浏览器验收未执行 |

## 已生成的源码锚点

- `backend/internal/business/handler/category.go`
- `backend/internal/business/model/category.go`
- `backend/internal/business/model/category_enum.go`
- `backend/internal/business/repository/category.go`
- `backend/internal/business/seed/category.sql`
- `backend/internal/business/service/category.go`
- `frontend/apps/web-ele/src/api/business/category.ts`
- `frontend/apps/web-ele/src/views/business/category/data.ts`
- `frontend/apps/web-ele/src/views/business/category/dict.ts`

## 动作与状态

不适用（普通 CRUD）。

## 能力缺口（草图第 8 节）

- 字段唯一约束 name：生成器不推导唯一索引 → 在模型与迁移中补唯一索引
- 原冻结版本登记的行级范围缺口已补齐。分类列表、详情、编辑和删除均按当前动作限行，创建时由后端写入本人及所属部门。见 [分类仓储](../../../backend/internal/business/repository/category.go)。

## 生成区与手写区

契约专属产物含 `#region lambo:generated` 标记。重新生成只替换生成区，手写区保留；
无标记且内容不同的文件整批拒绝，避免静默覆盖。`lambo blueprint generate --check` 只比对生成区。

## 验证边界

- 已通过：CLI `go build`/`go vet`/`go test`，后端 `go build`，契约派生与现有产物一致性检查。
- 未执行：真实 PostgreSQL 迁移与字典种子、登录态浏览器交互、权限拒绝与流转后刷新验收。
