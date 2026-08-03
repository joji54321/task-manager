package list

import (
	"context"
	"net/http"
	"strconv"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/middleware"
	"taskmanager/internal/lib/logger"
	"taskmanager/internal/repository"
	teamservice "taskmanager/internal/services/team"
	"time"

	"github.com/gin-gonic/gin"
)

type Team interface {
	ListByUserID(ctx context.Context, in teamservice.ListByUserIDInput) ([]models.Team, error)
}

type response struct {
	Items []teamResponse `json:"items"`
}

type teamResponse struct {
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
		const op = "handlers.team.list"

		userID, ok := middleware.UserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
			return
		}

		items, err := teams.ListByUserID(c.Request.Context(), teamservice.ListByUserIDInput{
			UserID:     userID,
			Pagination: paginationFromQuery(c),
		})
		if err != nil {
			if log != nil {
				log.Error("list teams failed", "op", op, "user_id", userID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		result := make([]teamResponse, 0, len(items))
		for _, team := range items {
			result = append(result, toResponse(team))
		}

		c.JSON(http.StatusOK, response{Items: result})
	}
}

func paginationFromQuery(c *gin.Context) repository.Pagination {
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))

	return repository.Pagination{
		Limit:  limit,
		Offset: offset,
	}.Normalize()
}

func toResponse(team models.Team) teamResponse {
	return teamResponse{
		ID:          team.ID,
		Name:        team.Name,
		Description: team.Description,
		CreatedBy:   team.CreatedBy,
		CreatedAt:   team.CreatedAt,
		UpdatedAt:   team.UpdatedAt,
	}
}
