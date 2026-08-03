package task

import (
	"taskmanager/internal/domain/models"
	"time"
)

type Response struct {
	ID          uint64              `json:"id"`
	TeamID      uint64              `json:"team_id"`
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Status      models.TaskStatus   `json:"status"`
	Priority    models.TaskPriority `json:"priority"`
	AssigneeID  *uint64             `json:"assignee_id"`
	CreatedBy   uint64              `json:"created_by"`
	DueAt       *time.Time          `json:"due_at"`
	CompletedAt *time.Time          `json:"completed_at"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

func ToResponse(task models.Task) Response {
	return Response{
		ID:          task.ID,
		TeamID:      task.TeamID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Priority:    task.Priority,
		AssigneeID:  task.AssigneeID,
		CreatedBy:   task.CreatedBy,
		DueAt:       task.DueAt,
		CompletedAt: task.CompletedAt,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

type ErrorResponse struct {
	Error string `json:"error"`
}
