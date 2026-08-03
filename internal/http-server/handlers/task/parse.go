package task

import (
	"strconv"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"

	"github.com/gin-gonic/gin"
)

func ParseID(value string) (uint64, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, models.ErrInvalidTaskID
	}

	return id, nil
}

func ParsePagination(c *gin.Context) repository.Pagination {
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))

	return repository.Pagination{
		Limit:  limit,
		Offset: offset,
	}.Normalize()
}

func ParseTaskStatus(value string) (*models.TaskStatus, error) {
	if value == "" {
		return nil, nil
	}

	status := models.TaskStatus(value)
	switch status {
	case models.TaskStatusTodo,
		models.TaskStatusInProgress,
		models.TaskStatusDone,
		models.TaskStatusCancelled:
		return &status, nil
	default:
		return nil, models.ErrInvalidTaskStatus
	}
}

func ParseUint64Query(value string) (*uint64, error) {
	if value == "" {
		return nil, nil
	}

	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return nil, models.ErrInvalidUserID
	}

	return &id, nil
}
