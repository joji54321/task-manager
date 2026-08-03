package get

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

	"github.com/gin-gonic/gin"
)

type Task interface {
	Get(ctx context.Context, in taskservice.GetInput) (models.Task, error)
}

func New(log logger.Logger, tasks Task) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.task.get"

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

		task, err := tasks.Get(c.Request.Context(), taskservice.GetInput{
			UserID: userID,
			TaskID: taskID,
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
				log.Error("get task failed", "op", op, "user_id", userID, "task_id", taskID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, taskhandler.ErrorResponse{Error: "internal error"})
			return
		}

		c.JSON(http.StatusOK, taskhandler.ToResponse(task))
	}
}
