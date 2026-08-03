package testutil

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"taskmanager/internal/http-server/middleware"

	"github.com/gin-gonic/gin"
)

func PerformRequest(
	method string,
	route string,
	target string,
	body string,
	handler gin.HandlerFunc,
	userID *uint64,
) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Handle(method, route, func(c *gin.Context) {
		if userID != nil {
			c.Set(middleware.UserIDKey, *userID)
		}

		handler(c)
	})

	request := httptest.NewRequest(method, target, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func Uint64Ptr(value uint64) *uint64 {
	return &value
}

func AssertStatus(t TestingT, recorder *httptest.ResponseRecorder, status int) {
	t.Helper()

	if recorder.Code != status {
		t.Fatalf("expected status %d, got %d, body: %s", status, recorder.Code, recorder.Body.String())
	}
}

type TestingT interface {
	Helper()
	Fatalf(format string, args ...any)
}

const (
	MethodGet  = http.MethodGet
	MethodPost = http.MethodPost
	MethodPut  = http.MethodPut
)
