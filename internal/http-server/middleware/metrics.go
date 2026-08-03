package middleware

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var defaultMetricBuckets = []float64{
	0.005,
	0.01,
	0.025,
	0.05,
	0.1,
	0.25,
	0.5,
	1,
	2.5,
	5,
	10,
}

type MetricsCollector struct {
	mu       sync.RWMutex
	requests map[metricKey]uint64
	errors   map[metricKey]uint64
	duration map[metricKey]*durationStats
	buckets  []float64
}

type metricKey struct {
	Method string
	Path   string
	Status int
}

type durationStats struct {
	Count   uint64
	Sum     float64
	Buckets []uint64
}

func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		requests: make(map[metricKey]uint64),
		errors:   make(map[metricKey]uint64),
		duration: make(map[metricKey]*durationStats),
		buckets:  append([]float64(nil), defaultMetricBuckets...),
	}
}

func Metrics(collector *MetricsCollector) gin.HandlerFunc {
	return func(c *gin.Context) {
		if collector == nil {
			c.Next()
			return
		}

		startedAt := time.Now()
		c.Next()

		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		collector.Observe(
			c.Request.Method,
			path,
			c.Writer.Status(),
			time.Since(startedAt),
		)
	}
}

func (m *MetricsCollector) Observe(
	method string,
	path string,
	status int,
	duration time.Duration,
) {
	if m == nil {
		return
	}

	key := metricKey{
		Method: method,
		Path:   path,
		Status: status,
	}

	seconds := duration.Seconds()

	m.mu.Lock()
	defer m.mu.Unlock()

	m.requests[key]++
	if status >= http.StatusBadRequest {
		m.errors[key]++
	}

	stats := m.duration[key]
	if stats == nil {
		stats = &durationStats{
			Buckets: make([]uint64, len(m.buckets)),
		}
		m.duration[key] = stats
	}

	stats.Count++
	stats.Sum += seconds
	for i, bucket := range m.buckets {
		if seconds <= bucket {
			stats.Buckets[i]++
		}
	}
}

func (m *MetricsCollector) WritePrometheus(w http.ResponseWriter) {
	if m == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

	m.mu.RLock()
	defer m.mu.RUnlock()

	fmt.Fprintln(w, "# HELP http_requests_total Total number of HTTP requests.")
	fmt.Fprintln(w, "# TYPE http_requests_total counter")
	for _, key := range sortedKeys(m.requests) {
		fmt.Fprintf(
			w,
			"http_requests_total{method=%q,path=%q,status=%q} %d\n",
			key.Method,
			key.Path,
			fmt.Sprint(key.Status),
			m.requests[key],
		)
	}

	fmt.Fprintln(w, "# HELP http_errors_total Total number of HTTP 4xx and 5xx responses.")
	fmt.Fprintln(w, "# TYPE http_errors_total counter")
	for _, key := range sortedKeys(m.errors) {
		fmt.Fprintf(
			w,
			"http_errors_total{method=%q,path=%q,status=%q} %d\n",
			key.Method,
			key.Path,
			fmt.Sprint(key.Status),
			m.errors[key],
		)
	}

	fmt.Fprintln(w, "# HELP http_request_duration_seconds HTTP request duration in seconds.")
	fmt.Fprintln(w, "# TYPE http_request_duration_seconds histogram")
	for _, key := range sortedDurationKeys(m.duration) {
		stats := m.duration[key]
		for i, bucket := range m.buckets {
			fmt.Fprintf(
				w,
				"http_request_duration_seconds_bucket{method=%q,path=%q,status=%q,le=%q} %d\n",
				key.Method,
				key.Path,
				fmt.Sprint(key.Status),
				formatFloat(bucket),
				stats.Buckets[i],
			)
		}
		fmt.Fprintf(
			w,
			"http_request_duration_seconds_bucket{method=%q,path=%q,status=%q,le=%q} %d\n",
			key.Method,
			key.Path,
			fmt.Sprint(key.Status),
			"+Inf",
			stats.Count,
		)
		fmt.Fprintf(
			w,
			"http_request_duration_seconds_sum{method=%q,path=%q,status=%q} %f\n",
			key.Method,
			key.Path,
			fmt.Sprint(key.Status),
			stats.Sum,
		)
		fmt.Fprintf(
			w,
			"http_request_duration_seconds_count{method=%q,path=%q,status=%q} %d\n",
			key.Method,
			key.Path,
			fmt.Sprint(key.Status),
			stats.Count,
		)
	}
}

func sortedKeys(values map[metricKey]uint64) []metricKey {
	keys := make([]metricKey, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sortMetricKeys(keys)
	return keys
}

func sortedDurationKeys(values map[metricKey]*durationStats) []metricKey {
	keys := make([]metricKey, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sortMetricKeys(keys)
	return keys
}

func sortMetricKeys(keys []metricKey) {
	sort.Slice(keys, func(i, j int) bool {
		left := strings.Join([]string{
			keys[i].Method,
			keys[i].Path,
			fmt.Sprint(keys[i].Status),
		}, "\x00")
		right := strings.Join([]string{
			keys[j].Method,
			keys[j].Path,
			fmt.Sprint(keys[j].Status),
		}, "\x00")

		return left < right
	})
}

func formatFloat(value float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", value), "0"), ".")
}
