-- 业务写入暂停时执行。迁移器在同一事务内应用脚本和登记版本。
ALTER TABLE category ADD CONSTRAINT ck_category_before_v2_status CHECK (status IN (0, 1)) NOT VALID;
ALTER TABLE category VALIDATE CONSTRAINT ck_category_before_v2_status;
ALTER TABLE category DROP CONSTRAINT ck_category_before_v2_status;
ALTER TABLE category ADD COLUMN IF NOT EXISTS code VARCHAR(64);
UPDATE category SET code = 'legacy-' || id WHERE code IS NULL;
UPDATE category SET status = 2 WHERE status = 0;
ALTER TABLE category ALTER COLUMN code SET NOT NULL;
ALTER TABLE category ADD CONSTRAINT ck_category_v2_status CHECK (status IN (1, 2));
CREATE INDEX IF NOT EXISTS idx_category_code ON category (code);
COMMENT ON COLUMN category.code IS '调用方填写的分类编码；历史分类按 legacy-主键回填，回退保留';

UPDATE system_dict_item SET value = '2'
WHERE type_code = 'category_categorystatus' AND item_key = 'Disabled' AND value = '0';

-- 记录实际撤销的编辑权，回退时只恢复本迁移撤销的对应行。
CREATE TABLE category_evolution_grants (
    role_id BIGINT NOT NULL,
    menu_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, menu_id)
);
INSERT INTO category_evolution_grants (role_id, menu_id)
SELECT grant_row.role_id, grant_row.menu_id
FROM lambo_role_menus grant_row
JOIN system_role role ON role.id = grant_row.role_id
JOIN system_menu menu ON menu.id = grant_row.menu_id
WHERE role.code = 'reader' AND menu.permission = 'catalog:category:update';
DELETE FROM lambo_role_menus live
USING category_evolution_grants saved
WHERE live.role_id = saved.role_id AND live.menu_id = saved.menu_id;
