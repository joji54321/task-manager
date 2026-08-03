package models

import (
	"strings"
	"time"
)

type RefreshToken struct {
	ID        uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID    uint64     `gorm:"column:user_id"`
	TokenHash string     `gorm:"column:token_hash"`
	ExpiresAt time.Time  `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}

func (r RefreshToken) Validate() error {
	if r.UserID == 0 {
		return ErrInvalidUserID
	}

	if strings.TrimSpace(r.TokenHash) == "" {
		return ErrInvalidRefreshToken
	}

	if r.ExpiresAt.IsZero() {
		return ErrInvalidRefreshToken
	}

	return nil
}
