-- Lambo 菜单种子 v3
-- Lambo 菜单定义 {"domain":"system","name":"config","parentRouteName":"SystemTools","permission":"system:config","routeName":"BusinessConfig","title":"参数配置"}
-- 后端只读取菜单定义，由 IAM 校验后落库；下方 SQL 用于预览。
-- 执行方式：lambo db seed config

DO $seed$
BEGIN
    RAISE EXCEPTION '请通过 lambo db seed 执行 IAM 校验';
END;
$seed$;

-- 预览：页面 /business/config，组件 /business/config/index，
-- 页面权限 system:config:query，按钮权限 system:config:create/update/delete。
