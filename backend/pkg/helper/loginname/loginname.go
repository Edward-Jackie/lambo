// loginname 包统一初始化和用户管理写入的登录账号规则。
package loginname

import (
	"errors"
	"regexp"
)

var (
	ErrInvalid = errors.New("登录账号须以英文字母开头，只能包含英文字母、数字、下划线和短横线，长度为 1 至 64 个字符")
	pattern    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)
)

// Validate 校验调用方已去除首尾空白的登录账号，登录时仍按原值查找历史账号。
func Validate(name string) error {
	if !pattern.MatchString(name) {
		return ErrInvalid
	}
	return nil
}
