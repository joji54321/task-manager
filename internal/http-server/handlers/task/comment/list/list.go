package list

import (
	"context"
	"errors"
	"net/http"
	"taskmanager/internal/domain/models"
	taskhandler "taskmanager/internal/http-server/handlers/task"
	"taskmanager/internal/http-server/middleware"
	"taskmanager/internal/lib/logger"
	taskservice "taskmanager/internal/services/task"
	"taskmanager/internal/storage"
	"time"

	"github.com/gin-gonic/gin"
)

type Task interface {
	ListComments(ctx context.Context, in taskservice.ListCommentsInput) ([]models.TaskComment, error)
}

type response struct {
	Items []commentResponse `json:"items"`
}

type commentResponse struct {
	ID        uint64    `json:"id"`
	TaskID    uint64    `json:"task_id"`
	UserID    uint64    `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func New(log logger.Logger, tasks Task) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.task.comment.list"

		userID, ok := middleware.UserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, taskhandler.ErrorResponse{Error: "unauthorized"})
			return
		}

		taskID, err := taskhandler.ParseID(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, taskhandler.ErrorResponse{Error: "invalid task id"})
			return
		}

		items, err := tasks.ListComments(c.Request.Context(), taskservice.ListCommentsInput{
			UserID:     userID,
			TaskID:     taskID,
			Pagination: taskhandler.ParsePagination(c),
		})
		if errors.Is(err, taskservice.ErrForbidden) {
			c.JSON(http.StatusForbidden, taskhandler.ErrorResponse{Error: "forbidden"})
			return
		}
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, taskhandler.ErrorResponse{Error: "task not found"})
			return
		}
		if err != nil {
			if log != nil {
				log.Error("list task comments failed", "op", op, "user_id", userID, "task_id", taskID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, taskhandler.ErrorResponse{Error: "internal error"})
			return
		}

		result := make([]commentResponse, 0, len(items))
		for _, item := range items {
			result = append(result, commentResponse{
				ID:        item.ID,
				TaskID:    item.TaskID,
				UserID:    item.UserID,
				Body:      item.Body,
				CreatedAt: item.CreatedAt,
				UpdatedAt: item.UpdatedAt,
			})
		}

		c.JSON(http.StatusOK, response{Items: result})
	}
}
