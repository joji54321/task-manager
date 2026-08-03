package invite_test

import (
	"net/http"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/http-server/handlers/team/invite"
	"taskmanager/internal/http-server/handlers/team/invite/mocks"
	"taskmanager/internal/http-server/handlers/testutil"
	teamservice "taskmanager/internal/services/team"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestNewSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)
	invitedBy := uint64(1)

	teams.EXPECT().
		Invite(gomock.Any(), teamservice.InviteInput{
			ActorID: 1,
			TeamID:  10,
			UserID:  2,
			Role:    models.RoleMember,
		}).
		Return(models.TeamMember{TeamID: 10, UserID: 2, Role: models.RoleMember, InvitedBy: &invitedBy}, nil)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/teams/:id/invite",
		"/teams/10/invite",
		`{"user_id":2,"role":"member"}`,
		invite.New(nil, teams),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusCreated)
}

func TestNewForbidden(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	teams.EXPECT().
		Invite(gomock.Any(), gomock.Any()).
		Return(models.TeamMember{}, teamservice.ErrForbidden)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/teams/:id/invite",
		"/teams/10/invite",
		`{"user_id":2,"role":"member"}`,
		invite.New(nil, teams),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusForbidden)
}

func TestNewAlreadyMember(t *testing.T) {
	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeam(ctrl)

	teams.EXPECT().
		Invite(gomock.Any(), gomock.Any()).
		Return(models.TeamMember{}, teamservice.ErrAlreadyMember)

	rec := testutil.PerformRequest(
		http.MethodPost,
		"/teams/:id/invite",
		"/teams/10/invite",
		`{"user_id":2,"role":"member"}`,
		invite.New(nil, teams),
		testutil.Uint64Ptr(1),
	)

	testutil.AssertStatus(t, rec, http.StatusConflict)
}
