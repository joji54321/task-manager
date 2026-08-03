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

	"github.com/gin-gonic/gin"
)

type Task interface {
	List(ctx context.Context, in taskservice.ListInput) ([]models.Task, error)
}

type response struct {
	Items []taskhandler.Response `json:"items"`
}

func New(log logger.Logger, tasks Task) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.task.list"

		userID, ok := middleware.UserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, taskhandler.ErrorResponse{Error: "unauthorized"})
			return
		}

		teamID, err := taskhandler.ParseUint64Query(c.Query("team_id"))
		if err != nil || teamID == nil {
			c.JSON(http.StatusBadRequest, taskhandler.ErrorResponse{Error: "invalid team id"})
			return
		}

		status, err := taskhandler.ParseTaskStatus(c.Query("status"))
		if err != nil {
			c.JSON(http.StatusBadRequest, taskhandler.ErrorResponse{Error: "invalid task status"})
			return
		}

		assigneeID, err := taskhandler.ParseUint64Query(c.Query("assignee_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, taskhandler.ErrorResponse{Error: "invalid assignee id"})
			return
		}

		items, err := tasks.List(c.Request.Context(), taskservice.ListInput{
			UserID:     userID,
			TeamID:     *teamID,
			Status:     status,
			AssigneeID: assigneeID,
			Pagination: taskhandler.ParsePagination(c),
		})
		if errors.Is(err, taskservice.ErrForbidden) {
			c.JSON(http.StatusForbidden, taskhandler.ErrorResponse{Error: "forbidden"})
			return
		}
		if err != nil {
			if log != nil {
				log.Error("list tasks failed", "op", op, "user_id", userID, "team_id", *teamID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, taskhandler.ErrorResponse{Error: "internal error"})
			return
		}

		result := make([]taskhandler.Response, 0, len(items))
		for _, task := range items {
			result = append(result, taskhandler.ToResponse(task))
		}

		c.JSON(http.StatusOK, response{Items: result})
	}
}
