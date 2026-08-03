package topcreators

import (
	"context"
	"net/http"
	"taskmanager/internal/domain/models"
	reporthandler "taskmanager/internal/http-server/handlers/report"
	"taskmanager/internal/lib/logger"

	"github.com/gin-gonic/gin"
)

type Report interface {
	GetTopTaskCreatorsByTeam(ctx context.Context) ([]models.TeamTopCreator, error)
}

type response struct {
	Items []reporthandler.TeamTopCreatorResponse `json:"items"`
}

func New(log logger.Logger, reports Report) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.report.topcreators"

		items, err := reports.GetTopTaskCreatorsByTeam(c.Request.Context())
		if err != nil {
			if log != nil {
				log.Error("get top task creators report failed", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, reporthandler.ErrorResponse{Error: "internal error"})
			return
		}

		result := make([]reporthandler.TeamTopCreatorResponse, 0, len(items))
		for _, item := range items {
			result = append(result, reporthandler.TeamTopCreatorToResponse(item))
		}

		c.JSON(http.StatusOK, response{Items: result})
	}
}
