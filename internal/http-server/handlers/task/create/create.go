package create

import (
	"context"
	"errors"
	"net/http"
	"taskmanager/internal/domain/models"
	taskhandler "taskmanager/internal/http-server/handlers/task"
	"taskmanager/internal/http-server/middleware"
	"taskmanager/internal/lib/logger"
	taskservice "taskmanager/internal/services/task"
	"time"

	"github.com/gin-gonic/gin"
)

type Task interface {
	Create(ctx context.Context, in taskservice.CreateInput) (models.Task, error)
}

type request struct {
	TeamID      uint64              `json:"team_id" binding:"required"`
	Title       string              `json:"title" binding:"required"`
	Description string              `json:"description"`
	Status      models.TaskStatus   `json:"status"`
	Priority    models.TaskPriority `json:"priority"`
	AssigneeID  *uint64             `json:"assignee_id"`
	DueAt       *time.Time          `json:"due_at"`
}

func New(log logger.Logger, tasks Task) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.task.create"

		userID, ok := middleware.UserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, taskhandler.ErrorResponse{Error: "unauthorized"})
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

		task, err := tasks.Create(c.Request.Context(), taskservice.CreateInput{
			UserID:      userID,
			TeamID:      req.TeamID,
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
		if err != nil {
			if log != nil {
				log.Error("create task failed", "op", op, "user_id", userID, "team_id", req.TeamID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, taskhandler.ErrorResponse{Error: "internal error"})
			return
		}

		c.JSON(http.StatusCreated, taskhandler.ToResponse(task))
	}
}

func isValidationError(err error) bool {
	return errors.Is(err, models.ErrInvalidTeamID) ||
		errors.Is(err, models.ErrInvalidTaskTitle) ||
		errors.Is(err, models.ErrInvalidUserID) ||
		errors.Is(err, models.ErrInvalidTaskStatus) ||
		errors.Is(err, models.ErrInvalidTaskPriority)
}
