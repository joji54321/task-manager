package middleware

import (
	"net/http"
	"strings"
	authlib "taskmanager/internal/lib/auth"
	"taskmanager/internal/lib/logger"

	"github.com/gin-gonic/gin"
)

const (
	UserIDKey   = "user_id"
	UsernameKey = "username"
)

func Auth(
	jwtSecret string,
	log logger.Logger,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "middleware.Auth"

		token, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			if log != nil {
				log.Debug("missing bearer token", "op", op, "path", c.FullPath())
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		claims, err := authlib.ParseAccessToken(jwtSecret, token)
		if err != nil {
			if log != nil {
				log.Debug("invalid bearer token", "op", op, "path", c.FullPath(), "error", err.Error())
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		c.Set(UserIDKey, claims.UserID)
		c.Set(UsernameKey, claims.Username)

		if log != nil {
			log.Debug("authenticated request", "op", op, "user_id", claims.UserID, "path", c.FullPath())
		}

		c.Next()
	}
}

func UserID(c *gin.Context) (uint64, bool) {
	userID, ok := c.Get(UserIDKey)
	if !ok {
		return 0, false
	}

	id, ok := userID.(uint64)
	return id, ok
}

func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "

	if !strings.HasPrefix(header, prefix) {
		return "", false
	}

	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	if token == "" {
		return "", false
	}

	return token, true
}
