# 分类管理 — 设计草图

> 状态：**草稿** · 契约版本 `1.0.0` · 契约摘要 `ceb075f5f2a6a9225a957c904d2e658e8f2d0e44ab379c6de5b5ee96b7a779b3`
>
> 本文件由 `lambo blueprint draft` 生成，只用于设计检查与生成预览；**未经审核与冻结不会写入业务代码**。
> Domain 契约真源：`docs/contracts/category.json`。修改草图请改契约后重新执行 draft。

## 1. 需求与范围

以分类为最小实体，验证从 Domain 契约到前后端起始代码的工程闭环；动态字典接入由 leave-request 示例覆盖。

- 领域标识：`category`（business）
- 业务说明：普通 CRUD 示例：演示字段契约、具名枚举、静态选项与单次生成的工程闭环。
- 接口路径：`/api/categories`，权限前缀 `catalog:category`，主键类型 `number`

- 数据范围：按角色数据范围过滤列表（归属字段 `created_bydept_id`），由后端执行，不依赖前端隐藏。

## 2. 角色与入口

| 角色 | 入口 | 可执行的动作 |
| --- | --- | --- |
| 业务操作员 | `/api/categories` | 新增、查询、详情、编辑、删除 |
| 审核/管理角色 | 动作接口 | 不适用（普通 CRUD） |
| 系统 | 会话与权限 | 逐请求校验启用状态、角色、权限码与数据范围 |

## 3. Domain 契约：字段

| 字段 | 中文含义 | 类型 | 枚举引用 | 必填 | 查询 | 只读 | 修改策略 | 说明 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `name` | 分类名称 | string | — | 是 | 是 | 否 | editable | 业务展示名称 |
| `status` | 状态 | enum → CategoryStatus | `CategoryStatus` | 是 | 是 | 否 | editable | 启停状态，普通编辑只允许在契约成员内取值 |
| `sort` | 排序 | number | — | 是 | 否 | 否 | editable | 展示顺序 |
| `remark` | 备注 | string | — | 否 | 否 | 否 | editable | 可选补充说明 |

> 只读与动作专属字段不会进入通用可编辑提交体；关键状态只能由动作接口变更。

## 4. Domain 契约：具名枚举

### CategoryStatus（number）

分类启停状态

| 稳定标识 | 存储值 | 中文名称 | 语义色调 | 停用 | 说明 |
| --- | --- | --- | --- | --- | --- |
| `Enabled` | `1` | 启用 | success | 否 | 正常展示与使用 |
| `Disabled` | `0` | 停用 | info | 否 | 不再参与新增可选范围 |



## 5. 动作与状态流转

状态流转**不适用**：本实体为普通 CRUD，无关键状态；不为凑维度虚构状态机。

## 6. 前后端接口与交互

- 列表 `GET /api/categories`：分页、多条件查询、按 ID 倒序；响应 `{ items, total }`。
- 详情 `GET /api/categories/:id`；新增 `POST`；编辑 `PUT`（完整替换）；删除 `DELETE`。
- 权限码：`catalog:category:query/create/update/delete`；按钮权限来自数据库菜单，前端不提供绕过。
- 错误语义：400 参数无效、401 未认证、403 无权限或非法状态、404 记录不存在、409 冲突或并发、413 请求体过大、500 通用失败。
- 提交后刷新：列表、详情；快速切换条件时按请求序号丢弃旧响应。

## 7. 验收场景

| 场景 | 类型 | 关联规则 | 可观察结果 |
| --- | --- | --- | --- |
| 新增分类成功 | success | 字段校验 | 必填与长度校验通过，状态默认启用，返回持久化记录 |
| 组合查询与回显 | success | 查询契约 | 名称模糊匹配与状态相等筛选同时生效，列表回显中文状态 |
| 非法状态拒绝 | failure | 枚举校验 | 提交契约外的状态值返回 400，不落库 |
| 越权写入拒绝 | failure | 权限码 | 缺少 catalog:category:create 返回 403 |

## 8. 能力缺口与手写任务

| 规则 | 原因 | 处理方式 |
| --- | --- | --- |
| 字段唯一约束 name | 生成器不推导唯一索引 | 在模型与迁移中补唯一索引 |
| 数据范围 按角色数据范围过滤列表 | 生成器不生成行级范围过滤 | 在 repository 列表与动作查询中应用后端范围条件 |
> 缺口被显式列出，不静默丢失或降级成普通 CRUD。

## 9. 生成预览（决定是否生成）

执行 `lambo blueprint freeze category` 之前不会写入下列文件：

- `backend/internal/business/model/category.go`
- `backend/internal/business/repository/category.go`
- `backend/internal/business/service/category.go`
- `backend/internal/business/handler/category.go`
- `backend/internal/business/seed/category.sql`
- `backend/internal/business/enum/category_enum.go`
- `frontend/apps/web-ele/src/api/business/category.ts`
- `frontend/apps/web-ele/src/views/business/category/data.ts`

- 计划命令：`lambo blueprint generate category --dry-run` 预览，`lambo blueprint generate category` 生成。
- 生成记录写入 `docs/blueprints/category/generation.json`，可定位输入版本、工具版本与产物。

## 10. 第一次审核清单

审核命令：`lambo blueprint review category`。按 plan.md 12.4 检查需求覆盖、领域一致性、状态流转、前后端闭合、开发评估与演进风险；阻断项关闭后才能冻结。
