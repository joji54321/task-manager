package repository

import (
	"context"
	"taskmanager/internal/domain/models"
)

type ReportRepository interface {
	GetTeamStats(
		ctx context.Context,
	) ([]models.TeamStats, error)

	GetTopTaskCreatorsByTeam(
		ctx context.Context,
	) ([]models.TeamTopCreator, error)

	FindTasksWithInvalidAssignees(
		ctx context.Context,
	) ([]models.InvalidAssigneeTask, error)
}
