package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMetricsCollectsSuccessfulRequest(t *testing.T) {
	collector := NewMetricsCollector()
	router := newMetricsTestRouter(collector)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	metrics := httptest.NewRecorder()
	collector.WritePrometheus(metrics)

	body := metrics.Body.String()
	assertContains(t, body, `http_requests_total{method="GET",path="/ok",status="200"} 1`)
	assertContains(t, body, `http_request_duration_seconds_count{method="GET",path="/ok",status="200"} 1`)
}

func TestMetricsCollectsErrors(t *testing.T) {
	collector := NewMetricsCollector()
	router := newMetricsTestRouter(collector)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/bad", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	metrics := httptest.NewRecorder()
	collector.WritePrometheus(metrics)

	assertContains(
		t,
		metrics.Body.String(),
		`http_errors_total{method="GET",path="/bad",status="400"} 1`,
	)
}

func TestMetricsNilCollectorPassesThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(Metrics(nil))
	router.GET("/ok", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func newMetricsTestRouter(collector *MetricsCollector) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(Metrics(collector))
	router.GET("/ok", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	router.GET("/bad", func(c *gin.Context) {
		c.Status(http.StatusBadRequest)
	})

	return router
}

func assertContains(t *testing.T, value string, substring string) {
	t.Helper()

	if !strings.Contains(value, substring) {
		t.Fatalf("expected value to contain %q, got: %s", substring, value)
	}
}
