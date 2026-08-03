package invalidassignees

import (
	"context"
	"net/http"
	"taskmanager/internal/domain/models"
	reporthandler "taskmanager/internal/http-server/handlers/report"
	"taskmanager/internal/lib/logger"

	"github.com/gin-gonic/gin"
)

type Report interface {
	FindTasksWithInvalidAssignees(ctx context.Context) ([]models.InvalidAssigneeTask, error)
}

type response struct {
	Items []reporthandler.InvalidAssigneeTaskResponse `json:"items"`
}

func New(log logger.Logger, reports Report) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.report.invalidassignees"

		items, err := reports.FindTasksWithInvalidAssignees(c.Request.Context())
		if err != nil {
			if log != nil {
				log.Error("find invalid assignees report failed", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, reporthandler.ErrorResponse{Error: "internal error"})
			return
		}

		result := make([]reporthandler.InvalidAssigneeTaskResponse, 0, len(items))
		for _, item := range items {
			result = append(result, reporthandler.InvalidAssigneeTaskToResponse(item))
		}

		c.JSON(http.StatusOK, response{Items: result})
	}
}
