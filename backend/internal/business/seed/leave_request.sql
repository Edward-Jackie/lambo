-- Lambo 菜单种子 v3
-- Lambo 菜单定义 {"domain":"business","name":"leave-request","parentRouteName":"BusinessWorkspace","permission":"leave:request","routeName":"BusinessLeaveRequest","title":"部门申请审批"}
-- 后端只读取菜单定义，由 IAM 校验后落库；下方 SQL 用于预览。
-- 执行方式：lambo db seed leave-request
-- 按钮权限（含 submit/withdraw/approve/reject 四个流程动作）来自
-- LeaveRequestMenuRegistration()，由 ApplyMenuSeed 从模块注册目录统一创建。

DO $seed$
BEGIN
    RAISE EXCEPTION '请通过 lambo db seed 执行 IAM 校验';
END;
$seed$;

-- 预览：页面 /business/leave-request，组件 /business/leave-request/index，
-- 页面权限 leave:request:query；动作按钮权限由注册目录下发，不在脚本内硬编码。
