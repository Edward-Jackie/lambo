# 用户、角色与菜单权限契约

## 模型与关系

用户沿用 `lambo_accounts`，保留密码摘要和会话；`SystemUser` 为管理接口的安全投影。角色和菜单分别维护启停，用户通过 `AccountRole` 关联多个角色，角色通过 `RoleMenu` 关联可执行的目录、页面和按钮，通过 `RoleDelegableMenu` 单独关联可委派的权限。多角色权限取并集；菜单及其祖先必须启用，按钮依附页面，页面组件限制在已注册的业务组件内。数据库保存授权分配，接口权限码常量仅定义资源所需权限。

## 动作与不变式

- 用户：分页筛选、新增、详情、编辑、启停、删除、分配角色、重置密码。新密码至少 8 个字符，允许纯数字。密码不回显，普通编辑不能修改密码。初始化与改密入口见[初始账号与密码](guide.md#初始账号与密码)。
- 登录账号 `username` 和姓名 `realName` 均必填，去除首尾空白后各自全局唯一，停用用户也参与查重。登录账号须匹配 `^[A-Za-z][A-Za-z0-9_-]{0,63}$`。新增、编辑、个人中心改名和初始化共用 IAM 写锁和查重规则，更新时排除当前用户。数据库分别对 `username` 和 `real_name` 建唯一索引。
- 登录账号为空或格式错误返回 HTTP 400，登录账号或姓名重复返回 HTTP 409。`data.field` 指向 `username` 或 `realName`，两个字段都重复时优先提示登录账号。个人资料改名冲突时不会写入同次提交的邮箱、简介或头像。页面操作见[新增和编辑用户](guide.md#新增和编辑用户)。
- 角色支持分页筛选、增删改查、启停及菜单权限树授权。分配只能引用已存在记录，拒绝重复编码。删除前须解除成员关联。删除角色的事务同步清理执行、委派和自定义部门关联。删除部门时仅清理该部门指向已不存在角色的历史关联，仍有角色引用时返回 409，停用角色也算引用。
- 菜单：树形展示、筛选、增删改查、启停及排序；拒绝循环、非法父类型、路由冲突和未知组件/接口权限码。删除有子节点或已授权的菜单前须解除关联。
- 写操作在事务中串行校验，防止并发删除最后一个有效管理账号。必须保留至少一个拥有完整用户、角色、菜单管理权限且可访问管理页面的启用账号。
- 角色管理页分别配置执行业务的菜单和可委派权限。接口字段 `menuIds` 表示执行权，`delegableMenuIds` 表示额外的委派权。新增时后者默认为空，更新时省略会保留原配置，传空数组会清除。
- 角色列表的状态开关调用 `PATCH /api/system/roles/:id/status`，请求体只包含布尔字段 `enabled`。该操作沿用 `system:role:update` 权限，与授权编辑各自写入所负责的字段。
- 初始角色中只有 `admin` 可授权。运行时校验当前动作的权限码和范围。自定义管理员须具备对应的用户或角色管理动作，并覆盖接收账号和拟授业务范围。可分配权限来自自己的执行权和显式委派权。委派权不会进入个人执行业务的权限码，向他人再授委派资格须有对应执行权。
- `GET /api/system/options` 的 `controlledAccountIds` 包含本人和由本人直接或间接设置密码的受控账号。向这些账号授权只能使用自己的执行权。新增或重置密码时记录设置者及其管理来源。本人改密撤销旧会话，保留转授权限制。密码相同、原管理方再次重置或双方有共同管理来源时保留原关系。只有与原关系独立且有权重置的管理员换成不同密码，才会替换目标账号的管理来源。该账号对其他账号的管理关系保留。外部渠道的口令持有人无法从这些记录追溯。
- 角色授权、成员关系或菜单权限变化后撤销受影响会话；重新登录加载新的菜单和按钮。账号停用、删除及密码重置撤销该账号全部会话。
- 旧单角色字段仅用于一次性兼容迁移；迁移后以关系表为准，不因启动而重新授予已撤销权限。

### 编辑冲突

版本 7 为 `lambo_accounts` 和 `system_role` 增加初始值为 1 的 `version`。用户管理与个人资料共用账号版本。角色编辑、状态实际变化、数据范围设置或重置均递增角色版本。重复提交相同启停状态不递增。

| 写入口 | 版本来源 | 过期后的处理 |
| --- | --- | --- |
| `PUT /api/system/users/:id`、`PUT /api/system/roles/:id` | 详情响应中的 `version` | 保留输入，核对后重新打开编辑 |
| `PUT /api/user/profile` | `GET /api/user/info` 的 `version` | 核对输入后点击「重新加载」 |

完整编辑请求回传正整数版本。用户和角色管理兼容未传版本的旧客户端，仅在数据库版本仍为 1 时接受。个人资料必须显式传版本。事务内以 ID 和版本为更新条件，冲突返回 HTTP 409、`data.field=version`，不改关联。不要刷新版本号后自动重试旧请求。

## 生成与扩展

默认左侧导航有三组。**业务管理**包含分类和部门申请审批，**系统管理**包含用户、角色、菜单、部门、岗位和数据范围，**系统工具**包含字典、参数、日志和文件。登录后 `/api/menu/all` 返回当前账号可访问的目录和叶子页面。按钮只参与操作授权，空目录从侧栏隐藏。目录地址跳转到当前角色可见的第一个页面，深层目录共用外层布局。

菜单管理的树表支持从当前行新增下级、展开/折叠和带祖先的筛选。角色编辑抽屉用两棵树分别维护执行与委派。修改后重新打开角色详情，可分别核对两组授权。交互参考 Vben 的官方实现。[菜单管理](https://github.com/vbenjs/vue-vben-admin/blob/main/playground/src/views/system/menu/list.vue) · [角色管理](https://github.com/vbenjs/vue-vben-admin/blob/main/playground/src/views/system/role/list.vue)

输入为 `tools/lambo/examples/system-{user,role,menu}.json`。依次执行 `lambo create all <名称> --schema <文件>`，得到三个模块共 30 个前后端基线文件（每模块后端 4 + 前端 5 + 菜单脚本 1）。基础字段、校验、列表、详情、表单及 HTTP 契约复用生成结果；多对多关系、授权树、密码动作、树形菜单和鉴权在基线上扩展。初始产物副本保存于本地 `.artifacts/iam/generated/`，业务扩展后再次生成应报告差异，不覆盖修改。

## 初始化数据

完整入口是 `lambo db init`。它先执行版本迁移，再用单独的事务初始化账号、IAM、字典与菜单。种子安装失败时，该事务回滚，已经成功的版本迁移保留。修复后先核对版本记录，再重试初始化。

首次初始化时，[InitializeIAM](../backend/internal/system/repository/iam_seed.go) 读取[角色与菜单骨架](../backend/internal/system/repository/seed/iam.sql)，按已注册的页面权限前缀派生按钮，将执行权限写入 `lambo_role_menus`，并用 `rbac-v1` 标记完成。内置 `admin` 角色获得初始目录、页面和按钮。`reader` 默认可从业务管理进入分类页查询。管理员也要经过实际授权检查，不能凭角色名跳过鉴权。

已初始化的旧库使用 `rbac-sequences-v2` 记录一次性序列升级。升级仅前移落后的角色、菜单序列，保留原 ID 和授权。版本 6 将姓名普通索引替换为唯一索引。创建唯一索引前分别核对登录账号和姓名，发现重复时保留原数据，按[升级前核对姓名](../deploy/README.md#升级前核对姓名)处理后重试。

`sidebar-directories-v1` 将仍在根级且路径、权限码与内置定义一致的页面移入新目录，只为原有页面角色补齐所需目录权限。页面和按钮沿用原 ID。管理员调整过父目录、停用或删除的页面保留原决定，重复初始化保留后续的人工移动和排序。旧库接近 1000 项上限且空间不足时，升级会记录提示，保留原导航。腾出新目录所需空间后，重新初始化即可完成升级。

### 新模块和已有库

`lambo db init` 扫描 `backend/internal/system/seed/` 和 `backend/internal/business/seed/`。两域的菜单文件不能同名。`*_dict.sql` 按字典处理，模块名避免以 `-dict` 或 `_dict` 结尾。普通模块走自己的种子与 Wire 注册。只有改动内置 IAM 骨架时，才需要同步核对 `iam.sql`、`PermissionCatalog` 和骨架测试。

| 操作 | 实际效果 |
| --- | --- |
| `lambo db seed category --dry-run` | 打印种子原文，无法据此判断 Wire、菜单冲突或数据库授权 |
| `lambo db seed category` | 已完成 IAM 初始化后，单独处理分类菜单，不创建业务表、不安装字典 |
| `lambo db init` | 应用版本迁移，初始化账号和 IAM，再统一安装全部种子 |
| 执行 [PostgreSQL 汇总 SQL](sql/postgresql/init.sql) | 写表结构、版本登记、基础角色和菜单骨架、字典。仍需 `lambo db init` 补齐账号、侧栏、按钮与角色授权 |

[第三版菜单种子](../tools/lambo/tpl/create/menu.sql.tpl)的前两行提供格式和模块定义，后面的 SQL 用于预览，直接执行会主动报错。后端通过 [Wire 权限目录](../backend/cmd/server/wire/providers.go) 查找页面及实际动作，再由 [ApplyMenuSeed](../backend/internal/system/repository/menu_seed.go) 校验父目录、路由、组件、权限和菜单数量。新装普通生成模块的查询权限对应一个页面，新增、编辑、删除、导入、导出对应五个按钮，默认授予启用的 `admin` 角色。授权变化后受影响用户重新登录。

旧库中已注册的普通页面可通过 `menu-xlsx-v1` 标记的一次性升级补建缺少的导入、导出按钮。仅当启用的 `admin` 仍持有该页面时，才为它授予新建的按钮。已有按钮的撤权不恢复，已删除的页面不重建。声明了自定义 `path` 的组合页不走此补授分支，需要按实际页面单独核查和迁移。

重跑保留已安装模块的菜单与授权，包含已删除的初始系统菜单和分类菜单。路径或权限冲突会返回错误，修正冲突后可重试。旧库缺少足够安装历史时，核对模块从未安装后才使用 `--new`。已识别的安装记录仍优先，`--new` 不会覆盖它。

### 核对角色授权

以分类为例，以下只读查询列出每个权限绑定的角色。新库预期有六个不同权限码，`admin` 持有全部六项，`reader` 仅持有 `catalog:category:query`。已有库按角色矩阵判断，不能以新库默认值覆盖人工调整。

```sql
SELECT m.kind, m.name, m.permission, m.enabled AS menu_enabled,
       r.code AS role_code, r.enabled AS role_enabled
FROM system_menu m
LEFT JOIN lambo_role_menus rm ON rm.menu_id = m.id
LEFT JOIN system_role r ON r.id = rm.role_id
WHERE m.permission LIKE 'catalog:category:%'
ORDER BY m.permission, r.code;
```

上表只看角色直接拥有的执行权。继续核对账号绑定、祖先菜单是否启用及角色数据范围。重新登录后比对 `GET /api/menu/all` 和 `GET /api/auth/codes`，再用同一身份直接调用受限接口。委派权单独记录在 `lambo_role_delegable_menus`，不会自动变成该人的操作权限。

## 部门、岗位与数据范围

### 模型与表

`system_dept` 是部门树（`parent_id`、`ancestors`、`sort`、`enabled`、`leader`），`system_post` 是岗位（`code` 全局唯一、`name`、`sort`、`enabled`）。`lambo_accounts.dept_id` 记录账号归属部门，`system_account_posts` 是账号与岗位的多对多关联，`system_role_depts` 是角色自定义数据范围的部门关联。`system_role.data_scope` 保存角色的数据范围档位，缺省 `self`。

`ancestors` 由后端按父链自动维护，不接受前端写入：根部门为 `"0"`，子部门为 `<父ancestors>,<父ID>`（如 `"0,1,3"`）。改父后统一重算整棵树的路径。部门名同级唯一（应用层校验 + 复合唯一索引），删除前检查子部门、成员与角色范围引用，父子校验拒绝指向自身或后代的循环。

### 数据范围枚举

`model.DataScope` 是具名枚举，中文名称与说明由 `dataScopeMeta` 单一真源提供，稳定存储值不随中文文案变化：

| 值 | 中文名称 | 说明 | 宽松度 |
| --- | --- | --- | --- |
| `all` | 全部数据 | 不做任何范围过滤 | 5 |
| `custom` | 自定义 | 仅 `system_role_depts` 为角色配置的部门 | 4 |
| `dept_and_child` | 本部门及以下 | 账号归属部门及其所有子孙部门 | 3 |
| `dept` | 本部门 | 仅账号归属部门 | 2 |
| `self` | 仅本人 | 仅自己负责或创建的数据 | 1 |

后端针对请求所需权限码，从真正授予该动作的启用角色中取范围并集。例如，某人兼任“用户查询限本部门”和“岗位查询全量”，用户查询仍限本部门。两个角色都授予同一动作时，本人数据和自定义部门数据均可纳入。账号总体宽松度用于展示，行过滤使用动作快照。历史空范围按 `self`，未知枚举值报错。

每次鉴权重新加载账号归属、启用角色及其自定义部门。修改授权会撤销相关会话，涉及菜单时包括受影响的执行角色和委派角色。纯启停仅写 `enabled`，按原节点 ID 校验执行分配、有效祖先、当前管理范围与角色成员。仅有委派权或同码的其他节点不能恢复该节点。更名、移动或更换权限码仍需通过前后有效权限检查。始终保留最后管理员保护。

### 后端过滤

普通生成模块配置 `dataScope` 后使用 [ApplyCRUDScope 与 CRUDOwnership](../backend/internal/system/repository/crud_scope.go)。查询、导出、删除分别按各自权限码取范围，新增和导入由后端关联创建人与部门。未配置 `dataScope` 的普通模块没有这层行过滤。手写仓储在核对当前动作和身份后，可按实际归属列使用 `ApplyDataScope`。

```go
db := r.db.WithContext(ctx).Model(&bizmodel.Category{})
db, err := repository.ApplyDataScope(ctx, db, "dept_id", "created_by")
if err != nil {
    return nil, err
}
```

- `deptColumn` / `ownerColumn` 是业务表的部门列与负责人列，可带表别名；列名经白名单校验，所有外部值以 `?` 参数绑定，杜绝 SQL 注入。
- 各档条件：全部 = 不附加条件；自定义 = 部门 ID `IN`（未配置部门时恒假）；本部门 = `dept_id = 账号部门`；本部门及以下 = 部门 ID 落在 `SELECT id FROM system_dept WHERE id = ? OR (ancestors || ',') LIKE ?` 子查询内，前缀形如 `"0,1,3,%"` 避免把 3 误匹配成 30；仅本人 = `owner_column = actorID`。
- 范围快照在接口鉴权通过后按权限码用 `model.WithDataScope` 注入请求 context，repository 只信任它，**不接受前端参数**。`ctx` 中拿不到范围时默认拒绝（仅本人），`actorID` 为 0 时退化为恒假条件，绝不因范围缺失而放行全部数据。
- 业务列表应同时叠加数据范围过滤与自身查询条件；仅靠前端隐藏菜单或按钮不构成后端约束。

### 接口与权限码

部门 `/api/system/depts`（含 `/api/system/dept-tree` 树查询）、岗位 `/api/system/posts`、数据范围配置 `/api/system/datascopes`（含 `/api/system/datascope-options` 与 `/api/system/datascope-current`）。权限码为 `system:dept:*`、`system:post:*`、`system:datascope:*`（`query` / `create` / `update` / `delete`），已登记到 `PermissionCatalog` 与 `PageComponents`，授权关系仍来自数据库。

部门、岗位、数据范围的权限码独立于 `ManagementCodes`，避免既有库缺少新权限时误判最后管理员。数据范围写操作在 `iamWrite` 事务内核对角色成员和可分配范围。

普通角色编辑不写入 `data_scope`。`GET /api/system/datascopes` 的 `unconfigured` 仅在角色处于默认「仅本人」且无自定义部门时为真。`POST` 需要 `system:datascope:create`，仅允许为此类角色新增非默认范围，重复新增返回 409。`PUT /:id` 用 `update` 修改，`DELETE /:id` 用 `delete` 重置为仅本人并清空部门。三种写操作分别校验权限。

`GET /api/system/dict/options?codes=...` 可用 `system:dict:query` 读取维护选项。仅有 `system:config:query` 时可读 `sys.config.kind`、`sys.config.value_type`，仅有 `system:audit:query` 时可读 `sys.audit.category`、`sys.audit.result`。按页面授权只返回启用成员，混入无权读取的类型则整批返回 403。字典管理和历史值解析仍需字典权限。

### 迁移与种子

部门、岗位、账号岗位、角色部门及账号和角色的范围字段随版本迁移建立。`seed/dept_post.sql` 在 IAM 初始化后创建三个管理页面与按钮、授权给管理员并将管理员默认范围设为 `all`。脚本用 `dept-post-v1` 标记保留人工调整。完整初始化使用 `lambo db init`，按序执行迁移、账号与 IAM 初始化、种子和模块菜单安装。

### 账号字段接线

用户页用 `GET /api/system/users/org-options?usage=query` 读取筛选选项。新增、编辑将 `usage` 分别设为 `create`、`update`，对应 `system:user:*` 的同名动作。按当前动作过滤部门，岗位为共享选项。查询保留停用项用于历史筛选，分配仅列出启用项。无需额外授予部门或岗位管理权。

列表支持 `deptId` 和 `postId` 组合筛选。非零部门含下级，0 只查未分配。新增或改变归属时在写事务内复核非零部门存在且启用，再校验分配范围。编辑省略 `deptId` 或 `postIds` 可保留原关联，显式传 0 或空数组分别表示未分配部门、清空岗位。列表与详情返回 `deptName`、`postNames`、`postIds`。

## 验收

页面创建菜单、角色、用户，分配多个角色并登录核对菜单/按钮；新增与修改授权后重新登录验证生效；直接调用未授权接口返回 403。覆盖密码重置、停用、撤权、删除约束、最后一个管理员保护和多角色合并，完成构建、类型检查与真实 PostgreSQL 联调。实际交付按 [工程约定](../AGENTS.md) 用兼任角色和不同归属的数据逐项核对，保留浏览器和 API 的结果。
