//go:build integration

package mysql

import (
	"context"
	"errors"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/storage"
	"testing"
)

func TestUserRepositoryIntegrationCreateAndGet(t *testing.T) {
	db := newIntegrationDB(t)
	repo := NewUserRepository(db)
	ctx := context.Background()

	created, err := repo.Create(ctx, models.User{
		Username:     "ivan",
		Email:        "ivan@example.com",
		PasswordHash: "hash",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected created user id")
	}

	byID, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if byID.Username != created.Username {
		t.Fatalf("expected username %q, got %q", created.Username, byID.Username)
	}

	byUsername, err := repo.GetByUsername(ctx, "ivan")
	if err != nil {
		t.Fatalf("get by username: %v", err)
	}
	if byUsername.ID != created.ID {
		t.Fatalf("expected id %d, got %d", created.ID, byUsername.ID)
	}

	byEmail, err := repo.GetByEmail(ctx, "ivan@example.com")
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if byEmail.ID != created.ID {
		t.Fatalf("expected id %d, got %d", created.ID, byEmail.ID)
	}
}

func TestUserRepositoryIntegrationNotFound(t *testing.T) {
	db := newIntegrationDB(t)
	repo := NewUserRepository(db)

	_, err := repo.GetByID(context.Background(), 999)
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
