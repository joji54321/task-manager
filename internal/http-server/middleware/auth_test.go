package middleware

import (
	"net/http"
	"net/http/httptest"
	authlib "taskmanager/internal/lib/auth"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestAuthMissingToken(t *testing.T) {
	router := newAuthTestRouter("secret")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestAuthInvalidToken(t *testing.T) {
	router := newAuthTestRouter("secret")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestAuthValidToken(t *testing.T) {
	const secret = "secret"
	token, err := authlib.GenerateAccessToken(secret, 42, "ivan", time.Minute)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	router := newAuthTestRouter(secret)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if rec.Body.String() != `{"user_id":42,"username":"ivan"}` {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func newAuthTestRouter(secret string) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/protected", Auth(secret, nil), func(c *gin.Context) {
		userID, ok := UserID(c)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "missing user id"})
			return
		}

		username, _ := c.Get(UsernameKey)
		c.JSON(http.StatusOK, gin.H{
			"user_id":  userID,
			"username": username,
		})
	})

	return router
}
