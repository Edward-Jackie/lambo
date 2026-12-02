package repository

import (
	"errors"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// 只把唯一键和外键冲突映射成业务错误，其他约束和数据库故障原样上报。
func constraintError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return gorm.ErrDuplicatedKey
	}
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return gorm.ErrForeignKeyViolated
	}

	var postgres interface{ SQLState() string }
	if errors.As(err, &postgres) {
		switch postgres.SQLState() {
		case "23505":
			return gorm.ErrDuplicatedKey
		case "23503":
			return gorm.ErrForeignKeyViolated
		}
	}
	var my *mysql.MySQLError
	if errors.As(err, &my) {
		switch my.Number {
		case 1062:
			return gorm.ErrDuplicatedKey
		case 1451, 1452:
			return gorm.ErrForeignKeyViolated
		}
	}
	var sqlite interface{ Code() int }
	if errors.As(err, &sqlite) {
		switch sqlite.Code() {
		case 1555, 2067:
			return gorm.ErrDuplicatedKey
		case 787:
			return gorm.ErrForeignKeyViolated
		}
	}
	return nil
}
