package history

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
	ListHistory(ctx context.Context, in taskservice.ListHistoryInput) ([]models.TaskHistory, error)
}

type response struct {
	Items []historyResponse `json:"items"`
}

type historyResponse struct {
	ID        uint64    `json:"id"`
	TaskID    uint64    `json:"task_id"`
	ChangedBy uint64    `json:"changed_by"`
	FieldName string    `json:"field_name"`
	OldValue  *string   `json:"old_value"`
	NewValue  *string   `json:"new_value"`
	CreatedAt time.Time `json:"created_at"`
}

func New(log logger.Logger, tasks Task) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.task.history"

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

		items, err := tasks.ListHistory(c.Request.Context(), taskservice.ListHistoryInput{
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
				log.Error("list task history failed", "op", op, "user_id", userID, "task_id", taskID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, taskhandler.ErrorResponse{Error: "internal error"})
			return
		}

		result := make([]historyResponse, 0, len(items))
		for _, item := range items {
			result = append(result, historyResponse{
				ID:        item.ID,
				TaskID:    item.TaskID,
				ChangedBy: item.ChangedBy,
				FieldName: item.FieldName,
				OldValue:  item.OldValue,
				NewValue:  item.NewValue,
				CreatedAt: item.CreatedAt,
			})
		}

		c.JSON(http.StatusOK, response{Items: result})
	}
}
