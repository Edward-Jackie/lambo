// request 包封装 HTTP 请求解析，字段写入权限和业务约束由模块决定。
package request

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// JSONFields 只接受一个 JSON 对象，按调用方的字节上限读取，保留 413 所需的错误类型。
// 调用方按精确字段名绑定可编辑属性，区分缺省、显式 null 和合法零值。
func JSONFields(ctx *gin.Context, limit int64, invalid error) (map[string]json.RawMessage, error) {
	if ctx.ContentType() != "application/json" {
		return nil, invalid
	}
	decoder := json.NewDecoder(http.MaxBytesReader(ctx.Writer, ctx.Request.Body, limit))
	var fields map[string]json.RawMessage
	if err := decoder.Decode(&fields); err != nil {
		return nil, jsonError(err, invalid)
	}
	if fields == nil {
		return nil, invalid
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, jsonError(err, invalid)
	}
	return fields, nil
}

func jsonError(err, invalid error) error {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		return err
	}
	return invalid
}

// UintID 解析十进制路径参数；零值、安全整数上限等由模块的既有校验器决定。
func UintID(raw string, invalid error, validate func(uint64) error) (uint64, error) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: ID 无效", invalid)
	}
	return id, validate(id)
}
