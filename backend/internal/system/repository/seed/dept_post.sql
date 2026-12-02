-- 在初始化事务内安装部门、岗位和数据范围。标记保证重跑时保留人工撤权。
INSERT INTO system_menu (name, kind, parent_id, route_name, path, component, permission, icon, sort, enabled, created_at, updated_at)
SELECT pages.name, 'page', directory.id, pages.route_name, pages.path, pages.component, pages.permission, pages.icon, pages.sort, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM (SELECT id FROM system_menu WHERE kind = 'directory' AND path = '/business/system' ORDER BY id LIMIT 1) directory
CROSS JOIN (
    SELECT '部门管理' AS name, 'BusinessSystemDept' AS route_name, '/business/system-dept' AS path, '/business/system-dept/index' AS component, 'system:dept:query' AS permission, 'lucide:network' AS icon, 4 AS sort
    UNION ALL SELECT '岗位管理', 'BusinessSystemPost', '/business/system-post', '/business/system-post/index', 'system:post:query', 'lucide:briefcase', 5
    UNION ALL SELECT '数据范围', 'BusinessSystemDataScope', '/business/system-datascope', '/business/system-datascope/index', 'system:datascope:query', 'lucide:scan', 6
) pages
LEFT JOIN system_menu existing ON existing.path = pages.path
WHERE existing.id IS NULL AND NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'dept-post-v1');

INSERT INTO system_menu (name, kind, parent_id, permission, sort, enabled, created_at, updated_at)
SELECT buttons.name, 'button', page.id, REPLACE(page.permission, ':query', buttons.suffix), buttons.sort, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM system_menu page
CROSS JOIN (
    SELECT '新增' AS name, ':create' AS suffix, 1 AS sort
    UNION ALL SELECT '编辑', ':update', 2
    UNION ALL SELECT '删除', ':delete', 3
) buttons
LEFT JOIN system_menu existing ON existing.permission = REPLACE(page.permission, ':query', buttons.suffix)
WHERE page.kind = 'page'
  AND page.component IN ('/business/system-dept/index', '/business/system-post/index', '/business/system-datascope/index')
  AND existing.id IS NULL AND NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'dept-post-v1');

INSERT INTO lambo_role_menus (role_id, menu_id)
SELECT r.id, menu.id
FROM system_role r
CROSS JOIN system_menu menu
LEFT JOIN lambo_role_menus existing ON existing.role_id = r.id AND existing.menu_id = menu.id
WHERE r.code = 'admin'
  AND (menu.permission LIKE 'system:dept:%' OR menu.permission LIKE 'system:post:%' OR menu.permission LIKE 'system:datascope:%')
  AND existing.role_id IS NULL AND NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'dept-post-v1');

UPDATE system_role SET data_scope = 'all', updated_at = CURRENT_TIMESTAMP
WHERE code = 'admin' AND data_scope = 'self'
  AND NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'dept-post-v1');

-- 标记表只有主键一列。限定读取列名以兼容 MySQL 的 key 关键字。
INSERT INTO lambo_iam_migrations
SELECT seed.marker FROM (SELECT 'dept-post-v1' AS marker) seed
LEFT JOIN lambo_iam_migrations m ON m.key = seed.marker
WHERE m.key IS NULL;
