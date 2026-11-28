package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf16"
)

var (
	ErrSystemDeptInvalid  = errors.New("参数无效")
	ErrSystemDeptNotFound = errors.New("记录不存在")
)

// SystemDept 是部门树节点。ancestors 由后端按父链自动维护（形如 "0,1,3"），
// 不接受前端写入，避免伪造路径扩大数据范围。
type SystemDept struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	ParentID  uint64    `json:"parentId" gorm:"column:parent_id;not null;default:0;index;uniqueIndex:ux_system_dept_parent_name,priority:1"`
	Ancestors string    `json:"ancestors" gorm:"column:ancestors;not null;size:500;default:'0'"`
	Name      string    `json:"name" gorm:"column:name;not null;size:64;index;uniqueIndex:ux_system_dept_parent_name,priority:2"`
	Sort      int       `json:"sort" gorm:"column:sort;not null;default:0"`
	Leader    *string   `json:"leader,omitempty" gorm:"column:leader;size:64"`
	Enabled   bool      `json:"enabled" gorm:"column:enabled;not null;index"`
	Remark    *string   `json:"remark,omitempty" gorm:"column:remark;size:500"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (*SystemDept) TableName() string { return "system_dept" }

// SystemDeptPayload 仅接收可编辑字段；指针区分缺省与合法零值。
type SystemDeptPayload struct {
	ParentID *uint64 `json:"parentId"`
	Name     *string `json:"name"`
	Sort     *int    `json:"sort"`
	Leader   *string `json:"leader"`
	Enabled  *bool   `json:"enabled"`
	Remark   *string `json:"remark"`
}

type SystemDeptQuery struct {
	Name     *string `form:"name"`
	Enabled  *bool   `form:"enabled"`
	ParentID *uint64 `form:"parentId"`
}

// 部门数量有限，列表接口返回全量扁平数据，前端可直接组装树或使用树接口。
type SystemDeptList struct {
	Items []SystemDept `json:"items"`
}

type SystemDeptNode struct {
	SystemDept
	Children []SystemDeptNode `json:"children"`
}

func (p *SystemDeptPayload) ApplyDefaults() {
	if p.ParentID == nil {
		value := uint64(0)
		p.ParentID = &value
	}
	if p.Sort == nil {
		value := 0
		p.Sort = &value
	}
	if p.Enabled == nil {
		value := true
		p.Enabled = &value
	}
}

func (p *SystemDeptPayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrSystemDeptInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.ParentID == nil {
		return invalid("请提供上级部门")
	} else if *p.ParentID > 9007199254740991 {
		return invalid("上级部门 ID 无效")
	}
	if p.Name == nil {
		return invalid("请提供部门名称")
	} else {
		value := strings.TrimSpace(*p.Name)
		p.Name = &value
		if value == "" {
			return invalid("请输入部门名称")
		}
		if len(utf16.Encode([]rune(value))) > 64 {
			return invalid("部门名称超出最大长度")
		}
	}
	if p.Sort == nil {
		return invalid("请提供排序")
	} else if *p.Sort < 0 || *p.Sort > 1000000000 {
		return invalid("排序必须是 0—1000000000 的整数")
	}
	if p.Leader != nil && len(utf16.Encode([]rune(*p.Leader))) > 64 {
		return invalid("负责人超出最大长度")
	}
	if p.Enabled == nil {
		return invalid("请提供状态")
	}
	if p.Remark != nil && len(utf16.Encode([]rune(*p.Remark))) > 500 {
		return invalid("备注超出最大长度")
	}
	return nil
}

func (q *SystemDeptQuery) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrSystemDeptInvalid, message) }
	if q == nil {
		return invalid("缺少查询参数")
	}
	if q.Name != nil {
		value := strings.TrimSpace(*q.Name)
		q.Name = &value
		if value == "" {
			return invalid("请输入部门名称")
		}
		if len(utf16.Encode([]rune(value))) > 64 {
			return invalid("部门名称超出最大长度")
		}
	}
	if q.ParentID != nil && *q.ParentID > 9007199254740991 {
		return invalid("上级部门 ID 无效")
	}
	return nil
}

func ValidateSystemDeptID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: ID 无效", ErrSystemDeptInvalid)
	}
	return nil
}

// BuildDeptTree 把扁平部门列表组装成树。父不存在的节点挂到根，避免脏数据丢失；
// 递归用 seen 防御意外环路，正常数据已由 repository 的父子校验排除循环。
func BuildDeptTree(items []SystemDept) []SystemDeptNode {
	ids := make(map[uint64]bool, len(items))
	for i := range items {
		ids[items[i].ID] = true
	}
	byParent := make(map[uint64][]int, len(items))
	for i := range items {
		parent := items[i].ParentID
		if parent != 0 && !ids[parent] {
			parent = 0
		}
		byParent[parent] = append(byParent[parent], i)
	}
	var build func(parent uint64, seen map[uint64]bool) []SystemDeptNode
	build = func(parent uint64, seen map[uint64]bool) []SystemDeptNode {
		indexes := byParent[parent]
		out := make([]SystemDeptNode, 0, len(indexes))
		for _, idx := range indexes {
			item := items[idx]
			if seen[item.ID] {
				continue
			}
			next := make(map[uint64]bool, len(seen)+1)
			for id := range seen {
				next[id] = true
			}
			next[item.ID] = true
			out = append(out, SystemDeptNode{SystemDept: item, Children: build(item.ID, next)})
		}
		return out
	}
	return build(0, map[uint64]bool{})
}
