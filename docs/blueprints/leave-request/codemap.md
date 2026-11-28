# 部门申请审批 — Codemap

> 设计态记录经确认的规则；实现态依据实际源码与生成记录回填。
> 只把有源码依据的路径标为实现，未验证路径继续保留其状态。

## 契约引用

- Domain 契约：`docs/contracts/leave-request.json`（v1.0.0，摘要 `75d65f5e5d2e96a03f0ea2ed57afd7e412363cecae313d814a4a0a4d1dfaf0dd`）
- Schema 草稿：`docs/blueprints/leave-request/schema.json`
- 审核记录：`docs/blueprints/leave-request/review.json`
- 冻结快照：`docs/blueprints/leave-request/frozen.json`
- 生成记录：`docs/blueprints/leave-request/generation.json`

## 设计视图

| 业务场景 | 契约规则 | 预期流程 | 状态 |
| --- | --- | --- | --- |
| 员工提交申请 | submit | 草稿变为待审核，写入提交时间，列表与详情同步刷新 | 设计已确认 |
| 主管通过本部门申请 | approve | 待审核变为已通过，写入审核人，待办数减少 | 设计已确认 |
| 撤回后不可再审核 | withdraw | 已撤回为终态，后续审核返回 409 | 设计已确认 |
| 驳回后可重新提交 | reject | 已驳回申请可再次提交进入待审核 | 设计已确认 |
| 禁止自审 | approve | 申请人与审核人相同时返回 403 | 设计已确认 |
| 非法状态拒绝 | submit | 对已通过或已撤回申请提交返回 409 | 设计已确认 |
| 越部门审核拒绝 | approve | 数据范围不覆盖该部门返回 403 | 设计已确认 |
| 重复动作与并发冲突 | approve | 重复提交或版本不匹配返回 409，状态不回退 | 设计已确认 |
| 普通编辑绕过状态 | 字段修改策略 | PUT 请求体包含 status 时返回 400，状态不变 | 设计已确认 |

## 实现导航

| 场景 | 契约引用 | 源码锚点 | 验证证据 | 缺口 |
| --- | --- | --- | --- | --- |
| 员工提交申请 | submit | backend/internal/business/handler/leave_request.go、backend/internal/business/handler/leave_request_menu.go | 契约层单测通过 | 数据库联调、浏览器验收未执行 |
| 主管通过本部门申请 | approve | backend/internal/business/handler/leave_request.go、backend/internal/business/handler/leave_request_menu.go | 契约层单测通过 | 数据库联调、浏览器验收未执行 |
| 撤回后不可再审核 | withdraw | backend/internal/business/handler/leave_request.go、backend/internal/business/handler/leave_request_menu.go | 契约层单测通过 | 数据库联调、浏览器验收未执行 |
| 驳回后可重新提交 | reject | backend/internal/business/handler/leave_request.go、backend/internal/business/handler/leave_request_menu.go | 契约层单测通过 | 数据库联调、浏览器验收未执行 |
| 禁止自审 | approve | backend/internal/business/handler/leave_request.go、backend/internal/business/handler/leave_request_menu.go | service 层动作单测通过（状态/归属/自审/范围/版本冲突） | 真实数据库联调与浏览器验收未执行 |
| 非法状态拒绝 | submit | backend/internal/business/handler/leave_request.go、backend/internal/business/handler/leave_request_menu.go | service 层动作单测通过（状态/归属/自审/范围/版本冲突） | 真实数据库联调与浏览器验收未执行 |
| 越部门审核拒绝 | approve | backend/internal/business/handler/leave_request.go、backend/internal/business/handler/leave_request_menu.go | service 层动作单测通过（状态/归属/自审/范围/版本冲突） | 真实数据库联调与浏览器验收未执行 |
| 重复动作与并发冲突 | approve | backend/internal/business/handler/leave_request.go、backend/internal/business/handler/leave_request_menu.go | service 层动作单测通过（状态/归属/自审/范围/版本冲突） | 真实数据库联调与浏览器验收未执行 |
| 普通编辑绕过状态 | 字段修改策略 | backend/internal/business/handler/leave_request.go、backend/internal/business/handler/leave_request_menu.go | service 层动作单测通过（状态/归属/自审/范围/版本冲突） | 真实数据库联调与浏览器验收未执行 |

## 已生成的源码锚点

