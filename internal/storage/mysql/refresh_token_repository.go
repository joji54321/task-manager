package mysql

import (
	"context"
	"errors"
	"fmt"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"taskmanager/internal/storage"
	"time"

	"gorm.io/gorm"
)

type RefreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{
		db: db,
	}
}

var _ repository.RefreshTokenRepository = (*RefreshTokenRepository)(nil)

func (r *RefreshTokenRepository) Create(
	ctx context.Context,
	token models.RefreshToken,
) (models.RefreshToken, error) {

	if err := dbWithContext(ctx, r.db).Create(&token).Error; err != nil {
		return models.RefreshToken{},
			fmt.Errorf("create refresh token: %w", err)
	}

	return token, nil
}

func (r *RefreshTokenRepository) GetByID(
	ctx context.Context,
	tokenID uint64,
) (models.RefreshToken, error) {
	var token models.RefreshToken

	err := dbWithContext(ctx, r.db).
		First(&token, tokenID).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.RefreshToken{}, storage.ErrNotFound
	}

	if err != nil {
		return models.RefreshToken{},
			fmt.Errorf("get refresh token: %w", err)
	}

	return token, nil
}

func (r *RefreshTokenRepository) GetByHash(
	ctx context.Context,
	tokenHash string,
) (models.RefreshToken, error) {
	var token models.RefreshToken

	err := dbWithContext(ctx, r.db).
		Where("token_hash = ?", tokenHash).
		First(&token).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.RefreshToken{}, storage.ErrNotFound
	}

	if err != nil {
		return models.RefreshToken{},
			fmt.Errorf("get refresh token by hash: %w", err)
	}

	return token, nil
}

func (r *RefreshTokenRepository) Revoke(
	ctx context.Context,
	tokenID uint64,
) error {
	result := dbWithContext(ctx, r.db).
		Model(&models.RefreshToken{}).
		Where("id = ?", tokenID).
		Update("revoked_at", time.Now())

	if result.Error != nil {
		return fmt.Errorf(
			"revoke refresh token: %w",
			result.Error,
		)
	}

	if result.RowsAffected == 0 {
		return storage.ErrNotFound
	}

	return nil
}

func (r *RefreshTokenRepository) RevokeAllByUserID(
	ctx context.Context,
	userID uint64,
) error {
	err := dbWithContext(ctx, r.db).
		Model(&models.RefreshToken{}).
		Where(
			"user_id = ? AND revoked_at IS NULL",
			userID,
		).
		Update("revoked_at", time.Now()).
		Error

	if err != nil {
		return fmt.Errorf(
			"revoke user refresh tokens: %w",
			err,
		)
	}

	return nil
}
