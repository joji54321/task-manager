package get_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/team/get"
	"taskmanager/internal/http-server/handlers/team/get/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	teamservice "taskmanager/internal/services/team"
	"taskmanager/internal/storage"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	teams.EXPECT().
		Get(gomock.Any(), teamservice.GetInput{UserID: 1, TeamID: 10}).
		Return(models.Team{ID: 10, Name: "Backend", CreatedBy: 1}, nil)

	rec := testutil.PerformRequest(
		http.MethodGet,
		"/teams/:id",
		"/teams/10",
		"",
		get.New(nil, teams),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusOK)
}

func TestNewInvalidID(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	rec := testutil.PerformRequest(
		http.MethodGet,
		"/teams/:id",
		"/teams/bad",
		"",
		get.New(nil, teams),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusBadRequest)
}

func TestNewNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	teams.EXPECT().
		Get(gomock.Any(), gomock.Any()).
		Return(models.Team{}, storage.ErrNotFound)

	rec := testutil.PerformRequest(
		http.MethodGet,
		"/teams/:id",
		"/teams/10",
		"",
		get.New(nil, teams),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusNotFound)
}
