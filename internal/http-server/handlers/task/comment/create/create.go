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
	"taskmanager/internal/storage"
	"time"

	"github.com/gin-gonic/gin"
)

type Task interface {
	AddComment(ctx context.Context, in taskservice.AddCommentInput) (models.TaskComment, error)
}

type request struct {
	Body string `json:"body" binding:"required"`
}

type response struct {
	ID        uint64    `json:"id"`
	TaskID    uint64    `json:"task_id"`
	UserID    uint64    `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func New(log logger.Logger, tasks Task) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.task.comment.create"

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

		comment, err := tasks.AddComment(c.Request.Context(), taskservice.AddCommentInput{
			UserID: userID,
			TaskID: taskID,
			Body:   req.Body,
		})
		if errors.Is(err, models.ErrInvalidCommentBody) {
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
				log.Error("create task comment failed", "op", op, "user_id", userID, "task_id", taskID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, taskhandler.ErrorResponse{Error: "internal error"})
			return
		}

		c.JSON(http.StatusCreated, response{
			ID:        comment.ID,
			TaskID:    comment.TaskID,
			UserID:    comment.UserID,
			Body:      comment.Body,
			CreatedAt: comment.CreatedAt,
			UpdatedAt: comment.UpdatedAt,
		})
	}
}
