package mysql

import (
	"context"
	"fmt"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"

	"gorm.io/gorm"
)

type TaskHistoryRepository struct {
	db *gorm.DB
}

func NewTaskHistoryRepository(db *gorm.DB) *TaskHistoryRepository {
	return &TaskHistoryRepository{
		db: db,
	}
}

var _ repository.TaskHistoryRepository = (*TaskHistoryRepository)(nil)

func (r *TaskHistoryRepository) CreateHistory(
	ctx context.Context,
	history models.TaskHistory,
) (models.TaskHistory, error) {
	if err := dbWithContext(ctx, r.db).
		Create(&history).
		Error; err != nil {
		return models.TaskHistory{},
			fmt.Errorf("create task history: %w", err)
	}

	return history, nil
}

func (r *TaskHistoryRepository) ListHistory(
	ctx context.Context,
	taskID uint64,
	pagination repository.Pagination,
) ([]models.TaskHistory, error) {
	pagination = pagination.Normalize()

	var history []models.TaskHistory

	err := dbWithContext(ctx, r.db).
		Where("task_id = ?", taskID).
		Order("created_at DESC").
		Limit(pagination.Limit).
		Offset(pagination.Offset).
		Find(&history).
		Error

	if err != nil {
		return nil, fmt.Errorf(
			"list task history: %w",
			err,
		)
	}

	return history, nil
}
