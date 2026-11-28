# 字典管理契约

本文件描述 P1「字典管理」的后端接口、数据约束与前端约定，供前后端及运维接入参考。
实现位于 `backend/internal/system/{model,repository,service,handler}/dict.go`，
前端 API 位于 `frontend/apps/web-ele/src/api/business/dict.ts`。

## 数据模型

表名固定：

- `system_dict_type`：字典类型（`code` 全局唯一、`name`、`enabled`、`remark`）。
- `system_dict_item`：字典成员。

字典成员字段：

| 字段 | 含义 | 约束 |
| --- | --- | --- |
| `typeCode` | 所属类型编码 | 必须引用已存在的 `system_dict_type.code` |
| `itemKey` | 成员稳定标识 | 类型内唯一；创建后不可修改 |
| `value` | 存储值 | 类型内唯一；写入业务数据时持久化的就是它 |
| `label` | 显示名称 | 仅用于展示，不参与持久化 |
| `valueType` | 值类型 | `string` / `number` / `boolean`，决定 `value` 的校验规则 |
| `tone` | 语义色调 | 空 / `success` / `warning` / `danger` / `info` |
| `sort` | 排序 | 升序 |
| `enabled` | 启停 | 停用成员仍保留，用于历史值回显 |
| `remark` | 备注 | 可选 |

数据库唯一索引：

- `uk_dict_item_key`：`(type_code, item_key)`
- `uk_dict_item_value`：`(type_code, value)`

## 关键约束：值不可静默丢失

1. **成员稳定标识与存储值在类型内唯一**：新增/编辑时先做纯逻辑校验
   （`ValidateDictItemUniqueness`），并由数据库唯一索引兜底，冲突返回明确错误。
2. **已启用的存储值不允许直接改号或删除**：`CheckDictItemMutation` /
   `CheckDictItemDeletion` 会拦截，返回 `ErrDictItemProtected`（HTTP 409），
   错误信息明确提示「先停用该成员，再新增新值完成迁移」。
   - 稳定标识 `itemKey` 任何时候都不可修改。
   - 已启用成员的 `typeCode` 也不可变更。
   - 停用后允许调整存储值，但更推荐「停用旧值 + 新增新值」，让旧值继续承担历史回显。
3. **未知历史值可诊断**：`ResolveDictValues` 对输入值逐一处理，三种结果都保留原始 `value`：
   - 命中启用成员：`status=active`，`label` 为显示名。
   - 命中停用成员：`status=disabled`，`label` 追加中文「（已停用）」。
   - 完全找不到：`status=unknown`，`label` 为「原值（未知）」。

绝不因为字典项被停用或删除而把历史值显示成空。

## 语义色调与 UI 解耦

`tone` 只保存语义标识（`success` / `warning` / `danger` / `info`），
**不保存任何 UI 库 CSS 类名**（如 `el-tag--success`、`text-red-500` 会被校验拒绝）。
后端不引用、不感知 Element Plus；前端自行把语义标识映射到具体组件外观。

## 接口

所有接口均需会话 + 对应权限码，响应统一 `{ code, message, data }`，`code=0` 表示成功。
分页风格为 `{ items, total }`，`page` 从 1 开始，`pageSize` 最大 100。

### 字典类型（`/api/system/dict/types`）

| 方法 | 路径 | 权限码 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/system/dict/types` | `system:dict:query` | 多条件分页查询：`code` / `name` / `enabled` |
| GET | `/api/system/dict/types/:id` | `system:dict:query` | 详情 |
| POST | `/api/system/dict/types` | `system:dict:create` | 新增 |
| PUT | `/api/system/dict/types/:id` | `system:dict:update` | 编辑（`code` 不可变） |
| DELETE | `/api/system/dict/types/:id` | `system:dict:delete` | 删除；仍有成员时拒绝 |

### 字典项（`/api/system/dict/items`）

| 方法 | 路径 | 权限码 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/system/dict/items` | `system:dict:query` | 多条件分页：`typeCode` / `keyword` / `valueType` / `enabled`，按 `sort` 升序 |
| GET | `/api/system/dict/items/:id` | `system:dict:query` | 详情 |
| POST | `/api/system/dict/items` | `system:dict:create` | 新增 |
| PUT | `/api/system/dict/items/:id` | `system:dict:update` | 编辑（受保护约束见上） |
| DELETE | `/api/system/dict/items/:id` | `system:dict:delete` | 删除（已启用拒绝） |

### 批量选项与历史值回显

| 方法 | 路径 | 权限码 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/system/dict/options?codes=a,b,c` | `system:dict:query` | 一个接口批量取多个类型；返回 `{ types: { [code]: DictOption[] } }`，包含停用项（`enabled` 标识），未找到的类型返回空数组 |
| POST | `/api/system/dict/resolve` | `system:dict:query` | 请求 `{ typeCode, values }`，返回 `ResolvedDictValue[]`（保留原值 + 中文标注） |

`DictOption`：`{ itemKey, value, label, valueType, tone, sort, enabled }`。
批量上限 20 个类型编码，`codes` 为空返回空 `types`。

## 前端约定

- **所有字典下拉选项通过 `GET /api/system/dict/options` 批量读取，禁止写死静态选项**。
  封装：`loadDictSelectOptions(codes)` 一次取多个类型；`dictOptionsApi(code)` 供
  `ApiSelect` 直接消费（内置加载与空态处理）。
- 下拉只取 `enabled=true` 的选项；停用项不出现在可选列表中，但仍用于回显。
- 历史数据回显调用 `resolve` 接口，展示带「已停用/未知」标注的 `label`，
  原值始终保留，不显示为「—」。
- 表单加载选项失败时显示错误提示并禁用提交；选项为空时显示告警提示，
  不静默使用空下拉。相关系统字典种子见
  `backend/internal/system/repository/seed/dict_seed.sql`，契约派生的字典见
  `backend/internal/business/seed/*_dict.sql`。两者都由 `lambo db init` 一并安装
  （只跑 `lambo db seed <模块>` 不会装字典，页面下拉会是空的）。
- 页面按钮使用 `v-access:code` 按权限码隐藏。

## 错误码

| 情况 | HTTP | `code` |
| --- | --- | --- |
| 参数无效 / 白名单外的 JSON 字段 / 类型校验失败 | 400 | 1 |
| 请求体超过 1MiB | 413 | 1 |
| 记录不存在 | 404 | 1 |
| 已启用成员改号/删除、稳定标识变更（受保护） | 409 | 1 |
| 无权限 | 403 | 1 |

## 系统字典种子

`dict_seed.sql` 提供以下元字典，供四个 P1 页面的下拉使用（幂等 `ON CONFLICT DO NOTHING`）：

- `sys.dict.value_type`、`sys.dict.tone`
- `sys.config.kind`、`sys.config.value_type`
- `sys.audit.category`、`sys.audit.result`
- `sys.common.enabled`

种子是否执行由主 agent 装配层决定；未执行时前端表单会显示「选项为空」告警。
