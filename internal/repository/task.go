package repository

import (
	"context"
	"taskmanager/internal/domain/models"
)

type TaskRepository interface {
	Create(
		ctx context.Context,
		task models.Task,
	) (models.Task, error)

	GetByID(
		ctx context.Context,
		taskID uint64,
	) (models.Task, error)

	List(
		ctx context.Context,
		teamID uint64,
		status *models.TaskStatus,
		assigneeID *uint64,
		pagination Pagination,
	) ([]models.Task, error)

	Update(
		ctx context.Context,
		task models.Task,
	) (models.Task, error)
}

type TaskHistoryRepository interface {
	CreateHistory(
		ctx context.Context,
		history models.TaskHistory,
	) (models.TaskHistory, error)

	ListHistory(
		ctx context.Context,
		taskID uint64,
		pagination Pagination,
	) ([]models.TaskHistory, error)
}

type TaskCommentRepository interface {
	CreateComment(
		ctx context.Context,
		comment models.TaskComment,
	) (models.TaskComment, error)

	ListComments(
		ctx context.Context,
		taskID uint64,
		pagination Pagination,
	) ([]models.TaskComment, error)
}
