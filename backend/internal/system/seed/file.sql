-- Lambo 菜单种子 v3
-- Lambo 菜单定义 {"domain":"system","name":"file","parentRouteName":"SystemTools","permission":"system:file","routeName":"BusinessFile","title":"文件管理"}
-- 后端只读取菜单定义，由 IAM 校验后落库；下方 SQL 用于预览。
-- 执行方式：lambo db seed file
-- 文件模块的按钮权限是 upload/download/delete，由模块注册目录决定，
-- 不套用标准 CRUD 四码。本地上传目录 data/uploads 已加入 .gitignore。

DO $seed$
BEGIN
    RAISE EXCEPTION '请通过 lambo db seed 执行 IAM 校验';
END;
$seed$;

-- 预览：页面 /business/file，组件 /business/file/index，
-- 页面权限 system:file:query，按钮权限 system:file:upload/download/delete。
