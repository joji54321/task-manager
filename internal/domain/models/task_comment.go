package models

import (
	"strings"
	"time"
)

type TaskComment struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	TaskID    uint64    `gorm:"column:task_id"`
	UserID    uint64    `gorm:"column:user_id"`
	Body      string    `gorm:"column:body"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (TaskComment) TableName() string {
	return "task_comments"
}

func (c TaskComment) Validate() error {
	if c.TaskID == 0 {
		return ErrInvalidTaskID
	}

	if c.UserID == 0 {
		return ErrInvalidUserID
	}

	if strings.TrimSpace(c.Body) == "" {
		return ErrInvalidCommentBody
	}

	return nil
}
