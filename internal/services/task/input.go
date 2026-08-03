package taskservice

import (
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"time"
)

type CreateInput struct {
	UserID      uint64
	TeamID      uint64
	Title       string
	Description string
	Status      models.TaskStatus
	Priority    models.TaskPriority
	AssigneeID  *uint64
	DueAt       *time.Time
}

type GetInput struct {
	UserID uint64
	TaskID uint64
}

type ListInput struct {
	UserID     uint64
	TeamID     uint64
	Status     *models.TaskStatus
	AssigneeID *uint64
	Pagination repository.Pagination
}

type UpdateInput struct {
	UserID      uint64
	TaskID      uint64
	Title       string
	Description string
	Status      models.TaskStatus
	Priority    models.TaskPriority
	AssigneeID  *uint64
	DueAt       *time.Time
}

type ListHistoryInput struct {
	UserID     uint64
	TaskID     uint64
	Pagination repository.Pagination
}

type AddCommentInput struct {
	UserID uint64
	TaskID uint64
	Body   string
}

type ListCommentsInput struct {
	UserID     uint64
	TaskID     uint64
	Pagination repository.Pagination
}
