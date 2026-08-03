package models

import (
	"strings"
	"time"
)

type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
)

type Task struct {
	ID          uint64       `gorm:"column:id;primaryKey;autoIncrement"`
	TeamID      uint64       `gorm:"column:team_id"`
	Title       string       `gorm:"column:title"`
	Description string       `gorm:"column:description"`
	Status      TaskStatus   `gorm:"column:status"`
	Priority    TaskPriority `gorm:"column:priority"`
	AssigneeID  *uint64      `gorm:"column:assignee_id"`
	CreatedBy   uint64       `gorm:"column:created_by"`
	DueAt       *time.Time   `gorm:"column:due_at"`
	CompletedAt *time.Time   `gorm:"column:completed_at"`
	CreatedAt   time.Time    `gorm:"column:created_at"`
	UpdatedAt   time.Time    `gorm:"column:updated_at"`
}

func (Task) TableName() string {
	return "tasks"
}

func (t Task) Validate() error {
	if t.TeamID == 0 {
		return ErrInvalidTeamID
	}

	if strings.TrimSpace(t.Title) == "" {
		return ErrInvalidTaskTitle
	}

	if t.CreatedBy == 0 {
		return ErrInvalidUserID
	}

	if t.AssigneeID != nil && *t.AssigneeID == 0 {
		return ErrInvalidUserID
	}

	if !validTaskStatus(t.Status) {
		return ErrInvalidTaskStatus
	}

	if !validTaskPriority(t.Priority) {
		return ErrInvalidTaskPriority
	}

	if t.Status == TaskStatusDone && t.CompletedAt == nil {
		return ErrInvalidTaskStatus
	}

	return nil
}

func validTaskStatus(status TaskStatus) bool {
	switch status {
	case TaskStatusTodo,
		TaskStatusInProgress,
		TaskStatusDone,
		TaskStatusCancelled:
		return true
	default:
		return false
	}
}

func validTaskPriority(priority TaskPriority) bool {
	switch priority {
	case TaskPriorityLow,
		TaskPriorityMedium,
		TaskPriorityHigh:
		return true
	default:
		return false
	}
}
