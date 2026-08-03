package models

import (
	"strings"
	"time"
)

type Team struct {
	ID          uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Name        string    `gorm:"column:name"`
	Description string    `gorm:"column:description"`
	CreatedBy   uint64    `gorm:"column:created_by"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (Team) TableName() string {
	return "teams"
}

func (t Team) Validate() error {
	if strings.TrimSpace(t.Name) == "" {
		return ErrInvalidTeamName
	}

	if t.CreatedBy == 0 {
		return ErrInvalidUserID
	}

	return nil
}
