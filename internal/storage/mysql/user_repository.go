package mysql

import (
	"context"
	"errors"
	"fmt"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"taskmanager/internal/storage"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

var _ repository.UserRepository = (*UserRepository)(nil)

func (r *UserRepository) Create(
	ctx context.Context,
	user models.User,
) (models.User, error) {
	if err := dbWithContext(ctx, r.db).Create(&user).Error; err != nil {
		return models.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetByID(
	ctx context.Context,
	userID uint64,
) (models.User, error) {
	var user models.User

	err := dbWithContext(ctx, r.db).
		First(&user, userID).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, storage.ErrNotFound
	}

	if err != nil {
		return models.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetByUsername(
	ctx context.Context,
	username string,
) (models.User, error) {
	var user models.User

	err := dbWithContext(ctx, r.db).
		Where("username = ?", username).
		First(&user).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, storage.ErrNotFound
	}

	if err != nil {
		return models.User{}, fmt.Errorf(
			"get user by username: %w",
			err,
		)
	}

	return user, nil
}

func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (models.User, error) {
	var user models.User

	err := dbWithContext(ctx, r.db).
		Where("email = ?", email).
		First(&user).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, storage.ErrNotFound
	}

	if err != nil {
		return models.User{}, fmt.Errorf(
			"get user by email: %w",
			err,
		)
	}

	return user, nil
}