- `backend/internal/business/handler/leave_request.go`
- `backend/internal/business/handler/leave_request_menu.go`
- `backend/internal/business/model/leave_request.go`
- `backend/internal/business/model/leave_request_contract.go`
- `backend/internal/business/model/leave_request_enum.go`
- `backend/internal/business/repository/leave_request.go`
- `backend/internal/business/seed/leave_request.sql`
- `backend/internal/business/service/leave_request.go`
- `backend/internal/business/service/leave_request_test.go`
- `frontend/apps/web-ele/src/api/business/leave-request.ts`
- `frontend/apps/web-ele/src/router/routes/modules/business/leave-request.ts`
- `frontend/apps/web-ele/src/views/business/leave-request/data.ts`
- `frontend/apps/web-ele/src/views/business/leave-request/dict.ts`
- `frontend/apps/web-ele/src/views/business/leave-request/form.vue`
- `frontend/apps/web-ele/src/views/business/leave-request/index.vue`

## 动作与状态

- `submit`：Draft/Rejected → Submitted；规则表见 `ActionRules`；源码锚点：流程骨架。
  - 手写实现：service 层统一校验状态、权限、数据范围、归属与版本号，repository 层用条件更新拒绝并发覆盖。
  - 验证范围：成功路径、非法状态、越权、自审、越部门、重复/并发；证据：service 与 handler 单测通过（源码级）。
  - 未验证：真实 PostgreSQL 事务行为与浏览器流转后刷新。
- `withdraw`：Submitted → Withdrawn；规则表见 `ActionRules`；源码锚点：流程骨架。
  - 手写实现：service 层统一校验状态、权限、数据范围、归属与版本号，repository 层用条件更新拒绝并发覆盖。
  - 验证范围：成功路径、非法状态、越权、自审、越部门、重复/并发；证据：service 与 handler 单测通过（源码级）。
  - 未验证：真实 PostgreSQL 事务行为与浏览器流转后刷新。
- `approve`：Submitted → Approved；规则表见 `ActionRules`；源码锚点：流程骨架。
  - 手写实现：service 层统一校验状态、权限、数据范围、归属与版本号，repository 层用条件更新拒绝并发覆盖。
  - 验证范围：成功路径、非法状态、越权、自审、越部门、重复/并发；证据：service 与 handler 单测通过（源码级）。
  - 未验证：真实 PostgreSQL 事务行为与浏览器流转后刷新。
- `reject`：Submitted → Rejected；规则表见 `ActionRules`；源码锚点：流程骨架。
  - 手写实现：service 层统一校验状态、权限、数据范围、归属与版本号，repository 层用条件更新拒绝并发覆盖。
  - 验证范围：成功路径、非法状态、越权、自审、越部门、重复/并发；证据：service 与 handler 单测通过（源码级）。
  - 未验证：真实 PostgreSQL 事务行为与浏览器流转后刷新。

## 能力缺口（草图第 8 节）

- 动作 submit：生成器只产出通用 CRUD，不生成状态校验、权限与条件更新 → 在 service 手写动作方法，后端同时校验当前状态、权限与数据范围
- 动作 withdraw：生成器只产出通用 CRUD，不生成状态校验、权限与条件更新 → 在 service 手写动作方法，后端同时校验当前状态、权限与数据范围
- 动作 approve：生成器只产出通用 CRUD，不生成状态校验、权限与条件更新 → 在 service 手写动作方法，后端同时校验当前状态、权限与数据范围
- 动作 reject：生成器只产出通用 CRUD，不生成状态校验、权限与条件更新 → 在 service 手写动作方法，后端同时校验当前状态、权限与数据范围
- 数据范围 按角色数据范围与部门归属过滤：生成器不生成行级范围过滤 → 在 repository 列表与动作查询中应用后端范围条件
- 初始状态赋值 status：只读字段不进入 Payload，生成器不会在新增时写入默认值 → 在手写创建逻辑中显式写入初始状态，禁止由请求体指定
- 上述缺口已由手写四层实现补齐，见「实现导航」与「动作与状态」；生成器仍只负责起始代码，不自动生成业务动作。

## 生成区与手写区

契约专属产物含 `#region lambo:generated` 标记。重新生成只替换生成区，手写区保留；
无标记且内容不同的文件整批拒绝，避免静默覆盖。`lambo blueprint generate --check` 只比对生成区。

## 验证边界

- 已通过：CLI `go build`/`go vet`/`go test`，后端 `go build`/`go vet`/`go test`，前端 `vue-tsc --noEmit` 与生产构建，契约派生一致性检查与动作单测。
- 已通过（源码级）：状态流转、归属、自审、越部门、并发冲突与普通编辑绕过状态的拒绝行为。
- 未执行：真实 PostgreSQL 迁移与字典种子、登录态浏览器交互、权限拒绝与流转后刷新验收；源码级构建不能替代数据库与浏览器验收。
