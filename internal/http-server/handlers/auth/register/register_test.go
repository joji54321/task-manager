package register_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/auth/register"
	"taskmanager/internal/http-server/handlers/auth/register/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	authservice "taskmanager/internal/services/auth"
	"taskmanager/internal/storage"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	auth.EXPECT().
		Register(gomock.Any(), authservice.RegisterInput{
			Username: "ivan",
			Email:    "ivan@example.com",
			Password: "secret",
		}).
		Return(models.User{ID: 1, Username: "ivan", Email: "ivan@example.com"}, nil)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/register",
		"/register",
		`{"username":"ivan","email":"ivan@example.com","password":"secret"}`,
		register.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusCreated)
}

func TestNewInvalidRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/register",
		"/register",
		`{"username":"ivan","email":"bad","password":"secret"}`,
		register.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusBadRequest)
}

func TestNewDuplicate(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	auth.EXPECT().
		Register(gomock.Any(), gomock.Any()).
		Return(models.User{}, storage.ErrDuplicate)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/register",
		"/register",
		`{"username":"ivan","email":"ivan@example.com","password":"secret"}`,
		register.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusConflict)
}
