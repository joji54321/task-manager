//go:build integration

package mysql

import (
	"context"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/repository"
	"testing"
	"time"
)

func TestTaskRepositoryIntegrationCreateListAndUpdate(t *testing.T) {
	db := newIntegrationDB(t)
	ctx := context.Background()

	execSQL(t, db, `
		INSERT INTO users (id, username, email, password_hash)
		VALUES
			(1, 'creator', 'creator@example.com', 'hash'),
			(2, 'assignee', 'assignee@example.com', 'hash')
	`)
	execSQL(t, db, `
		INSERT INTO teams (id, name, description, created_by)
		VALUES (1, 'Backend', 'API team', 1)
	`)

	repo := NewTaskRepository(db)
	assigneeID := uint64(2)

	created, err := repo.Create(ctx, models.Task{
		TeamID:      1,
		Title:       "Implement API",
		Description: "Build endpoint",
		Status:      models.TaskStatusTodo,
		Priority:    models.TaskPriorityMedium,
		AssigneeID:  &assigneeID,
		CreatedBy:   1,
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected created task id")
	}

	status := models.TaskStatusTodo
	tasks, err := repo.List(ctx, 1, &status, &assigneeID, repository.Pagination{Limit: 10})
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != created.ID {
		t.Fatalf("unexpected task list: %+v", tasks)
	}

	completedAt := time.Now().UTC().Truncate(time.Microsecond)
	updated, err := repo.Update(ctx, models.Task{
		ID:          created.ID,
		TeamID:      1,
		Title:       "Implement API v2",
		Description: "Build endpoint and tests",
		Status:      models.TaskStatusDone,
		Priority:    models.TaskPriorityHigh,
		AssigneeID:  &assigneeID,
		CreatedBy:   1,
		CompletedAt: &completedAt,
	})
	if err != nil {
		t.Fatalf("update task: %v", err)
	}
	if updated.Title != "Implement API v2" {
		t.Fatalf("expected updated title, got %q", updated.Title)
	}
	if updated.Status != models.TaskStatusDone || updated.Priority != models.TaskPriorityHigh {
		t.Fatalf("unexpected updated task status/priority: %+v", updated)
	}
	if updated.CompletedAt == nil {
		t.Fatal("expected completed_at after update")
	}
}
