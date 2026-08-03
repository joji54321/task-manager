package healthcheck

import (
	"net/http"
	"taskmanager/internal/lib/logger"

	"github.com/gin-gonic/gin"
)

type response struct {
	Status string `json:"status"`
}

func New(log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.healthcheck"

		log.Debug("healthcheck", "op", op)

		c.JSON(http.StatusOK, response{Status: "ok"})
	}
}
