package get

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/middleware"
	"taskmanager/internal/lib/logger"
	teamservice "taskmanager/internal/services/team"
	"taskmanager/internal/storage"
	"time"

	"github.com/gin-gonic/gin"
)

type Team interface {
	Get(ctx context.Context, in teamservice.GetInput) (models.Team, error)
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
		const op = "handlers.team.get"

		userID, ok := middleware.UserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
			return
		}

		teamID, err := parseID(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid team id"})
			return
		}

		team, err := teams.Get(c.Request.Context(), teamservice.GetInput{
			UserID: userID,
			TeamID: teamID,
		})
		if errors.Is(err, teamservice.ErrForbidden) {
			c.JSON(http.StatusForbidden, errorResponse{Error: "forbidden"})
			return
		}
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, errorResponse{Error: "team not found"})
			return
		}
		if err != nil {
			if log != nil {
				log.Error("get team failed", "op", op, "user_id", userID, "team_id", teamID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		c.JSON(http.StatusOK, toResponse(team))
	}
}

func parseID(value string) (uint64, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, models.ErrInvalidTeamID
	}

	return id, nil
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
