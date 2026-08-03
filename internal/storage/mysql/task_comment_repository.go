package mysql

import (
	"context"
	"fmt"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"

	"gorm.io/gorm"
)

type TaskCommentRepository struct {
	db *gorm.DB
}

func NewTaskCommentRepository(db *gorm.DB) *TaskCommentRepository {
	return &TaskCommentRepository{
		db: db,
	}
}

var _ repository.TaskCommentRepository = (*TaskCommentRepository)(nil)

func (r *TaskCommentRepository) CreateComment(
	ctx context.Context,
	comment models.TaskComment,
) (models.TaskComment, error) {
	if err := dbWithContext(ctx, r.db).
		Create(&comment).
		Error; err != nil {
		return models.TaskComment{},
			fmt.Errorf("create task comment: %w", err)
	}

	return comment, nil
}

func (r *TaskCommentRepository) ListComments(
	ctx context.Context,
	taskID uint64,
	pagination repository.Pagination,
) ([]models.TaskComment, error) {
	pagination = pagination.Normalize()

	var comments []models.TaskComment

	err := dbWithContext(ctx, r.db).
		Where("task_id = ?", taskID).
		Order("created_at ASC").
		Limit(pagination.Limit).
		Offset(pagination.Offset).
		Find(&comments).
		Error

	if err != nil {
		return nil, fmt.Errorf(
			"list task comments: %w",
			err,
		)
	}

	return comments, nil
}
