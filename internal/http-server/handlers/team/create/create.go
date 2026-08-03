package create

import (
	"context"
	"errors"
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/middleware"
	"taskmanager/internal/lib/logger"
	teamservice "taskmanager/internal/services/team"
	"time"

	"github.com/gin-gonic/gin"
)

type Team interface {
	Create(ctx context.Context, in teamservice.CreateInput) (models.Team, error)
}

type request struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type response struct {
	ID          uint64    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedBy   uint64    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func New(log logger.Logger, teams Team) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.team.create"

		userID, ok := middleware.UserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
			return
		}

		var req request
		if err := c.ShouldBindJSON(&req); err != nil {
			if log != nil {
				log.Debug("invalid request", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid request"})
			return
		}

		team, err := teams.Create(c.Request.Context(), teamservice.CreateInput{
			UserID:      userID,
			Name:        req.Name,
			Description: req.Description,
		})
		if errors.Is(err, models.ErrInvalidTeamName) ||
			errors.Is(err, models.ErrInvalidUserID) {
			c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		if err != nil {
			if log != nil {
				log.Error("create team failed", "op", op, "user_id", userID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		if log != nil {
			log.Info("team created", "op", op, "team_id", team.ID, "user_id", userID)
		}

		c.JSON(http.StatusCreated, toResponse(team))
	}
}

func toResponse(team models.Team) response {
	return response{
		ID:          team.ID,
		Name:        team.Name,
		Description: team.Description,
		CreatedBy:   team.CreatedBy,
		CreatedAt:   team.CreatedAt,
		UpdatedAt:   team.UpdatedAt,
	}
}
