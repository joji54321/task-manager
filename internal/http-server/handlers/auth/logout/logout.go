package logout

import (
	"context"
	"net/http"
	"taskmanager/internal/lib/logger"
	authservice "taskmanager/internal/services/auth"

	"github.com/gin-gonic/gin"
)

type Auth interface {
	Logout(ctx context.Context, in authservice.LogoutInput) error
}

type request struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type response struct {
}

type errorResponse struct {
	Error string `json:"error"`
}

func New(log logger.Logger, auth Auth) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.auth.logout"

		var req request
		if err := c.ShouldBindJSON(&req); err != nil {
			if log != nil {
				log.Debug("invalid request", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid request"})
			return
		}

		if err := auth.Logout(c.Request.Context(), authservice.LogoutInput{
			RefreshToken: req.RefreshToken,
		}); err != nil {
			if log != nil {
				log.Error("logout failed", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		if log != nil {
			log.Info("logout completed", "op", op)
		}

		c.Status(http.StatusNoContent)
	}
}
