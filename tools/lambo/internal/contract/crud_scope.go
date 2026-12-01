package contract

import (
	"fmt"
	"strings"
)

// ValidateCRUD 检查普通 CRUD 能够自动落地的身份字段，特殊归属规则应实现专用仓储。
func (d DataScopeDef) ValidateCRUD(fields []string) error {
	if d.OwnerField != "created_by" || d.DeptField != "dept_id" {
		return fmt.Errorf("普通 CRUD 的 dataScope 需要 ownerField=created_by 和 deptField=dept_id，其他归属组合请实现专用仓储")
	}
	for _, name := range fields {
		if strings.EqualFold(name, "createdBy") || strings.EqualFold(name, "deptId") {
			return fmt.Errorf("字段 %s 与请求身份写入的归属字段冲突，请移出 fields", name)
		}
	}
	return nil
}

func (c *Contract) validateCRUDScope() error {
	if c.DataScope == (DataScopeDef{}) {
		for _, rule := range c.AccessRules {
			if rule.Mode == "execute" && strings.TrimSpace(rule.Scope) != "all" {
				return fmt.Errorf("权限 %s 的执行范围 %q 需要行级保护，请补充标准 dataScope 归属字段或实现专用仓储；全局共享资源可显式声明 scope=all", rule.Permission, rule.Scope)
			}
		}
		return nil
	}
	fields := make([]string, 0, len(c.Fields))
	for _, field := range c.Fields {
		fields = append(fields, field.Name)
	}
	return c.DataScope.ValidateCRUD(fields)
}
