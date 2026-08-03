package create_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/team/create"
	"taskmanager/internal/http-server/handlers/team/create/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	teamservice "taskmanager/internal/services/team"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	teams.EXPECT().
		Create(gomock.Any(), teamservice.CreateInput{
			UserID:      1,
			Name:        "Backend",
			Description: "API team",
		}).
		Return(models.Team{ID: 10, Name: "Backend", Description: "API team", CreatedBy: 1}, nil)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/teams",
		"/teams",
		`{"name":"Backend","description":"API team"}`,
		create.New(nil, teams),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusCreated)
}

func TestNewUnauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/teams",
		"/teams",
		`{"name":"Backend"}`,
		create.New(nil, teams),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusUnauthorized)
}

func TestNewValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	teams.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(models.Team{}, models.ErrInvalidTeamName)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/teams",
		"/teams",
		`{"name":"Backend"}`,
		create.New(nil, teams),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusBadRequest)
}
