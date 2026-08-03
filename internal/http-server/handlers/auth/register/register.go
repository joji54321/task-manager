package register

import (
	"context"
	"errors"
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/logger"
	authservice "taskmanager/internal/services/auth"
	"taskmanager/internal/storage"

	"github.com/gin-gonic/gin"
)

type Auth interface {
	Register(ctx context.Context, in authservice.RegisterInput) (models.User, error)
}

type request struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type response struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func New(log logger.Logger, auth Auth) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.auth.register"

		var req request
		if err := c.ShouldBindJSON(&req); err != nil {
			if log != nil {
				log.Debug("invalid request", "op", op, "error", err.Error())
			}
			c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid request"})
			return
		}

		user, err := auth.Register(c.Request.Context(), authservice.RegisterInput{
			Username: req.Username,
			Email:    req.Email,
			Password: req.Password,
		})
		if isValidationError(err) {
			c.JSON(http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		if errors.Is(err, storage.ErrDuplicate) {
			c.JSON(http.StatusConflict, errorResponse{Error: "user already exists"})
			return
		}
		if err != nil {
			if log != nil {
				log.Error("register failed", "op", op, "username", req.Username, "email", req.Email, "error", err.Error())
			}
			c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}

		if log != nil {
			log.Info("register completed", "op", op, "user_id", user.ID, "username", user.Username)
		}

		c.JSON(http.StatusCreated, response{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
		})
	}
}

func isValidationError(err error) bool {
	return errors.Is(err, models.ErrInvalidUsername) ||
		errors.Is(err, models.ErrInvalidEmail) ||
		errors.Is(err, models.ErrInvalidPasswordHash)
}
