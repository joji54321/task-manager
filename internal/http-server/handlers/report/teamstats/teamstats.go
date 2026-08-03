package teamstats

import (
	"context"
	"net/http"
	"taskmanager/internal/domain/models"
	reporthandler "taskmanager/internal/http-server/handlers/report"
	"taskmanager/internal/lib/logger"

	"github.com/gin-gonic/gin"
)

type Report interface {
	GetTeamStats(ctx context.Context) ([]models.TeamStats, error)
}

type response struct {
	Items []reporthandler.TeamStatsResponse `json:"items"`
}

func New(log logger.Logger, reports Report) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.report.teamstats"

		items, err := reports.GetTeamStats(c.Request.Context())
		if err != nil {
			if log != nil {
				log.Error("get team stats report failed", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, reporthandler.ErrorResponse{Error: "internal error"})
			return
		}

		result := make([]reporthandler.TeamStatsResponse, 0, len(items))
		for _, item := range items {
			result = append(result, reporthandler.TeamStatsToResponse(item))
		}

		c.JSON(http.StatusOK, response{Items: result})
	}
}
