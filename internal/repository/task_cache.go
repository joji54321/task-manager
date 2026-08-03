package repository

import (
	"context"
	"taskmanager/internal/domain/models"
)

type TaskCache interface {
	GetTeamTasks(
		ctx context.Context,
		teamID uint64,
		status *models.TaskStatus,
		assigneeID *uint64,
		pagination Pagination,
	) ([]models.Task, bool, error)

	SetTeamTasks(
		ctx context.Context,
		teamID uint64,
		status *models.TaskStatus,
		assigneeID *uint64,
		pagination Pagination,
		tasks []models.Task,
	) error

	InvalidateTeamTasks(
		ctx context.Context,
		teamID uint64,
	) error
}
