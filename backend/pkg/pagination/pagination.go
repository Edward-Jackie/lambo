// pagination 包统一列表参数的边界及数据库分页方式。
package pagination

import (
	"fmt"

	"gorm.io/gorm"
)

const (
	DefaultSize = 20
	MaxSize     = 100
	MaxPage     = 1000000
)

// Validate 保留模块的参数错误类型，调用方可用 errors.Is 判定。
func Validate(page, size int, invalid error) error {
	if page < 1 || page > MaxPage {
		return fmt.Errorf("%w: page 超出范围", invalid)
	}
	if size < 1 || size > MaxSize {
		return fmt.Errorf("%w: pageSize 超出范围", invalid)
	}
	return nil
}

// Scope 作用于已校验参数的明细查询；总数查询在分页前执行。
func Scope(page, size int) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset((page - 1) * size).Limit(size)
	}
}
