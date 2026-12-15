// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
)

const (
	SystemRoleDefaultPageSize = pagination.DefaultSize
	SystemRoleMaxPageSize     = pagination.MaxSize
	SystemRoleMaxPage         = pagination.MaxPage
)

var (
	ErrSystemRoleInvalid  = errors.New("参数无效")
	ErrSystemRoleNotFound = errors.New("记录不存在")
)

type SystemRole struct {
	// 角色信息、状态和授权共用编辑版本。
	Version          uint64   `json:"version" gorm:"not null;default:1"`
	DelegableMenuIDs []uint64 `json:"delegableMenuIds" gorm:"-"`
	MenuIDs          []uint64 `json:"menuIds" gorm:"-"`
	ID               uint64   `json:"id" gorm:"primaryKey"`
	// 角色编码
	Code string `json:"code" gorm:"column:code;not null;size:64;uniqueIndex"`
	// 角色名称
	Name string `json:"name" gorm:"column:name;not null;size:64;index"`
	// 状态
	Enabled bool `json:"enabled" gorm:"column:enabled;not null;index"`
	// 数据范围；默认 self，未配置的历史行按「默认拒绝」解析
	DataScope DataScope `json:"dataScope" gorm:"column:data_scope;not null;size:32;default:'self'"`
	// 备注
	Remark    *string   `json:"remark,omitempty" gorm:"column:remark;size:500"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (m *SystemRole) TableName() string { return "system_role" }

// SystemRolePayload 仅接收可编辑字段；指针区分缺省与合法零值。
// DataScope 为可选：数据范围的正式配置走独立的 system:datascope:* 接口，
// 普通角色编辑不写入该列，避免绕过独立权限提升数据范围。
type SystemRolePayload struct {
	Version          uint64     `json:"version"`
	DelegableMenuIDs []uint64   `json:"delegableMenuIds"`
	MenuIDs          []uint64   `json:"menuIds"`
	Code             *string    `json:"code"`
	Name             *string    `json:"name"`
	Enabled          *bool      `json:"enabled"`
	DataScope        *DataScope `json:"dataScope"`
	Remark           *string    `json:"remark"`
}

type SystemRoleQuery struct {
	Page      int        `form:"page"`
	PageSize  int        `form:"pageSize"`
	Code      *string    `form:"code"`
	Name      *string    `form:"name"`
	Enabled   *bool      `form:"enabled"`
	DataScope *DataScope `form:"dataScope"`
}

type SystemRolePage struct {
	Items []SystemRole `json:"items"`
	Total int64        `json:"total"`
}

// ApplyDefaults 只在新增时应用默认值，编辑缺省的可选字段按完整替换清空。
func (p *SystemRolePayload) ApplyDefaults() {
	if p.Enabled == nil {
		value := true
		p.Enabled = &value
	}
	if p.DataScope == nil {
		value := DataScopeSelf
		p.DataScope = &value
	}
}

func (p *SystemRolePayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrSystemRoleInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.Code == nil {
		return invalid("请提供角色编码")
	} else {

		value := strings.TrimSpace(*p.Code)
		p.Code = &value
		if value == "" {
			return invalid("请输入角色编码")
		}

		if len(utf16.Encode([]rune(*p.Code))) > 64 {
			return invalid("角色编码超出最大长度")
		}

	}
	if p.Name == nil {
		return invalid("请提供角色名称")
	} else {

		value := strings.TrimSpace(*p.Name)
		p.Name = &value
		if value == "" {
			return invalid("请输入角色名称")
		}

		if len(utf16.Encode([]rune(*p.Name))) > 64 {
			return invalid("角色名称超出最大长度")
		}

	}
	if p.Enabled == nil {
		return invalid("请提供状态")
	} else {

		switch *p.Enabled {
		case true, false:
		default:
			return invalid("请选择有效的状态")
		}

	}
	// 可选字段：仅校验取值，未登记的值返回可诊断错误而不是静默降级。
	if p.DataScope != nil && !p.DataScope.Valid() {
		return fmt.Errorf("%w: 未知的数据范围 %q", ErrSystemRoleInvalid, string(*p.DataScope))
	}
	if p.Remark == nil {

	} else {

		if len(utf16.Encode([]rune(*p.Remark))) > 500 {
			return invalid("备注超出最大长度")
		}

	}
	return nil
}

func (p *SystemRoleQuery) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrSystemRoleInvalid, message) }
	if p == nil {
		return invalid("缺少查询参数")
	}
	if err := pagination.Validate(p.Page, p.PageSize, ErrSystemRoleInvalid); err != nil {
		return err
	}
	if p.Code != nil {

		value := strings.TrimSpace(*p.Code)
		p.Code = &value
		if value == "" {
			return invalid("请输入角色编码")
		}

		if len(utf16.Encode([]rune(*p.Code))) > 64 {
			return invalid("角色编码超出最大长度")
		}

	}
	if p.Name != nil {

		value := strings.TrimSpace(*p.Name)
		p.Name = &value
		if value == "" {
			return invalid("请输入角色名称")
		}

		if len(utf16.Encode([]rune(*p.Name))) > 64 {
			return invalid("角色名称超出最大长度")
		}

	}
	if p.Enabled != nil {

		switch *p.Enabled {
		case true, false:
		default:
			return invalid("请选择有效的状态")
		}

	}
	if p.DataScope != nil && !p.DataScope.Valid() {
		return fmt.Errorf("%w: 未知的数据范围 %q", ErrSystemRoleInvalid, string(*p.DataScope))
	}
	return nil
}

func ValidateSystemRoleID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: ID 无效", ErrSystemRoleInvalid)
	}
	return nil
}
