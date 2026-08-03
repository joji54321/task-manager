package login_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/auth/login"
	"taskmanager/internal/http-server/handlers/auth/login/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	authservice "taskmanager/internal/services/auth"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	auth.EXPECT().
		Login(gomock.Any(), authservice.LoginInput{
			Username: "ivan",
			Password: "secret",
		}).
		Return(models.TokenPair{AccessToken: "access", RefreshToken: "refresh"}, nil)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/login",
		"/login",
		`{"username":"ivan","password":"secret"}`,
		login.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusOK)
}

func TestNewInvalidRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/login",
		"/login",
		`{"username":"ivan"}`,
		login.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusBadRequest)
}

func TestNewInvalidCredentials(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	auth.EXPECT().
		Login(gomock.Any(), gomock.Any()).
		Return(models.TokenPair{}, authservice.ErrInvalidCredentials)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/login",
		"/login",
		`{"username":"ivan","password":"wrong"}`,
		login.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusUnauthorized)
}
