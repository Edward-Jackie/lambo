// 由 Lambo 生成，可按业务修改；再次生成遇到差异会停止。
package model

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/Edward-Jackie/lambo/backend/pkg/pagination"
)

const (
	AccountUsernameIndex      = "ux_lambo_accounts_username"
	AccountRealNameIndex      = "ux_lambo_accounts_real_name"
	SystemUserDefaultPageSize = pagination.DefaultSize
	SystemUserMaxPageSize     = pagination.MaxSize
	SystemUserMaxPage         = pagination.MaxPage
)

var (
	ErrSystemUserInvalid  = errors.New("参数无效")
	ErrSystemUserNotFound = errors.New("记录不存在")
	ErrUsernameRequired   = errors.New("请输入登录账号")
	ErrUsernameInvalid    = errors.New("登录账号须以英文字母开头，只能包含英文字母、数字、下划线和短横线，长度为 1 至 64 个字符")
	ErrUsernameExists     = errors.New("登录账号已存在")
	ErrRealNameExists     = errors.New("姓名已存在")
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)

type SystemUser struct {
	// 用户管理和个人资料共用编辑版本。
	Version uint64 `json:"version" gorm:"not null;default:1"`
	// 兼容旧表非空列；权限迁移完成后不再使用此字段授权。
	LegacyRole   string   `json:"-" gorm:"column:role;size:32;not null;default:''"`
	PasswordHash string   `json:"-" gorm:"size:100;not null"`
	RoleIDs      []uint64 `json:"roleIds" gorm:"-"`
	RoleNames    string   `json:"roleNames" gorm:"-"`
	// 岗位关联与部门/岗位回显字段均由 repository 的关系表聚合填充。
	PostIDs   []uint64 `json:"postIds" gorm:"-"`
	PostNames string   `json:"postNames" gorm:"-"`
	DeptName  string   `json:"deptName" gorm:"-"`
	ID        uint64   `json:"id" gorm:"primaryKey"`
	// 登录账号
	Username string `json:"username" gorm:"column:username;not null;size:64;uniqueIndex:ux_lambo_accounts_username"`
	// 姓名
	RealName string `json:"realName" gorm:"column:real_name;not null;size:64;uniqueIndex:ux_lambo_accounts_real_name"`
	// 归属部门；0 表示未分配
	DeptID uint64 `json:"deptId" gorm:"column:dept_id;not null;default:0;index"`
	// 状态
	Enabled bool `json:"enabled" gorm:"column:enabled;not null;index"`
	// 备注
	Remark    *string   `json:"remark,omitempty" gorm:"column:remark;size:500"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (m *SystemUser) TableName() string { return "lambo_accounts" }

// SystemUserPayload 仅接收可编辑字段；指针区分缺省与合法零值。
// 编辑时缺省的 DeptID、PostIDs 保留原值，显式的 0、空数组分别清空部门和岗位。
type SystemUserPayload struct {
	Version  uint64   `json:"version"`
	RoleIDs  []uint64 `json:"roleIds"`
	PostIDs  []uint64 `json:"postIds"`
	DeptID   *uint64  `json:"deptId"`
	Password *string  `json:"password,omitempty"`
	Username *string  `json:"username"`
	RealName *string  `json:"realName"`
	Enabled  *bool    `json:"enabled"`
	Remark   *string  `json:"remark"`
}

type SystemUserQuery struct {
	RoleID   *uint64 `form:"roleId"`
	DeptID   *uint64 `form:"deptId"`
	PostID   *uint64 `form:"postId"`
	Page     int     `form:"page"`
	PageSize int     `form:"pageSize"`
	Username *string `form:"username"`
	RealName *string `form:"realName"`
	Enabled  *bool   `form:"enabled"`
}

// 用户管理只需要可选归属的标识与名称，不返回组织管理中的其他字段。
type UserOrgOption struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type UserOrgOptions struct {
	Depts         []UserOrgOption `json:"depts"`
	Posts         []UserOrgOption `json:"posts"`
	DefaultDeptID *uint64         `json:"defaultDeptId,omitempty"`
}

type SystemUserPage struct {
	Items []SystemUser `json:"items"`
	Total int64        `json:"total"`
}

// ApplyDefaults 只在新增时应用默认值，编辑缺省的可选字段按完整替换清空。
func (p *SystemUserPayload) ApplyDefaults() {
	if p.Enabled == nil {
		value := true
		p.Enabled = &value
	}
	if p.DeptID == nil {
		value := uint64(0)
		p.DeptID = &value
	}
}

func (p *SystemUserPayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrSystemUserInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.Username == nil {
		return ErrUsernameRequired
	}
	username := strings.TrimSpace(*p.Username)
	if username == "" {
		return ErrUsernameRequired
	}
	if !usernamePattern.MatchString(username) {
		return ErrUsernameInvalid
	}
	p.Username = &username
	if p.RealName == nil {
		return invalid("请提供姓名")
	} else {

		value := strings.TrimSpace(*p.RealName)
		p.RealName = &value
		if value == "" {
			return invalid("请输入姓名")
		}

		if len(utf16.Encode([]rune(*p.RealName))) > 64 {
			return invalid("姓名超出最大长度")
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
	if p.DeptID != nil && *p.DeptID > 9007199254740991 {
		return invalid("部门 ID 无效")
	}
	if len(p.PostIDs) > 100 {
		return invalid("岗位最多 100 个")
	}
	seen := make(map[uint64]bool, len(p.PostIDs))
	for _, id := range p.PostIDs {
		if id == 0 || id > 9007199254740991 || seen[id] {
			return invalid("岗位 ID 无效或重复")
		}
		seen[id] = true
	}
	if p.Remark == nil {

	} else {

		if len(utf16.Encode([]rune(*p.Remark))) > 500 {
			return invalid("备注超出最大长度")
		}

	}
	return nil
}

func (p *SystemUserQuery) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrSystemUserInvalid, message) }
	if p == nil {
		return invalid("缺少查询参数")
	}
	if err := pagination.Validate(p.Page, p.PageSize, ErrSystemUserInvalid); err != nil {
		return err
	}
	if p.PostID != nil && (*p.PostID == 0 || *p.PostID > 9007199254740991) {
		return invalid("岗位 ID 无效")
	}
	if p.Username != nil {

		value := strings.TrimSpace(*p.Username)
		p.Username = &value
		if value == "" {
			return invalid("请输入登录账号")
		}

		if len(utf16.Encode([]rune(*p.Username))) > 64 {
			return invalid("登录账号超出最大长度")
		}

	}
	if p.RealName != nil {

		value := strings.TrimSpace(*p.RealName)
		p.RealName = &value
		if value == "" {
			return invalid("请输入姓名")
		}

		if len(utf16.Encode([]rune(*p.RealName))) > 64 {
			return invalid("姓名超出最大长度")
		}

	}
	if p.Enabled != nil {

		switch *p.Enabled {
		case true, false:
		default:
			return invalid("请选择有效的状态")
		}

	}
	if p.DeptID != nil && *p.DeptID > 9007199254740991 {
		return invalid("部门 ID 无效")
	}
	return nil
}

func ValidateSystemUserID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: ID 无效", ErrSystemUserInvalid)
	}
	return nil
}
