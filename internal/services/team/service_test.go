package teamservice_test

import (
	"context"
	"errors"
	"testing"

	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	teamservice "taskmanager/internal/services/team"
	"taskmanager/internal/services/team/mocks"
	"taskmanager/internal/storage"

	"go.uber.org/mock/gomock"
)

func TestCreateSuccess(t *testing.T) {
	fx := newFixture(t)

	fx.users.EXPECT().
		GetByID(gomock.Any(), uint64(1)).
		Return(models.User{ID: 1, Username: "ivan"}, nil)
	fx.tx.EXPECT().
		WithinTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(runTx)
	fx.teams.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, team models.Team) (models.Team, error) {
			if team.Name != "Backend" {
				t.Fatalf("expected trimmed name %q, got %q", "Backend", team.Name)
			}
			if team.Description != "API team" {
				t.Fatalf("expected trimmed description %q, got %q", "API team", team.Description)
			}
			if team.CreatedBy != 1 {
				t.Fatalf("expected created by 1, got %d", team.CreatedBy)
			}
			team.ID = 10
			return team, nil
		})
	fx.members.EXPECT().
		AddMember(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, member models.TeamMember) (models.TeamMember, error) {
			if member.TeamID != 10 {
				t.Fatalf("expected team id 10, got %d", member.TeamID)
			}
			if member.UserID != 1 {
				t.Fatalf("expected owner user id 1, got %d", member.UserID)
			}
			if member.Role != models.RoleOwner {
				t.Fatalf("expected role %q, got %q", models.RoleOwner, member.Role)
			}
			return member, nil
		})

	team, err := fx.service.Create(context.Background(), teamservice.CreateInput{
		UserID:      1,
		Name:        " Backend ",
		Description: " API team ",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if team.ID != 10 {
		t.Fatalf("expected team id 10, got %d", team.ID)
	}
}

func TestCreateValidationError(t *testing.T) {
	fx := newFixture(t)

	fx.users.EXPECT().
		GetByID(gomock.Any(), uint64(1)).
		Return(models.User{ID: 1}, nil)

	_, err := fx.service.Create(context.Background(), teamservice.CreateInput{
		UserID: 1,
		Name:   " ",
	})
	if !errors.Is(err, models.ErrInvalidTeamName) {
		t.Fatalf("expected ErrInvalidTeamName, got %v", err)
	}
}

func TestGetSuccess(t *testing.T) {
	fx := newFixture(t)

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)
	fx.teams.EXPECT().
		GetByID(gomock.Any(), uint64(10)).
		Return(team(10, 1), nil)

	actual, err := fx.service.Get(context.Background(), teamservice.GetInput{
		UserID: 1,
		TeamID: 10,
	})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if actual.ID != 10 {
		t.Fatalf("expected team id 10, got %d", actual.ID)
	}
}

func TestGetForbiddenWhenNotMember(t *testing.T) {
	fx := newFixture(t)

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(models.TeamMember{}, storage.ErrNotFound)

	_, err := fx.service.Get(context.Background(), teamservice.GetInput{
		UserID: 1,
		TeamID: 10,
	})
	if !errors.Is(err, teamservice.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestListByUserIDSuccess(t *testing.T) {
	fx := newFixture(t)
	pagination := repository.Pagination{Limit: 10, Offset: 5}

	fx.users.EXPECT().
		GetByID(gomock.Any(), uint64(1)).
		Return(models.User{ID: 1}, nil)
	fx.teams.EXPECT().
		ListByUserID(gomock.Any(), uint64(1), pagination).
		Return([]models.Team{team(10, 1)}, nil)

	teams, err := fx.service.ListByUserID(context.Background(), teamservice.ListByUserIDInput{
		UserID:     1,
		Pagination: pagination,
	})
	if err != nil {
		t.Fatalf("list by user id: %v", err)
	}
	if len(teams) != 1 || teams[0].ID != 10 {
		t.Fatalf("unexpected result: %+v", teams)
	}
}

func TestInviteSuccessDefaultRoleAndNotify(t *testing.T) {
	fx := newFixture(t)

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleAdmin), nil)
	fx.users.EXPECT().
		GetByID(gomock.Any(), uint64(2)).
		Return(models.User{ID: 2, Email: "new@example.com"}, nil)
	fx.teams.EXPECT().
		GetByID(gomock.Any(), uint64(10)).
		Return(team(10, 1), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(2)).
		Return(models.TeamMember{}, storage.ErrNotFound)
	fx.members.EXPECT().
		AddMember(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, m models.TeamMember) (models.TeamMember, error) {
			if m.Role != models.RoleMember {
				t.Fatalf("expected default role %q, got %q", models.RoleMember, m.Role)
			}
			if m.InvitedBy == nil || *m.InvitedBy != 1 {
				t.Fatalf("expected invited by 1, got %+v", m.InvitedBy)
			}
			return m, nil
		})
	fx.notifier.EXPECT().
		SendTeamInvite(gomock.Any(), "new@example.com", "Backend").
		Return(nil)

	member, err := fx.service.Invite(context.Background(), teamservice.InviteInput{
		ActorID: 1,
		TeamID:  10,
		UserID:  2,
	})
	if err != nil {
		t.Fatalf("invite: %v", err)
	}
	if member.Role != models.RoleMember {
		t.Fatalf("expected role %q, got %q", models.RoleMember, member.Role)
	}
}

