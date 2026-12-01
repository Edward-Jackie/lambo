-- Lambo 菜单种子 v3
-- Lambo 菜单定义 {"domain":"system","name":"audit","parentRouteName":"SystemTools","permission":"system:audit","routeName":"BusinessAudit","title":"日志审计"}
-- 后端只读取菜单定义，由 IAM 校验后落库；下方 SQL 用于预览。
-- 执行方式：lambo db seed audit
-- 日志审计没有 update 权限，按钮权限由模块注册目录决定，不套用标准 CRUD 四码。

DO $seed$
BEGIN
    RAISE EXCEPTION '请通过 lambo db seed 执行 IAM 校验';
END;
$seed$;

-- 预览：页面 /business/audit，组件 /business/audit/index，
-- 页面权限 system:audit:query，按钮权限 system:audit:create/delete。
