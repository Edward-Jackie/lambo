# 部门申请审批 — 设计草图

> 状态：**草稿** · 契约版本 `1.0.0` · 契约摘要 `75d65f5e5d2e96a03f0ea2ed57afd7e412363cecae313d814a4a0a4d1dfaf0dd`
>
> 本文件由 `lambo blueprint draft` 生成，只用于设计检查与生成预览；**未经审核与冻结不会写入业务代码**。
> Domain 契约真源：`docs/contracts/leave-request.json`。修改草图请改契约后重新执行 draft。

## 1. 需求与范围

验证 AI 开发规范第 12 节从需求、业务蓝图、Domain 契约、Schema 草稿、第一次审核、冻结生成到最小业务闭环的完整路径。员工只能操作本人申请；主管只能审核本部门及以下的待审申请；禁止自审；重复动作与并发冲突由后端条件更新拒绝。

- 领域标识：`leave-request`（business）
- 业务说明：流程示例：员工提交申请、主管审核，覆盖状态流转、数据归属、并发冲突与自审拒绝。
- 接口路径：`/api/leave-requests`，权限前缀 `leave:request`，主键类型 `number`

- 数据范围：按角色数据范围与部门归属过滤（归属字段 `applicant_iddept_id`），由后端执行，不依赖前端隐藏。

## 2. 角色与入口

| 角色 | 入口 | 可执行的动作 |
| --- | --- | --- |
| 业务操作员 | `/api/leave-requests` | 新增、查询、详情、编辑、删除、提交、撤回、通过、驳回 |
| 审核/管理角色 | 动作接口 | 提交（submit）、撤回（withdraw）、通过（approve）、驳回（reject）、 |
| 系统 | 会话与权限 | 逐请求校验启用状态、角色、权限码与数据范围 |

## 3. Domain 契约：字段

| 字段 | 中文含义 | 类型 | 枚举引用 | 必填 | 查询 | 只读 | 修改策略 | 说明 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `title` | 申请标题 | string | — | 是 | 是 | 否 | editable | 本次申请的简要说明 |
| `days` | 申请天数 | number | — | 是 | 否 | 否 | editable | 需大于 0 |
| `reason` | 申请事由 | string | — | 否 | 否 | 否 | editable | 可选补充说明 |
| `status` | 状态 | enum → LeaveRequestStatus | `LeaveRequestStatus` | 是 | 是 | 是 | action | 只能由动作接口变更，普通编辑不可指定 |
| `applicantId` | 申请人 | number | — | 是 | 否 | 是 | backend | 由后端从会话写入，不进入提交体 |
| `deptId` | 所属部门 | number | — | 是 | 否 | 是 | backend | 由后端按数据范围写入 |
| `approverId` | 审核人 | number | — | 否 | 否 | 是 | action | 审核动作执行时由后端写入 |
| `version` | 版本号 | number | — | 是 | 否 | 是 | backend | 乐观锁条件更新，防止并发覆盖 |

> 只读与动作专属字段不会进入通用可编辑提交体；关键状态只能由动作接口变更。

## 4. Domain 契约：具名枚举

### LeaveRequestStatus（string）

申请单状态

| 稳定标识 | 存储值 | 中文名称 | 语义色调 | 停用 | 说明 |
| --- | --- | --- | --- | --- | --- |
| `Draft` | `draft` | 草稿 | info | 否 | 员工可编辑或提交 |
| `Submitted` | `submitted` | 待审核 | warning | 否 | 等待主管处理 |
| `Approved` | `approved` | 已通过 | success | 否 | 流程终止 |
| `Rejected` | `rejected` | 已驳回 | danger | 否 | 流程终止，可重新编辑后提交 |
| `Withdrawn` | `withdrawn` | 已撤回 | info | 否 | 员工主动撤回 |



## 5. 动作与状态流转

| 动作 | 中文 | 源状态 | 目标状态 | 权限码 | 数据范围 | 前置条件 | 幂等/事务 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `submit` | 提交 | `Draft` `Rejected` | `Submitted` | `leave:request:submit` | owner | 仅申请人本人可提交，标题与天数已校验，状态为草稿或已驳回 | 幂等/事务 |
| `withdraw` | 撤回 | `Submitted` | `Withdrawn` | `leave:request:withdraw` | owner | 仅申请人本人可撤回待审申请 | 幂等/事务 |
| `approve` | 通过 | `Submitted` | `Approved` | `leave:request:approve` | deptAndChild | 主管角色、数据范围覆盖本部门及以下、禁止自审 | 幂等/事务 |
| `reject` | 驳回 | `Submitted` | `Rejected` | `leave:request:reject` | deptAndChild | 主管角色、数据范围覆盖本部门及以下、禁止自审、需填写驳回意见 | 幂等/事务 |

