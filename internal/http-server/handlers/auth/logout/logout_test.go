package logout_test

import (
	"errors"
	"net/http"
	"taskmanager/internal/http-server/handlers/auth/logout"
	"taskmanager/internal/http-server/handlers/auth/logout/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	authservice "taskmanager/internal/services/auth"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	auth.EXPECT().
		Logout(gomock.Any(), authservice.LogoutInput{RefreshToken: "refresh"}).
		Return(nil)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/logout",
		"/logout",
		`{"refresh_token":"refresh"}`,
		logout.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusNoContent)
}

func TestNewServiceError(t *testing.T) {
	ctrl := gomock.NewController(t)
	auth := mocks.NewMockAuth(ctrl)

	auth.EXPECT().
		Logout(gomock.Any(), gomock.Any()).
		Return(errors.New("redis failed"))

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/logout",
		"/logout",
		`{"refresh_token":"refresh"}`,
		logout.New(nil, auth),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusInternalServerError)
}
