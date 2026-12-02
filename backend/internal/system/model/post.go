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
	SystemPostDefaultPageSize = pagination.DefaultSize
	SystemPostMaxPageSize     = pagination.MaxSize
	SystemPostMaxPage         = pagination.MaxPage
)

var (
	ErrSystemPostInvalid  = errors.New("参数无效")
	ErrSystemPostNotFound = errors.New("记录不存在")
)

// SystemPost 是岗位；编码全局唯一，账号与岗位通过 system_account_posts 多对多关联。
type SystemPost struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	Code      string    `json:"code" gorm:"column:code;not null;size:64;uniqueIndex"`
	Name      string    `json:"name" gorm:"column:name;not null;size:64;index"`
	Sort      int       `json:"sort" gorm:"column:sort;not null;default:0"`
	Enabled   bool      `json:"enabled" gorm:"column:enabled;not null;index"`
	Remark    *string   `json:"remark,omitempty" gorm:"column:remark;size:500"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (*SystemPost) TableName() string { return "system_post" }

// AccountPost 是账号与岗位的多对多关联表。
type AccountPost struct {
	AccountID uint64 `gorm:"primaryKey;not null"`
	PostID    uint64 `gorm:"primaryKey;not null;index"`
}

func (AccountPost) TableName() string { return "system_account_posts" }

// SystemPostPayload 仅接收可编辑字段；指针区分缺省与合法零值。
type SystemPostPayload struct {
	Code    *string `json:"code"`
	Name    *string `json:"name"`
	Sort    *int    `json:"sort"`
	Enabled *bool   `json:"enabled"`
	Remark  *string `json:"remark"`
}

type SystemPostQuery struct {
	Page     int     `form:"page"`
	PageSize int     `form:"pageSize"`
	Code     *string `form:"code"`
	Name     *string `form:"name"`
	Enabled  *bool   `form:"enabled"`
}

type SystemPostPage struct {
	Items []SystemPost `json:"items"`
	Total int64        `json:"total"`
}

func (p *SystemPostPayload) ApplyDefaults() {
	if p.Sort == nil {
		value := 0
		p.Sort = &value
	}
	if p.Enabled == nil {
		value := true
		p.Enabled = &value
	}
}

func (p *SystemPostPayload) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrSystemPostInvalid, message) }
	if p == nil {
		return invalid("缺少请求体")
	}
	if p.Code == nil {
		return invalid("请提供岗位编码")
	} else {
		value := strings.TrimSpace(*p.Code)
		p.Code = &value
		if value == "" {
			return invalid("请输入岗位编码")
		}
		if len(utf16.Encode([]rune(value))) > 64 {
			return invalid("岗位编码超出最大长度")
		}
	}
	if p.Name == nil {
		return invalid("请提供岗位名称")
	} else {
		value := strings.TrimSpace(*p.Name)
		p.Name = &value
		if value == "" {
			return invalid("请输入岗位名称")
		}
		if len(utf16.Encode([]rune(value))) > 64 {
			return invalid("岗位名称超出最大长度")
		}
	}
	if p.Sort == nil {
		return invalid("请提供排序")
	} else if *p.Sort < 0 || *p.Sort > 1000000000 {
		return invalid("排序必须是 0—1000000000 的整数")
	}
	if p.Enabled == nil {
		return invalid("请提供状态")
	}
	if p.Remark != nil && len(utf16.Encode([]rune(*p.Remark))) > 500 {
		return invalid("备注超出最大长度")
	}
	return nil
}

func (q *SystemPostQuery) Validate() error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ErrSystemPostInvalid, message) }
	if q == nil {
		return invalid("缺少查询参数")
	}
	if err := pagination.Validate(q.Page, q.PageSize, ErrSystemPostInvalid); err != nil {
		return err
	}
	if q.Code != nil {
		value := strings.TrimSpace(*q.Code)
		q.Code = &value
		if value == "" {
			return invalid("请输入岗位编码")
		}
		if len(utf16.Encode([]rune(value))) > 64 {
			return invalid("岗位编码超出最大长度")
		}
	}
	if q.Name != nil {
		value := strings.TrimSpace(*q.Name)
		q.Name = &value
		if value == "" {
			return invalid("请输入岗位名称")
		}
		if len(utf16.Encode([]rune(value))) > 64 {
			return invalid("岗位名称超出最大长度")
		}
	}
	return nil
}

func ValidateSystemPostID(id uint64) error {
	if id == 0 || id > 9007199254740991 {
		return fmt.Errorf("%w: ID 无效", ErrSystemPostInvalid)
	}
	return nil
}
