package login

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
	Login(ctx context.Context, in authservice.LoginInput) (models.TokenPair, error)
}

type request struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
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
		const op = "handlers.auth.login"

		var req request
		if err := c.ShouldBindJSON(&req); err != nil {
			if log != nil {
				log.Debug("invalid request", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid request"})
			return
		}

		tokens, err := auth.Login(c.Request.Context(), authservice.LoginInput{
			Username: req.Username,
			Password: req.Password,
		})
		if errors.Is(err, authservice.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, errorResponse{Error: "invalid credentials"})
			return
		}
		if err != nil {
			if log != nil {
				log.Error("login failed", "op", op, "username", req.Username, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		if log != nil {
			log.Info("login completed", "op", op, "username", req.Username)
		}

		c.JSON(http.StatusOK, response{
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
		})
	}
}
