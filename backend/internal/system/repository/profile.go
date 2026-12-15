package repository

import (
	"context"
	"errors"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *AuthRepository) Profile(ctx context.Context, id uint64) (model.AccountProfile, error) {
	var profile model.AccountProfile
	err := r.db.WithContext(ctx).Where("account_id=?", id).Take(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	}
	return profile, err
}

func (r *AuthRepository) SaveProfile(ctx context.Context, name string, p model.AccountProfile) error {
	return r.withIAMLock(ctx, func(tx *gorm.DB) error {
		if err := checkAccountUnique(tx, p.AccountID, "", name); err != nil {
			return err
		}
		result := tx.Model(&model.Account{}).Where("id=? AND enabled=?", p.AccountID, true).Update("real_name", name)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return model.ErrIAMForbidden
		}
		return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "account_id"}}, DoUpdates: clause.AssignmentColumns([]string{"email", "introduction", "avatar"})}).Create(&p).Error
	})
}

func (r *AuthRepository) ChangeOwnPassword(ctx context.Context, id uint64, previous, hash string) error {
	return r.withIAMLock(ctx, func(tx *gorm.DB) error {
		result := tx.Model(&model.Account{}).Where("id=? AND password_hash=? AND enabled=?", id, previous, true).Update("password_hash", hash)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return model.ErrIAMConflict
		}
		return revokeAccount(tx, id)
	})
}