**失败结果**：提交 — 状态不符返回 409，非本人返回 403；撤回 — 已终态或非本人返回 409/403；通过 — 自审、越部门、重复审核或并发冲突返回 403/409；驳回 — 自审、越部门、重复审核或并发冲突返回 403/409；重复操作、并发冲突与越权由后端动作统一拒绝，前端条件仅用于交互提示。



## 6. 前后端接口与交互

- 列表 `GET /api/leave-requests`：分页、多条件查询、按 ID 倒序；响应 `{ items, total }`。
- 详情 `GET /api/leave-requests/:id`；新增 `POST`；编辑 `PUT`（完整替换）；删除 `DELETE`。
- 动作接口：`POST /api/leave-requests/:id/submit`、`POST /api/leave-requests/:id/withdraw`、`POST /api/leave-requests/:id/approve`、`POST /api/leave-requests/:id/reject`、后端同时校验当前状态、权限码与数据范围。
- 权限码：`leave:request:query/create/update/delete`、`leave:request:submit`、`leave:request:withdraw`、`leave:request:approve`、`leave:request:reject`；按钮权限来自数据库菜单，前端不提供绕过。
- 错误语义：400 参数无效、401 未认证、403 无权限或非法状态、404 记录不存在、409 冲突或并发、413 请求体过大、500 通用失败。
- 提交后刷新：列表、详情、待办统计与可执行按钮；快速切换条件时按请求序号丢弃旧响应。

## 7. 验收场景

| 场景 | 类型 | 关联规则 | 可观察结果 |
| --- | --- | --- | --- |
| 员工提交申请 | success | submit | 草稿变为待审核，写入提交时间，列表与详情同步刷新 |
| 主管通过本部门申请 | success | approve | 待审核变为已通过，写入审核人，待办数减少 |
| 撤回后不可再审核 | success | withdraw | 已撤回为终态，后续审核返回 409 |
| 驳回后可重新提交 | success | reject | 已驳回申请可再次提交进入待审核 |
| 禁止自审 | failure | approve | 申请人与审核人相同时返回 403 |
| 非法状态拒绝 | failure | submit | 对已通过或已撤回申请提交返回 409 |
| 越部门审核拒绝 | failure | approve | 数据范围不覆盖该部门返回 403 |
| 重复动作与并发冲突 | failure | approve | 重复提交或版本不匹配返回 409，状态不回退 |
| 普通编辑绕过状态 | failure | 字段修改策略 | PUT 请求体包含 status 时返回 400，状态不变 |

## 8. 能力缺口与手写任务

| 规则 | 原因 | 处理方式 |
| --- | --- | --- |
| 动作 submit | 生成器只产出通用 CRUD，不生成状态校验、权限与条件更新 | 在 service 手写动作方法，后端同时校验当前状态、权限与数据范围 |
| 动作 withdraw | 生成器只产出通用 CRUD，不生成状态校验、权限与条件更新 | 在 service 手写动作方法，后端同时校验当前状态、权限与数据范围 |
| 动作 approve | 生成器只产出通用 CRUD，不生成状态校验、权限与条件更新 | 在 service 手写动作方法，后端同时校验当前状态、权限与数据范围 |
| 动作 reject | 生成器只产出通用 CRUD，不生成状态校验、权限与条件更新 | 在 service 手写动作方法，后端同时校验当前状态、权限与数据范围 |
| 数据范围 按角色数据范围与部门归属过滤 | 生成器不生成行级范围过滤 | 在 repository 列表与动作查询中应用后端范围条件 |
| 初始状态赋值 status | 只读字段不进入 Payload，生成器不会在新增时写入默认值 | 在手写创建逻辑中显式写入初始状态，禁止由请求体指定 |
> 缺口被显式列出，不静默丢失或降级成普通 CRUD。

## 9. 生成预览（决定是否生成）

执行 `lambo blueprint freeze leave-request` 之前不会写入下列文件：

- `backend/internal/business/model/leave_request.go`
- `backend/internal/business/repository/leave_request.go`
- `backend/internal/business/service/leave_request.go`
- `backend/internal/business/handler/leave_request.go`
- `backend/internal/business/seed/leave_request.sql`
- `backend/internal/business/enum/leave_request_enum.go`
- `frontend/apps/web-ele/src/api/business/leave-request.ts`
- `frontend/apps/web-ele/src/views/business/leave-request/data.ts`

- 计划命令：`lambo blueprint generate leave-request --dry-run` 预览，`lambo blueprint generate leave-request` 生成。
- 生成记录写入 `docs/blueprints/leave-request/generation.json`，可定位输入版本、工具版本与产物。

## 10. 第一次审核清单

审核命令：`lambo blueprint review leave-request`。按 plan.md 12.4 检查需求覆盖、领域一致性、状态流转、前后端闭合、开发评估与演进风险；阻断项关闭后才能冻结。
