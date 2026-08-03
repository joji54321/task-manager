package invite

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
	Invite(ctx context.Context, in teamservice.InviteInput) (models.TeamMember, error)
}

type request struct {
	UserID uint64          `json:"user_id" binding:"required"`
	Role   models.TeamRole `json:"role"`
}

type response struct {
	TeamID    uint64          `json:"team_id"`
	UserID    uint64          `json:"user_id"`
	Role      models.TeamRole `json:"role"`
	InvitedBy *uint64         `json:"invited_by"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func New(log logger.Logger, teams Team) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.team.invite"

		actorID, ok := middleware.UserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, errorResponse{Error: "unauthorized"})
			return
		}

		teamID, err := parseID(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid team id"})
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

		member, err := teams.Invite(c.Request.Context(), teamservice.InviteInput{
			ActorID: actorID,
			TeamID:  teamID,
			UserID:  req.UserID,
			Role:    req.Role,
		})
		if isValidationError(err) {
			c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		if errors.Is(err, teamservice.ErrForbidden) {
			c.JSON(http.StatusForbidden, errorResponse{Error: "forbidden"})
			return
		}
		if errors.Is(err, teamservice.ErrAlreadyMember) {
			c.JSON(http.StatusConflict, errorResponse{Error: "user is already a team member"})
			return
		}
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, errorResponse{Error: "entity not found"})
			return
		}
		if err != nil {
			if log != nil {
				log.Error("invite team member failed", "op", op, "actor_id", actorID, "team_id", teamID, "user_id", req.UserID, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		if log != nil {
			log.Info("team member invited", "op", op, "actor_id", actorID, "team_id", teamID, "user_id", req.UserID)
		}

		c.JSON(http.StatusCreated, response{
			TeamID:    member.TeamID,
			UserID:    member.UserID,
			Role:      member.Role,
			InvitedBy: member.InvitedBy,
			CreatedAt: member.CreatedAt,
			UpdatedAt: member.UpdatedAt,
		})
	}
}

func parseID(value string) (uint64, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, models.ErrInvalidTeamID
	}

	return id, nil
}

func isValidationError(err error) bool {
	return errors.Is(err, models.ErrInvalidTeamID) ||
		errors.Is(err, models.ErrInvalidUserID) ||
		errors.Is(err, models.ErrInvalidTeamRole)
}
