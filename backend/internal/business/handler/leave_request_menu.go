package handler

import (
	bizmodel "github.com/Edward-Jackie/lambo/backend/internal/business/model"
	sysmodel "github.com/Edward-Jackie/lambo/backend/internal/system/model"
)

// LeaveRequestMenuRegistration 提供 IAM 校验和后台管理所需的模块元数据。
// 使用 sysmodel 别名，避免与业务包 model 同名混淆；动作权限码从契约生成区的
// 规则表读取，保证菜单声明与路由挂载的是同一份权限码。
func LeaveRequestMenuRegistration() sysmodel.MenuRegistration {
	// 流程示例不提供普通删除：数据只能通过 withdraw 动作撤回，
	// 因此按钮权限只包含 query/create/update 与四个状态动作，避免菜单种子
	// 安装出一个后端根本没有挂载的 delete 权限码。
	permissions := map[string]string{
		LeaveRequestPermissionQuery:  "查询部门申请审批",
		LeaveRequestPermissionCreate: "新增部门申请审批",
		LeaveRequestPermissionUpdate: "编辑部门申请审批",
	}
	labels := map[string]string{
		"submit":   "提交申请",
		"withdraw": "撤回申请",
		"approve":  "通过申请",
		"reject":   "驳回申请",
	}
	for action, label := range labels {
		code, err := bizmodel.LeaveRequestActionPermission(action)
		if err == nil {
			permissions[code] = label
		}
	}
	return sysmodel.MenuRegistration{
		Component:   "/business/leave-request/index",
		Title:       "部门申请审批",
		Permissions: permissions,
	}
}
