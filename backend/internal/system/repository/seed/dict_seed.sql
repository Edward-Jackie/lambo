-- 系统元字典只补缺失成员，保留人工编辑过的展示值。
INSERT INTO system_dict_type (id, code, name, enabled, remark, created_at, updated_at)
SELECT seed.id, seed.code, seed.name, seed.enabled, seed.remark, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM (
    SELECT 9001 AS id, 'sys.dict.value_type' AS code, '字典值类型' AS name, true AS enabled, '字典成员 valueType 的可选值' AS remark
    UNION ALL SELECT 9002, 'sys.dict.tone', '语义色调', true, '仅保存语义标识，不含任何 UI 库 CSS 类名'
    UNION ALL SELECT 9003, 'sys.config.kind', '参数种类', true, 'system 系统参数 / public 可下发前端参数'
    UNION ALL SELECT 9004, 'sys.config.value_type', '参数值类型', true, '参数校验使用的类型'
    UNION ALL SELECT 9005, 'sys.audit.category', '日志类别', true, '登录日志 / 操作日志'
    UNION ALL SELECT 9006, 'sys.audit.result', '操作结果', true, '成功 / 失败'
    UNION ALL SELECT 9007, 'sys.common.enabled', '启停状态', true, '通用启用停用'
) seed
LEFT JOIN system_dict_type existing ON existing.code = seed.code
WHERE existing.id IS NULL;

INSERT INTO system_dict_item (id, type_code, item_key, value, label, value_type, tone, sort, enabled, remark, created_at, updated_at)
SELECT seed.id, seed.type_code, seed.item_key, seed.value, seed.label, seed.value_type, seed.tone, seed.sort, seed.enabled, seed.remark, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM (
    SELECT 91001 AS id, 'sys.dict.value_type' AS type_code, 'string' AS item_key, 'string' AS value, '字符串' AS label, 'string' AS value_type, 'info' AS tone, 1 AS sort, true AS enabled, NULL AS remark
    UNION ALL SELECT 91002, 'sys.dict.value_type', 'number', 'number', '数字', 'string', 'info', 2, true, NULL
    UNION ALL SELECT 91003, 'sys.dict.value_type', 'boolean', 'boolean', '布尔', 'string', 'info', 3, true, NULL
    UNION ALL SELECT 91101, 'sys.dict.tone', 'success', 'success', '成功（绿）', 'string', 'success', 1, true, NULL
    UNION ALL SELECT 91102, 'sys.dict.tone', 'warning', 'warning', '警告（橙）', 'string', 'warning', 2, true, NULL
    UNION ALL SELECT 91103, 'sys.dict.tone', 'danger', 'danger', '危险（红）', 'string', 'danger', 3, true, NULL
    UNION ALL SELECT 91104, 'sys.dict.tone', 'info', 'info', '信息（灰）', 'string', 'info', 4, true, NULL
    UNION ALL SELECT 91201, 'sys.config.kind', 'system', 'system', '系统参数', 'string', 'info', 1, true, NULL
    UNION ALL SELECT 91202, 'sys.config.kind', 'public', 'public', '可下发前端参数', 'string', 'success', 2, true, NULL
    UNION ALL SELECT 91301, 'sys.config.value_type', 'string', 'string', '字符串', 'string', 'info', 1, true, NULL
    UNION ALL SELECT 91302, 'sys.config.value_type', 'number', 'number', '数字', 'string', 'info', 2, true, NULL
    UNION ALL SELECT 91303, 'sys.config.value_type', 'boolean', 'boolean', '布尔', 'string', 'info', 3, true, NULL
    UNION ALL SELECT 91304, 'sys.config.value_type', 'json', 'json', 'JSON', 'string', 'info', 4, true, NULL
    UNION ALL SELECT 91401, 'sys.audit.category', 'login', 'login', '登录日志', 'string', 'info', 1, true, NULL
    UNION ALL SELECT 91402, 'sys.audit.category', 'operation', 'operation', '操作日志', 'string', 'info', 2, true, NULL
    UNION ALL SELECT 91501, 'sys.audit.result', 'success', 'success', '成功', 'string', 'success', 1, true, NULL
    UNION ALL SELECT 91502, 'sys.audit.result', 'failure', 'failure', '失败', 'string', 'danger', 2, true, NULL
    UNION ALL SELECT 91601, 'sys.common.enabled', 'enabled', 'true', '启用', 'boolean', 'success', 1, true, NULL
    UNION ALL SELECT 91602, 'sys.common.enabled', 'disabled', 'false', '停用', 'boolean', 'info', 2, true, NULL
) seed
LEFT JOIN system_dict_item existing ON existing.id = seed.id
    OR (existing.type_code = seed.type_code AND (existing.item_key = seed.item_key OR existing.value = seed.value))
WHERE existing.id IS NULL;
