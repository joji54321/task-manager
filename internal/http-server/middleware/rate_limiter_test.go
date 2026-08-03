package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiterAllowsUntilLimit(t *testing.T) {
	router := newRateLimiterTestRouter(2, time.Minute, nil)

	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected status %d, got %d", i+1, http.StatusOK, rec.Code)
		}
	}
}

func TestRateLimiterRejectsAfterLimit(t *testing.T) {
	router := newRateLimiterTestRouter(1, time.Minute, nil)

	first := httptest.NewRecorder()
	firstReq := httptest.NewRequest(http.MethodGet, "/limited", nil)
	router.ServeHTTP(first, firstReq)
	if first.Code != http.StatusOK {
		t.Fatalf("first request: expected status %d, got %d", http.StatusOK, first.Code)
	}

	second := httptest.NewRecorder()
	secondReq := httptest.NewRequest(http.MethodGet, "/limited", nil)
	router.ServeHTTP(second, secondReq)

	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status %d, got %d", http.StatusTooManyRequests, second.Code)
	}
	if second.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header")
	}
}

func TestRateLimiterUsesUserIDKey(t *testing.T) {
	userID := uint64(42)
	router := newRateLimiterTestRouter(1, time.Minute, &userID)

	first := httptest.NewRecorder()
	firstReq := httptest.NewRequest(http.MethodGet, "/limited", nil)
	router.ServeHTTP(first, firstReq)
	if first.Code != http.StatusOK {
		t.Fatalf("first request: expected status %d, got %d", http.StatusOK, first.Code)
	}

	second := httptest.NewRecorder()
	secondReq := httptest.NewRequest(http.MethodGet, "/limited", nil)
	secondReq.RemoteAddr = "203.0.113.10:1234"
	router.ServeHTTP(second, secondReq)

	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status %d, got %d", http.StatusTooManyRequests, second.Code)
	}
}

func TestRateLimiterDisabledWhenLimitInvalid(t *testing.T) {
	router := newRateLimiterTestRouter(0, time.Minute, nil)

	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected status %d, got %d", i+1, http.StatusOK, rec.Code)
		}
	}
}

func newRateLimiterTestRouter(
	limit int,
	window time.Duration,
	userID *uint64,
) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	if userID != nil {
		router.Use(func(c *gin.Context) {
			c.Set(UserIDKey, *userID)
			c.Next()
		})
	}
	router.Use(RateLimiter(limit, window, nil))
	router.GET("/limited", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	return router
}
