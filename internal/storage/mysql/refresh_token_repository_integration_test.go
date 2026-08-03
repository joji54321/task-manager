//go:build integration

package mysql

import (
	"context"
	"taskmanager/internal/domain/models"
	"testing"
	"time"
)

func TestRefreshTokenRepositoryIntegrationCreateGetAndRevoke(t *testing.T) {
	db := newIntegrationDB(t)
	ctx := context.Background()

	execSQL(t, db, `
		INSERT INTO users (id, username, email, password_hash)
		VALUES (1, 'ivan', 'ivan@example.com', 'hash')
	`)

	repo := NewRefreshTokenRepository(db)
	tokenHash := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	created, err := repo.Create(ctx, models.RefreshToken{
		UserID:    1,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("create refresh token: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected created refresh token id")
	}

	byHash, err := repo.GetByHash(ctx, tokenHash)
	if err != nil {
		t.Fatalf("get by hash: %v", err)
	}
	if byHash.ID != created.ID || byHash.UserID != 1 {
		t.Fatalf("unexpected token by hash: %+v", byHash)
	}

	if err := repo.Revoke(ctx, created.ID); err != nil {
		t.Fatalf("revoke token: %v", err)
	}

	revoked, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get revoked token: %v", err)
	}
	if revoked.RevokedAt == nil {
		t.Fatal("expected revoked_at to be set")
	}
}
