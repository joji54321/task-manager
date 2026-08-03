package list_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/team/list"
	"taskmanager/internal/http-server/handlers/team/list/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	"taskmanager/internal/repository"
	teamservice "taskmanager/internal/services/team"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	teams.EXPECT().
		ListByUserID(gomock.Any(), teamservice.ListByUserIDInput{
			UserID:     1,
			Pagination: repository.Pagination{Limit: 10, Offset: 5},
		}).
		Return([]models.Team{{ID: 10, Name: "Backend", CreatedBy: 1}}, nil)

	rec := testutil.PerformRequest(
		http.MethodGet,
		"/teams",
		"/teams?limit=10&offset=5",
		"",
		list.New(nil, teams),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusOK)
}

func TestNewUnauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	rec := testutil.PerformRequest(
		http.MethodGet,
		"/teams",
		"/teams",
		"",
		list.New(nil, teams),
		nil,
	)

	testutil.AssertStatus(t, rec, http.StatusUnauthorized)
}
