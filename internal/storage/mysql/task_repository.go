package mysql

import (
	"context"
	"errors"
	"fmt"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"taskmanager/internal/storage"

	"gorm.io/gorm"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{
		db: db,
	}
}

var _ repository.TaskRepository = (*TaskRepository)(nil)

func (r *TaskRepository) Create(
	ctx context.Context,
	task models.Task,
) (models.Task, error) {

	if err := dbWithContext(ctx, r.db).Create(&task).Error; err != nil {
		return models.Task{},
			fmt.Errorf("create task: %w", err)
	}

	return task, nil
}

func (r *TaskRepository) List(
	ctx context.Context,
	teamID uint64,
	status *models.TaskStatus,
	assigneeID *uint64,
	pagination repository.Pagination,
) ([]models.Task, error) {
	pagination = pagination.Normalize()

	var tasks []models.Task

	query := dbWithContext(ctx, r.db).
		Model(&models.Task{}).
		Where("team_id = ?", teamID)

	if status != nil {
		query = query.Where(
			"status = ?",
			*status,
		)
	}

	if assigneeID != nil {
		query = query.Where(
			"assignee_id = ?",
			*assigneeID,
		)
	}

	err := query.
		Order("id DESC").
		Limit(pagination.Limit).
		Offset(pagination.Offset).
		Find(&tasks).
		Error

	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}

	return tasks, nil
}

func (r *TaskRepository) GetByID(
	ctx context.Context,
	taskID uint64,
) (models.Task, error) {
	var task models.Task

	err := dbWithContext(ctx, r.db).
		First(&task, taskID).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Task{}, storage.ErrNotFound
	}

	if err != nil {
		return models.Task{},
			fmt.Errorf("get task by id: %w", err)
	}

	return task, nil
}

func (r *TaskRepository) Update(
	ctx context.Context,
	task models.Task,
) (models.Task, error) {
	db := dbWithContext(ctx, r.db)

	var existing models.Task
	err := db.
		Select("id").
		First(&existing, task.ID).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Task{}, storage.ErrNotFound
	}

	if err != nil {
		return models.Task{},
			fmt.Errorf("get task before update: %w", err)
	}

	if err := db.
		Model(&models.Task{}).
		Where("id = ?", task.ID).
		Select(
			"team_id",
			"title",
			"description",
			"status",
			"priority",
			"assignee_id",
			"created_by",
			"due_at",
			"completed_at",
			"updated_at",
		).
		Updates(&task).
		Error; err != nil {
		return models.Task{},
			fmt.Errorf("update task: %w", err)
	}

	return r.GetByID(ctx, task.ID)
}
