//go:build integration

package mysql

import (
	"context"
	"testing"

	"gorm.io/gorm"
)

func TestReportRepositoryIntegrationGetTeamStats(t *testing.T) {
	db := newIntegrationDB(t)
	seedReportData(t, db)
	repo := NewReportRepository(db)

	stats, err := repo.GetTeamStats(context.Background())
	if err != nil {
		t.Fatalf("get team stats: %v", err)
	}
	if len(stats) != 1 {
		t.Fatalf("expected 1 team stats item, got %d", len(stats))
	}

	item := stats[0]
	if item.TeamID != 1 {
		t.Fatalf("expected team id 1, got %d", item.TeamID)
	}
	if item.TeamName != "Backend" {
		t.Fatalf("expected team name %q, got %q", "Backend", item.TeamName)
	}
	if item.MembersCount != 2 {
		t.Fatalf("expected members count 2, got %d", item.MembersCount)
	}
	if item.DoneTasksLast7D != 2 {
		t.Fatalf("expected done tasks last 7d 2, got %d", item.DoneTasksLast7D)
	}
}

func TestReportRepositoryIntegrationGetTopTaskCreatorsByTeam(t *testing.T) {
	db := newIntegrationDB(t)
	seedReportData(t, db)
	repo := NewReportRepository(db)

	creators, err := repo.GetTopTaskCreatorsByTeam(context.Background())
	if err != nil {
		t.Fatalf("get top task creators: %v", err)
	}
	if len(creators) != 2 {
		t.Fatalf("expected 2 creators, got %d", len(creators))
	}

	if creators[0].UserID != 1 || creators[0].CreatedTasks != 3 || creators[0].Position != 1 {
		t.Fatalf("unexpected first creator: %+v", creators[0])
	}
	if creators[1].UserID != 2 || creators[1].CreatedTasks != 1 || creators[1].Position != 2 {
		t.Fatalf("unexpected second creator: %+v", creators[1])
	}
}

func TestReportRepositoryIntegrationFindTasksWithInvalidAssignees(t *testing.T) {
	db := newIntegrationDB(t)
	seedReportData(t, db)
	repo := NewReportRepository(db)

	tasks, err := repo.FindTasksWithInvalidAssignees(context.Background())
	if err != nil {
		t.Fatalf("find invalid assignees: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 invalid assignee task, got %d", len(tasks))
	}
	if tasks[0].TaskID != 4 {
		t.Fatalf("expected task id 4, got %d", tasks[0].TaskID)
	}
	if tasks[0].AssigneeID != 3 {
		t.Fatalf("expected assignee id 3, got %d", tasks[0].AssigneeID)
	}
}

func seedReportData(t *testing.T, db *gorm.DB) {
	t.Helper()

	execSQL(t, db, `
		INSERT INTO users (id, username, email, password_hash)
		VALUES
			(1, 'ivan', 'ivan@example.com', 'hash'),
			(2, 'olga', 'olga@example.com', 'hash'),
			(3, 'petr', 'petr@example.com', 'hash')
	`)
	execSQL(t, db, `
		INSERT INTO teams (id, name, description, created_by)
		VALUES (1, 'Backend', 'API team', 1)
	`)
	execSQL(t, db, `
		INSERT INTO team_members (team_id, user_id, role)
		VALUES
			(1, 1, 'owner'),
			(1, 2, 'member')
	`)
	execSQL(t, db, `
		INSERT INTO tasks
			(id, team_id, title, description, status, priority, assignee_id, created_by, completed_at, created_at)
		VALUES
			(1, 1, 'Done by Ivan', 'desc', 'done', 'medium', 2, 1, NOW(), NOW()),
			(2, 1, 'Second done by Ivan', 'desc', 'done', 'medium', 2, 1, NOW(), NOW()),
			(3, 1, 'Todo by Ivan', 'desc', 'todo', 'medium', 2, 1, NULL, NOW()),
			(4, 1, 'Invalid assignee', 'desc', 'todo', 'medium', 3, 2, NULL, NOW())
	`)
}

func execSQL(t *testing.T, db *gorm.DB, query string) {
	t.Helper()

	if err := db.Exec(query).Error; err != nil {
		t.Fatalf("exec seed sql: %v", err)
	}
}
