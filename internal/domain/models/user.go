package models

import (
	"net/mail"
	"strings"
	"time"
)

type User struct {
	ID           uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Username     string    `gorm:"column:username"`
	Email        string    `gorm:"column:email"`
	PasswordHash string    `gorm:"column:password_hash"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (User) TableName() string {
	return "users"
}

func (u User) Validate() error {
	if strings.TrimSpace(u.Username) == "" {
		return ErrInvalidUsername
	}

	if _, err := mail.ParseAddress(strings.TrimSpace(u.Email)); err != nil {
		return ErrInvalidEmail
	}

	if strings.TrimSpace(u.PasswordHash) == "" {
		return ErrInvalidPasswordHash
	}

	return nil
}
