package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image/jpeg"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/password"
)

func (s *AuthService) Profile(ctx context.Context, id uint64) (model.AccountProfile, error) {
	return s.repository.Profile(ctx, id)
}

func (s *AuthService) SaveProfile(ctx context.Context, id, version uint64, name string, p model.AccountProfile) error {
	name = strings.TrimSpace(name)
	p.Email = strings.TrimSpace(p.Email)
	if name == "" || utf8.RuneCountInString(name) > 64 || len(p.Email) > 254 || utf8.RuneCountInString(p.Introduction) > 500 {
		return fmt.Errorf("%w：请检查姓名、邮箱或简介长度", model.ErrIAMInvalid)
	}
	if p.Email != "" {
		a, e := mail.ParseAddress(p.Email)
		if e != nil || a.Address != p.Email {
			return fmt.Errorf("%w：邮箱格式无效", model.ErrIAMInvalid)
		}
	}
	if p.Avatar != "" {
		raw, ok := strings.CutPrefix(p.Avatar, "data:image/jpeg;base64,")
		data, err := base64.StdEncoding.DecodeString(raw)
		if !ok || err != nil || len(p.Avatar) > 60000 {
			return fmt.Errorf("%w：头像格式或大小无效", model.ErrIAMInvalid)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width > 256 || cfg.Height > 256 {
			return fmt.Errorf("%w：头像尺寸无效", model.ErrIAMInvalid)
		}
		if _, err = jpeg.Decode(bytes.NewReader(data)); err != nil {
			return fmt.Errorf("%w：头像数据损坏", model.ErrIAMInvalid)
		}
	}
	p.AccountID = id
	return s.repository.SaveProfile(ctx, version, name, p)
}

func (s *AuthService) ChangeOwnPassword(ctx context.Context, a *model.Account, old, next string) error {
	if !password.Matches(a.PasswordHash, old) {
		return fmt.Errorf("%w：旧密码不正确", model.ErrIAMInvalid)
	}
	hash, err := hashAccountPassword(next)
	if err != nil {
		return err
	}
	return s.repository.ChangeOwnPassword(ctx, a.ID, a.PasswordHash, hash)
}
