-- Lambo 菜单种子 v3
-- Lambo 菜单定义 {"domain":"system","name":"job","parentRouteName":"SystemTools","permission":"system:job","routeName":"BusinessJob","title":"定时任务"}
-- 执行方式：lambo db seed job。按钮从任务模块注册的权限目录安装。
DO $seed$
BEGIN
    RAISE EXCEPTION '请通过 lambo db seed 执行 IAM 校验';
END;
$seed$;
