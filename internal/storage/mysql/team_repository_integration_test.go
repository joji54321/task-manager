//go:build integration

package mysql

import (
	"context"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"testing"
)

func TestTeamRepositoriesIntegrationCreateListAndGetMember(t *testing.T) {
	db := newIntegrationDB(t)
	ctx := context.Background()

	execSQL(t, db, `
		INSERT INTO users (id, username, email, password_hash)
		VALUES
			(1, 'owner', 'owner@example.com', 'hash'),
			(2, 'member', 'member@example.com', 'hash')
	`)

	teamRepo := NewTeamRepository(db)
	memberRepo := NewTeamMemberRepository(db)

	team, err := teamRepo.Create(ctx, models.Team{
		Name:        "Platform",
		Description: "Core platform team",
		CreatedBy:   1,
	})
	if err != nil {
		t.Fatalf("create team: %v", err)
	}
	if team.ID == 0 {
		t.Fatal("expected created team id")
	}

	_, err = memberRepo.AddMember(ctx, models.TeamMember{
		TeamID: team.ID,
		UserID: 1,
		Role:   models.RoleOwner,
	})
	if err != nil {
		t.Fatalf("add owner: %v", err)
	}

	invitedBy := uint64(1)
	_, err = memberRepo.AddMember(ctx, models.TeamMember{
		TeamID:    team.ID,
		UserID:    2,
		Role:      models.RoleMember,
		InvitedBy: &invitedBy,
	})
	if err != nil {
		t.Fatalf("add member: %v", err)
	}

	teams, err := teamRepo.ListByUserID(ctx, 2, repository.Pagination{Limit: 10})
	if err != nil {
		t.Fatalf("list teams by user: %v", err)
	}
	if len(teams) != 1 || teams[0].ID != team.ID {
		t.Fatalf("unexpected user teams: %+v", teams)
	}

	member, err := memberRepo.GetMember(ctx, team.ID, 2)
	if err != nil {
		t.Fatalf("get member: %v", err)
	}
	if member.Role != models.RoleMember || member.InvitedBy == nil || *member.InvitedBy != 1 {
		t.Fatalf("unexpected member: %+v", member)
	}

	members, err := memberRepo.ListMembers(ctx, team.ID, repository.Pagination{Limit: 10})
	if err != nil {
		t.Fatalf("list members: %v", err)
	}
	if len(members) != 2 {
		t.Fatalf("expected 2 members, got %d", len(members))
	}
}
