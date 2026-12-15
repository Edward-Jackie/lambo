package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/request"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// readObject 校验完整对象和字段白名单，拒绝隐式修改账号、角色和归属。
func readObject(ctx *gin.Context, limit int64, dest any, keys ...string) error {
	invalid := fmt.Errorf("%w：请求字段无效", model.ErrIAMInvalid)
	fields, err := request.JSONFields(ctx, limit, invalid)
	if err != nil {
		return err
	}
	if len(fields) != len(keys) {
		return invalid
	}
	for _, key := range keys {
		v, ok := fields[key]
		if !ok || string(v) == "null" {
			return invalid
		}
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	if json.Unmarshal(data, dest) != nil {
		return invalid
	}
	return nil
}

func (h *Handler) actionError(ctx *gin.Context, err error) {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		resp.HandleError(ctx, 413, 1, "请求内容过大", nil)
		return
	}
	if h.handleIAMError(ctx, err) {
		return
	}
	h.logger.WithContext(ctx).Sugar().Errorf("处理 %s 失败：%v", ctx.FullPath(), err)
	resp.HandleError(ctx, 500, 1, "操作失败，请稍后重试", nil)
}

func (h *AuthHandler) saveProfile(ctx *gin.Context) {
	var p struct {
		RealName string
		Version  uint64
		model.AccountProfile
	}
	err := readObject(ctx, 70000, &p, "realName", "email", "introduction", "avatar", "version")
	if err == nil && p.Version == 0 {
		err = fmt.Errorf("%w：请提供有效的资料版本", model.ErrIAMInvalid)
	}
	if err == nil {
		err = h.auth.SaveProfile(ctx.Request.Context(), currentAccount(ctx).ID, p.Version, p.RealName, p.AccountProfile)
	}
	if err != nil {
		h.actionError(ctx, err)
		return
	}
	h.logger.Info("保存本人资料", zap.Uint64("accountID", currentAccount(ctx).ID))
	resp.HandleSuccess(ctx, nil)
}

func (h *AuthHandler) changePassword(ctx *gin.Context) {
	var p struct{ OldPassword, NewPassword string }
	err := readObject(ctx, systemUserMaxBodyBytes, &p, "oldPassword", "newPassword")
	if err == nil {
		err = h.auth.ChangeOwnPassword(ctx.Request.Context(), currentAccount(ctx), p.OldPassword, p.NewPassword)
	}
	if err != nil {
		h.actionError(ctx, err)
		return
	}
	h.logger.Info("本人改密并撤销会话", zap.Uint64("accountID", currentAccount(ctx).ID))
	resp.HandleSuccess(ctx, nil)
}
