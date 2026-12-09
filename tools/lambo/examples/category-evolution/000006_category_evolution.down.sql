-- 业务写入暂停时执行。保留 v2 已写入的分类编码，v1 正常忽略该列。
ALTER TABLE category DROP CONSTRAINT ck_category_v2_status;
ALTER TABLE category ALTER COLUMN code DROP NOT NULL;
UPDATE category SET status = 0 WHERE status = 2;
UPDATE system_dict_item SET value = '0'
WHERE type_code = 'category_categorystatus' AND item_key = 'Disabled' AND value = '2';
INSERT INTO lambo_role_menus (role_id, menu_id)
SELECT saved.role_id, saved.menu_id
FROM category_evolution_grants saved
JOIN system_role role ON role.id = saved.role_id
JOIN system_menu menu ON menu.id = saved.menu_id
ON CONFLICT DO NOTHING;
DROP TABLE category_evolution_grants;
DELETE FROM schema_migrations WHERE version = 6;
