package metrics

import (
	"taskmanager/internal/http-server/middleware"

	"github.com/gin-gonic/gin"
)

func New(collector *middleware.MetricsCollector) gin.HandlerFunc {
	return func(c *gin.Context) {
		collector.WritePrometheus(c.Writer)
	}
}
