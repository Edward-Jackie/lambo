-- 部门、岗位、数据范围配置：新增页面、按钮与管理员授权。
-- 说明：seed/iam.sql 由 InitializeIAM 一次性嵌入执行，本文件是独立的可选种子，
-- 需由部署/运维或安装器显式在一个事务内执行；用 'dept-post-v1' 标记保证幂等，
-- 不会在后续启动恢复人工撤销的授权，也不覆盖已手动调整的数据范围。
-- 单条语句均以分号结尾，复用 seed/iam.sql 的拆分方式。

-- 1. 三个管理页面，挂在「系统管理」目录下；路径已存在时不重复插入。
INSERT INTO system_menu (id, name, kind, parent_id, route_name, path, component, permission, icon, sort, enabled, created_at, updated_at)
SELECT nextval(pg_get_serial_sequence('system_menu', 'id')),
       page.name, 'page', directory.id, page.route_name, page.path, page.component, page.permission, page.icon, page.sort, true, now(), now()
FROM (SELECT id FROM system_menu WHERE kind = 'directory' AND path = '/business/system' ORDER BY id LIMIT 1) AS directory
CROSS JOIN (VALUES
    ('部门管理', 'BusinessSystemDept', '/business/system-dept', '/business/system-dept/index', 'system:dept:query', 'lucide:network', 4),
    ('岗位管理', 'BusinessSystemPost', '/business/system-post', '/business/system-post/index', 'system:post:query', 'lucide:briefcase', 5),
    ('数据范围', 'BusinessSystemDataScope', '/business/system-datascope', '/business/system-datascope/index', 'system:datascope:query', 'lucide:scan', 6)
) AS page(name, route_name, path, component, permission, icon, sort)
WHERE NOT EXISTS (SELECT 1 FROM lambo_iam_migrations WHERE key = 'dept-post-v1')
  AND NOT EXISTS (SELECT 1 FROM system_menu m WHERE m.path = page.path);

-- 2. 按页面查询权限前缀派生新增、编辑、删除按钮；按钮不配置路由与组件。
INSERT INTO system_menu (id, name, kind, parent_id, route_name, path, component, permission, icon, sort, enabled, created_at, updated_at)
SELECT nextval(pg_get_serial_sequence('system_menu', 'id')),
       button.name, 'button', page.id, NULL, NULL, NULL,
       replace(page.permission, ':query', ':' || button.action), NULL, button.sort, true, now(), now()
FROM system_menu page
CROSS JOIN (VALUES ('新增', 'create', 1), ('编辑', 'update', 2), ('删除', 'delete', 3)) AS button(name, action, sort)
WHERE page.kind = 'page'
  AND page.component IN ('/business/system-dept/index', '/business/system-post/index', '/business/system-datascope/index')
  AND NOT EXISTS (SELECT 1 FROM lambo_iam_migrations WHERE key = 'dept-post-v1')
  AND NOT EXISTS (SELECT 1 FROM system_menu m WHERE m.permission = replace(page.permission, ':query', ':' || button.action));

-- 3. 将新页面与按钮授权给管理员角色。
INSERT INTO lambo_role_menus (role_id, menu_id)
SELECT role.id, menu.id
FROM system_role role
CROSS JOIN system_menu menu
WHERE role.code = 'admin'
  AND (menu.permission LIKE 'system:dept:%' OR menu.permission LIKE 'system:post:%' OR menu.permission LIKE 'system:datascope:%')
  AND NOT EXISTS (SELECT 1 FROM lambo_iam_migrations WHERE key = 'dept-post-v1')
  AND NOT EXISTS (SELECT 1 FROM lambo_role_menus rm WHERE rm.role_id = role.id AND rm.menu_id = menu.id);

-- 4. 管理员默认拥有全部数据范围；仅在首次安装且仍为缺省 self 时提升，不覆盖人工设置。
UPDATE system_role SET data_scope = 'all', updated_at = now()
WHERE code = 'admin' AND data_scope = 'self'
  AND NOT EXISTS (SELECT 1 FROM lambo_iam_migrations WHERE key = 'dept-post-v1');

-- 5. 记录安装标记，后续重跑全部跳过。
INSERT INTO lambo_iam_migrations (key)
SELECT 'dept-post-v1'
WHERE NOT EXISTS (SELECT 1 FROM lambo_iam_migrations WHERE key = 'dept-post-v1');