func TestInviteForbiddenForMemberActor(t *testing.T) {
	fx := newFixture(t)

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleMember), nil)

	_, err := fx.service.Invite(context.Background(), teamservice.InviteInput{
		ActorID: 1,
		TeamID:  10,
		UserID:  2,
	})
	if !errors.Is(err, teamservice.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestInviteRejectsOwnerRole(t *testing.T) {
	fx := newFixture(t)

	_, err := fx.service.Invite(context.Background(), teamservice.InviteInput{
		ActorID: 1,
		TeamID:  10,
		UserID:  2,
		Role:    models.RoleOwner,
	})
	if !errors.Is(err, models.ErrInvalidTeamRole) {
		t.Fatalf("expected ErrInvalidTeamRole, got %v", err)
	}
}

func TestInviteAlreadyMember(t *testing.T) {
	fx := newFixture(t)

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleOwner), nil)
	fx.users.EXPECT().
		GetByID(gomock.Any(), uint64(2)).
		Return(models.User{ID: 2, Email: "new@example.com"}, nil)
	fx.teams.EXPECT().
		GetByID(gomock.Any(), uint64(10)).
		Return(team(10, 1), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(2)).
		Return(member(10, 2, models.RoleMember), nil)

	_, err := fx.service.Invite(context.Background(), teamservice.InviteInput{
		ActorID: 1,
		TeamID:  10,
		UserID:  2,
	})
	if !errors.Is(err, teamservice.ErrAlreadyMember) {
		t.Fatalf("expected ErrAlreadyMember, got %v", err)
	}
}

func TestInviteNotifierErrorDoesNotFailInvite(t *testing.T) {
	fx := newFixture(t)

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleOwner), nil)
	fx.users.EXPECT().
		GetByID(gomock.Any(), uint64(2)).
		Return(models.User{ID: 2, Email: "new@example.com"}, nil)
	fx.teams.EXPECT().
		GetByID(gomock.Any(), uint64(10)).
		Return(team(10, 1), nil)
	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(2)).
		Return(models.TeamMember{}, storage.ErrNotFound)
	fx.members.EXPECT().
		AddMember(gomock.Any(), gomock.Any()).
		Return(member(10, 2, models.RoleMember), nil)
	fx.notifier.EXPECT().
		SendTeamInvite(gomock.Any(), "new@example.com", "Backend").
		Return(errors.New("redis failed"))

	_, err := fx.service.Invite(context.Background(), teamservice.InviteInput{
		ActorID: 1,
		TeamID:  10,
		UserID:  2,
	})
	if err != nil {
		t.Fatalf("invite: %v", err)
	}
}

func TestListMembersSuccess(t *testing.T) {
	fx := newFixture(t)
	expected := []models.TeamMember{member(10, 1, models.RoleOwner)}

	fx.members.EXPECT().
		GetMember(gomock.Any(), uint64(10), uint64(1)).
		Return(member(10, 1, models.RoleOwner), nil)
	fx.members.EXPECT().
		ListMembers(gomock.Any(), uint64(10), repository.Pagination{}).
		Return(expected, nil)

	members, err := fx.service.ListMembers(context.Background(), teamservice.ListMembersInput{
		UserID: 1,
		TeamID: 10,
	})
	if err != nil {
		t.Fatalf("list members: %v", err)
	}
	if len(members) != 1 || members[0].UserID != 1 {
		t.Fatalf("unexpected result: %+v", members)
	}
}

type fixture struct {
	teams    *mocks.MockTeamRepository
	members  *mocks.MockTeamMemberRepository
	users    *mocks.MockUserRepository
	tx       *mocks.MockTransactionManager
	notifier *mocks.MockInviteNotifier
	service  *teamservice.TeamService
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	teams := mocks.NewMockTeamRepository(ctrl)
	members := mocks.NewMockTeamMemberRepository(ctrl)
	users := mocks.NewMockUserRepository(ctrl)
	tx := mocks.NewMockTransactionManager(ctrl)
	notifier := mocks.NewMockInviteNotifier(ctrl)

	return fixture{
		teams:    teams,
		members:  members,
		users:    users,
		tx:       tx,
		notifier: notifier,
		service:  teamservice.New(teams, members, users, tx, notifier, nil),
	}
}

func runTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func team(id uint64, createdBy uint64) models.Team {
	return models.Team{
		ID:          id,
		Name:        "Backend",
		Description: "API team",
		CreatedBy:   createdBy,
	}
}

func member(teamID uint64, userID uint64, role models.TeamRole) models.TeamMember {
	return models.TeamMember{
		TeamID: teamID,
		UserID: userID,
		Role:   role,
	}
}
