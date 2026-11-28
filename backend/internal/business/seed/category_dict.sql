-- #region lambo:generated
-- Lambo 字典初始化数据 v1
-- 契约：docs/contracts/category.json（v1.0.0）
-- 幂等：按类型编码与成员稳定标识去重；已存在成员只更新展示文案，不改存储值。

-- CategoryStatus：分类启停状态
INSERT INTO system_dict_type (code, name, enabled, remark)
VALUES ('category_categorystatus', '分类启停状态', true, '由 Domain 契约 category v1.0.0 生成')
ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name, remark = EXCLUDED.remark;

INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
VALUES ('category_categorystatus', 'Enabled', '1', '启用', 'number', 'success', 1, true, '正常展示与使用')
ON CONFLICT (type_code, item_key) DO UPDATE SET label = EXCLUDED.label, tone = EXCLUDED.tone, sort = EXCLUDED.sort, enabled = EXCLUDED.enabled, remark = EXCLUDED.remark;
INSERT INTO system_dict_item (type_code, item_key, value, label, value_type, tone, sort, enabled, remark)
VALUES ('category_categorystatus', 'Disabled', '0', '停用', 'number', 'info', 2, true, '不再参与新增可选范围')
ON CONFLICT (type_code, item_key) DO UPDATE SET label = EXCLUDED.label, tone = EXCLUDED.tone, sort = EXCLUDED.sort, enabled = EXCLUDED.enabled, remark = EXCLUDED.remark;
-- #endregion lambo:generated
