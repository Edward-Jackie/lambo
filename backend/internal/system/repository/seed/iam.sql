-- 基础角色与菜单骨架使用数据库分配的主键。旧库已有基础种子时保留原值。
INSERT INTO system_role (code, name, enabled, created_at, updated_at)
SELECT roles.code, roles.name, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM (
    SELECT 'admin' AS code, '管理员' AS name
    UNION ALL SELECT 'reader', '只读用户'
) roles
WHERE NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'rbac-base-sql-v1');

INSERT INTO system_menu (name, kind, parent_id, route_name, path, icon, sort, enabled, created_at, updated_at)
SELECT '系统管理', 'directory', 0, 'SystemManagement', '/business/system', 'lucide:settings', 20, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
WHERE NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'rbac-base-sql-v1');

INSERT INTO system_menu (name, kind, parent_id, route_name, path, component, permission, icon, sort, enabled, created_at, updated_at)
SELECT pages.name, 'page', CASE WHEN pages.under_system THEN directory.id ELSE 0 END,
       pages.route_name, pages.path, pages.component, pages.permission, pages.icon, pages.sort, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM (SELECT id FROM system_menu WHERE kind = 'directory' AND route_name = 'SystemManagement' ORDER BY id DESC LIMIT 1) directory
CROSS JOIN (
    SELECT '分类管理' AS name, false AS under_system, 'BusinessCategory' AS route_name, '/business/category' AS path, '/business/category/index' AS component, 'catalog:category:query' AS permission, 'lucide:folder' AS icon, 0 AS sort
    UNION ALL SELECT '用户管理', true, 'BusinessSystemUser', '/business/system-user', '/business/system-user/index', 'system:user:query', 'lucide:users', 1
    UNION ALL SELECT '角色管理', true, 'BusinessSystemRole', '/business/system-role', '/business/system-role/index', 'system:role:query', 'lucide:shield', 2
    UNION ALL SELECT '菜单管理', true, 'BusinessSystemMenu', '/business/system-menu', '/business/system-menu/index', 'system:menu:query', 'lucide:menu', 3
) pages
WHERE NOT EXISTS (SELECT 1 FROM lambo_iam_migrations m WHERE m.key = 'rbac-base-sql-v1');
