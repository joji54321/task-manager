package repository

import (
	"context"
	"taskmanager/internal/domain/models"
)

type RefreshTokenRepository interface {
	Create(
		ctx context.Context,
		token models.RefreshToken,
	) (models.RefreshToken, error)

	GetByID(
		ctx context.Context,
		tokenID uint64,
	) (models.RefreshToken, error)

	GetByHash(
		ctx context.Context,
		tokenHash string,
	) (models.RefreshToken, error)

	Revoke(
		ctx context.Context,
		tokenID uint64,
	) error

	RevokeAllByUserID(
		ctx context.Context,
		userID uint64,
	) error
}
