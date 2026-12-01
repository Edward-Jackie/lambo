-- Lambo 菜单种子 v3
-- Lambo 菜单定义 {"domain":"system","name":"dict","parentRouteName":"SystemTools","permission":"system:dict","routeName":"BusinessDict","title":"字典管理"}
-- 后端只读取菜单定义，由 IAM 校验后落库；下方 SQL 用于预览。
-- 执行方式：lambo db seed dict
-- 字典数据另见 backend/internal/system/repository/seed/dict_seed.sql 与
-- backend/internal/business/seed/*_dict.sql（由 Domain 契约生成）。

DO $seed$
BEGIN
    RAISE EXCEPTION '请通过 lambo db seed 执行 IAM 校验';
END;
$seed$;

-- 预览：页面 /business/dict，组件 /business/dict/index，
-- 页面权限 system:dict:query，按钮权限 system:dict:create/update/delete。
