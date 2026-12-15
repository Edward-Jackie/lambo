package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthRepository struct{ *Repository }

func NewAuthRepository(repository *Repository) *AuthRepository { return &AuthRepository{repository} }

func (r *AuthRepository) FindAccount(ctx context.Context, username string) (*model.Account, error) {
	var account model.Account
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&account).Error
	return &account, err
}

func (r *AuthRepository) CreateAccount(ctx context.Context, account *model.Account) error {
	return r.withIAMLock(ctx, func(tx *gorm.DB) error {
		// 初始化可重复执行，只有登录账号已创建时才跳过，姓名被其他账号占用仍报错。
		err := checkAccountUnique(tx, 0, account.Username, account.RealName)
		if errors.Is(err, model.ErrUsernameExists) {
			return nil
		}
		if err != nil {
			return err
		}
		return tx.Create(account).Error
	})
}

func (r *AuthRepository) SaveSession(ctx context.Context, session *model.Session, authenticatedHash string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 与改密争用同一账号行，避免旧密码登录在撤销会话后才落库。
		var current model.Account
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "enabled", "password_hash").First(&current, session.AccountID).Error; err != nil {
			return err
		}
		if !current.Enabled || current.PasswordHash != authenticatedHash {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Where("expires_at <= ?", time.Now().UTC()).Delete(&model.Session{}).Error; err != nil {
			return err
		}
		return tx.Create(session).Error
	})
}

func (r *AuthRepository) SessionAccount(ctx context.Context, tokenHash string) (*model.Account, error) {
	var account model.Account
	err := r.db.WithContext(ctx).Table("lambo_accounts").Select("lambo_accounts.*").
		Joins("JOIN lambo_sessions ON lambo_sessions.account_id = lambo_accounts.id").
		Where("lambo_sessions.token_hash = ? AND lambo_sessions.expires_at > ? AND lambo_accounts.enabled = ?", tokenHash, time.Now().UTC(), true).
		Take(&account).Error
	if err == nil {
		err = loadAccess(r.db.WithContext(ctx), &account)
	}
	return &account, err
}

func (r *AuthRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	return r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&model.Session{}).Error
}
