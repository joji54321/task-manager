package repository

import (
	"context"
	"taskmanager/internal/domain/models"
)

type UserRepository interface {
	Create(
		ctx context.Context,
		user models.User,
	) (models.User, error)

	GetByID(
		ctx context.Context,
		userID uint64,
	) (models.User, error)

	GetByUsername(
		ctx context.Context,
		username string,
	) (models.User, error)

	GetByEmail(
		ctx context.Context,
		email string,
	) (models.User, error)
}
