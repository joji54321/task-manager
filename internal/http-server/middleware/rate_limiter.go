package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"taskmanager/internal/lib/logger"
	"time"

	"github.com/gin-gonic/gin"
)

type rateBucket struct {
	count      int
	windowEnds time.Time
}

func RateLimiter(
	limit int,
	window time.Duration,
	log logger.Logger,
) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		buckets = make(map[string]rateBucket)
	)

	return func(c *gin.Context) {
		const op = "middleware.RateLimiter"

		if limit <= 0 || window <= 0 {
			c.Next()
			return
		}

		key := rateLimitKey(c)
		now := time.Now()

		mu.Lock()
		bucket := buckets[key]
		if bucket.windowEnds.IsZero() || now.After(bucket.windowEnds) {
			bucket = rateBucket{
				count:      0,
				windowEnds: now.Add(window),
			}
		}
		bucket.count++
		buckets[key] = bucket

		allowed := bucket.count <= limit
		retryAfter := time.Until(bucket.windowEnds)

		for key, bucket := range buckets {
			if now.After(bucket.windowEnds) {
				delete(buckets, key)
			}
		}
		mu.Unlock()

		if !allowed {
			if log != nil {
				log.Debug("rate limit exceeded", "op", op, "key", key, "path", c.FullPath())
			}
			c.Header("Retry-After", fmt.Sprintf("%.0f", retryAfter.Seconds()))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}

		c.Next()
	}
}

func rateLimitKey(c *gin.Context) string {
	if userID, ok := UserID(c); ok {
		return fmt.Sprintf("user:%d", userID)
	}

	return "ip:" + c.ClientIP()
}
