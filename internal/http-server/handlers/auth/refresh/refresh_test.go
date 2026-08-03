package refresh_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/auth/refresh"
	"taskmanager/internal/http-server/handlers/auth/refresh/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	authservice "taskmanager/internal/services/auth"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	auth.EXPECT().
		Refresh(gomock.Any(), authservice.RefreshInput{RefreshToken: "refresh"}).
		Return(models.TokenPair{AccessToken: "access", RefreshToken: "new-refresh"}, nil)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/refresh",
		"/refresh",
		`{"refresh_token":"refresh"}`,
		refresh.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusOK)
}

func TestNewInvalidRefreshToken(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	auth.EXPECT().
		Refresh(gomock.Any(), gomock.Any()).
		Return(models.TokenPair{}, authservice.ErrRefreshTokenExpired)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/refresh",
		"/refresh",
		`{"refresh_token":"refresh"}`,
		refresh.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusUnauthorized)
}
