-- #region lambo:generated
-- Lambo 字典初始化数据 v2
-- 契约：docs/contracts/category.json
-- 初始化事务内按稳定标识补齐记录；再次执行只同步展示属性。

-- CategoryStatus
UPDATE system_dict_type SET name = '分类启停状态', remark = '由 Domain 契约 category v1.0.0 生成' WHERE code = 'category_categorystatus';
INSERT INTO system_dict_type (code, name, enabled, remark)
SELECT 'category_categorystatus', '分类启停状态', true, '由 Domain 契约 category v1.0.0 生成'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_type AS existing ON existing.code = 'category_categorystatus'
WHERE existing.id IS NULL;

UPDATE system_dict_item SET label = '启用', tone = 'success', sort = 1, enabled = true, remark = '正常展示与使用'
WHERE type_code = 'category_categorystatus' AND item_key = 'Enabled';
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT 'category_categorystatus', 'Enabled', '1', '启用', 'number', 'success', 1, true, '正常展示与使用'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = 'category_categorystatus' AND existing.item_key = 'Enabled'
WHERE existing.id IS NULL;

UPDATE system_dict_item SET label = '停用', tone = 'info', sort = 2, enabled = true, remark = '不再参与新增可选范围'
WHERE type_code = 'category_categorystatus' AND item_key = 'Disabled';
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
SELECT 'category_categorystatus', 'Disabled', '0', '停用', 'number', 'info', 2, true, '不再参与新增可选范围'
FROM (SELECT 1 AS marker) AS seed LEFT JOIN system_dict_item AS existing ON existing.type_code = 'category_categorystatus' AND existing.item_key = 'Disabled'
WHERE existing.id IS NULL;
-- #endregion lambo:generated
