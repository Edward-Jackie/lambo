// password 包统一账号密码的长度校验、摘要生成与验证。
package password

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	minLength      = 8
	bcryptLimit    = 72
	longHashPrefix = "sha256:"
)

func Validate(value string) error {
	if utf8.RuneCountInString(value) < minLength {
		return fmt.Errorf("密码至少需要 %d 个字符", minLength)
	}
	return nil
}

// bcrypt 最多接收 72 字节。超长密码先对完整输入计算摘要，并标记存储格式，
// 避免截断或将摘要文本本身当作密码。普通密码继续兼容原有 bcrypt 记录。
func bcryptInput(value string) ([]byte, bool) {
	if len(value) <= bcryptLimit {
		return []byte(value), false
	}
	sum := sha256.Sum256([]byte(value))
	return base64.RawStdEncoding.AppendEncode(nil, sum[:]), true
}

func Hash(value string) (string, error) {
	input, long := bcryptInput(value)
	hash, err := bcrypt.GenerateFromPassword(input, bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	if long {
		return longHashPrefix + string(hash), nil
	}
	return string(hash), nil
}

func Matches(stored, value string) bool {
	input, long := bcryptInput(value)
	hash, marked := strings.CutPrefix(stored, longHashPrefix)
	return bcrypt.CompareHashAndPassword([]byte(hash), input) == nil && marked == long
}
