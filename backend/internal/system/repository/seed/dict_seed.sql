-- P1 系统字典初始化脚本（可选，幂等）。
-- 前端所有字典下拉均通过 /api/system/dict/options 批量读取本脚本中的类型，
-- 不在前端写死静态选项；缺少种子时页面会显示「选项为空」提示而非静默失败。
-- 由主 agent 决定在何处执行（与菜单种子命令同层），本文件不自动加载。

INSERT INTO system_dict_type (id, code, name, enabled, remark, created_at, updated_at)
VALUES
  (9001, 'sys.dict.value_type', '字典值类型', true, '字典成员 valueType 的可选值', now(), now()),
  (9002, 'sys.dict.tone', '语义色调', true, '仅保存语义标识，不含任何 UI 库 CSS 类名', now(), now()),
  (9003, 'sys.config.kind', '参数种类', true, 'system 系统参数 / public 可下发前端参数', now(), now()),
  (9004, 'sys.config.value_type', '参数值类型', true, '参数校验使用的类型', now(), now()),
  (9005, 'sys.audit.category', '日志类别', true, '登录日志 / 操作日志', now(), now()),
  (9006, 'sys.audit.result', '操作结果', true, '成功 / 失败', now(), now()),
  (9007, 'sys.common.enabled', '启停状态', true, '通用启用停用', now(), now())
ON CONFLICT (code) DO NOTHING;

INSERT INTO system_dict_item
  (id, type_code, item_key, value, label, value_type, tone, sort, enabled, remark, created_at, updated_at)
VALUES
  (91001, 'sys.dict.value_type', 'string',  'string',  '字符串', 'string', 'info',    1, true, NULL, now(), now()),
  (91002, 'sys.dict.value_type', 'number',  'number',  '数字',   'string', 'info',    2, true, NULL, now(), now()),
  (91003, 'sys.dict.value_type', 'boolean', 'boolean', '布尔',   'string', 'info',    3, true, NULL, now(), now()),

  (91101, 'sys.dict.tone', 'success', 'success', '成功（绿）', 'string', 'success', 1, true, NULL, now(), now()),
  (91102, 'sys.dict.tone', 'warning', 'warning', '警告（橙）', 'string', 'warning', 2, true, NULL, now(), now()),
  (91103, 'sys.dict.tone', 'danger',  'danger',  '危险（红）', 'string', 'danger',  3, true, NULL, now(), now()),
  (91104, 'sys.dict.tone', 'info',    'info',    '信息（灰）', 'string', 'info',    4, true, NULL, now(), now()),

  (91201, 'sys.config.kind', 'system', 'system', '系统参数',       'string', 'info', 1, true, NULL, now(), now()),
  (91202, 'sys.config.kind', 'public', 'public', '可下发前端参数', 'string', 'success', 2, true, NULL, now(), now()),

  (91301, 'sys.config.value_type', 'string',  'string',  '字符串', 'string', 'info', 1, true, NULL, now(), now()),
  (91302, 'sys.config.value_type', 'number',  'number',  '数字',   'string', 'info', 2, true, NULL, now(), now()),
  (91303, 'sys.config.value_type', 'boolean', 'boolean', '布尔',   'string', 'info', 3, true, NULL, now(), now()),
  (91304, 'sys.config.value_type', 'json',    'json',    'JSON',   'string', 'info', 4, true, NULL, now(), now()),

  (91401, 'sys.audit.category', 'login',     'login',     '登录日志', 'string', 'info', 1, true, NULL, now(), now()),
  (91402, 'sys.audit.category', 'operation', 'operation', '操作日志', 'string', 'info', 2, true, NULL, now(), now()),

  (91501, 'sys.audit.result', 'success', 'success', '成功', 'string', 'success', 1, true, NULL, now(), now()),
  (91502, 'sys.audit.result', 'failure', 'failure', '失败', 'string', 'danger',  2, true, NULL, now(), now()),

  (91601, 'sys.common.enabled', 'enabled',  'true',  '启用', 'boolean', 'success', 1, true, NULL, now(), now()),
  (91602, 'sys.common.enabled', 'disabled', 'false', '停用', 'boolean', 'info',    2, true, NULL, now(), now())
ON CONFLICT DO NOTHING;
