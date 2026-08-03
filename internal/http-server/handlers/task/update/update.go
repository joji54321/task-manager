package update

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
	Update(ctx context.Context, in taskservice.UpdateInput) (models.Task, error)
}

type request struct {
	Title       string              `json:"title" binding:"required"`
	Description string              `json:"description"`
	Status      models.TaskStatus   `json:"status" binding:"required"`
	Priority    models.TaskPriority `json:"priority" binding:"required"`
	AssigneeID  *uint64             `json:"assignee_id"`
	DueAt       *time.Time          `json:"due_at"`
}

func New(log logger.Logger, tasks Task) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.task.update"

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

		var req request
		if err := c.ShouldBindJSON(&req); err != nil {
			if log != nil {
				log.Debug("invalid request", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusBadRequest, taskhandler.ErrorResponse{Error: "invalid request"})
			return
		}

		task, err := tasks.Update(c.Request.Context(), taskservice.UpdateInput{
			UserID:      userID,
			TaskID:      taskID,
			Title:       req.Title,
			Description: req.Description,
			Status:      req.Status,
			Priority:    req.Priority,
			AssigneeID:  req.AssigneeID,
			DueAt:       req.DueAt,
		})
		if isValidationError(err) {
			c.JSON(http.StatusBadRequest, taskhandler.ErrorResponse{Error: err.Error()})
			return
		}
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
				log.Error("update task failed", "op", op, "user_id", userID, "task_id", taskID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, taskhandler.ErrorResponse{Error: "internal error"})
			return
		}

		c.JSON(http.StatusOK, taskhandler.ToResponse(task))
	}
}

func isValidationError(err error) bool {
	return errors.Is(err, models.ErrInvalidTaskTitle) ||
		errors.Is(err, models.ErrInvalidUserID) ||
		errors.Is(err, models.ErrInvalidTaskStatus) ||
		errors.Is(err, models.ErrInvalidTaskPriority)
}
