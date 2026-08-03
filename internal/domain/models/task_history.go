package models

import (
	"errors"
	"strings"
	"time"
)

type TaskHistory struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	TaskID    uint64    `gorm:"column:task_id"`
	ChangedBy uint64    `gorm:"column:changed_by"`
	FieldName string    `gorm:"column:field_name"`
	OldValue  *string   `gorm:"column:old_value"`
	NewValue  *string   `gorm:"column:new_value"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (TaskHistory) TableName() string {
	return "task_history"
}

func (h TaskHistory) Validate() error {
	if h.TaskID == 0 {
		return ErrInvalidTaskID
	}

	if h.ChangedBy == 0 {
		return ErrInvalidUserID
	}

	if strings.TrimSpace(h.FieldName) == "" {
		return errors.New("invalid field name")
	}

	return nil
}
