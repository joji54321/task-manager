package refresh

import (
	"context"
	"errors"
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/logger"
	authservice "taskmanager/internal/services/auth"

	"github.com/gin-gonic/gin"
)

type Auth interface {
	Refresh(ctx context.Context, in authservice.RefreshInput) (models.TokenPair, error)
}

type request struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type response struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func New(log logger.Logger, auth Auth) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.auth.refresh"

		var req request
		if err := c.ShouldBindJSON(&req); err != nil {
			if log != nil {
				log.Debug("invalid request", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid request"})
			return
		}

		tokens, err := auth.Refresh(c.Request.Context(), authservice.RefreshInput{
			RefreshToken: req.RefreshToken,
		})
		if errors.Is(err, authservice.ErrInvalidCredentials) ||
			errors.Is(err, authservice.ErrRefreshTokenExpired) ||
			errors.Is(err, authservice.ErrRefreshTokenRevoked) {
			c.JSON(http.StatusUnauthorized, errorResponse{Error: "invalid refresh token"})
			return
		}
		if err != nil {
			if log != nil {
				log.Error("refresh failed", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		if log != nil {
			log.Info("refresh completed", "op", op)
		}

		c.JSON(http.StatusOK, response{
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
		})
	}
}
