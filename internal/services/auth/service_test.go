package authservice_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"taskmanager/internal/domain/models"
	authlib "taskmanager/internal/lib/auth"
	authservice "taskmanager/internal/services/auth"
	"taskmanager/internal/services/auth/mocks"
	"taskmanager/internal/storage"

	"go.uber.org/mock/gomock"
)

const (
	testJWTSecret  = "test-secret"
	testAccessTTL  = time.Minute
	testRefreshTTL = time.Hour
)

func TestRegisterSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	users.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, user models.User) (models.User, error) {
			if user.Username != "ivan" {
				t.Fatalf("expected trimmed username %q, got %q", "ivan", user.Username)
			}
			if user.Email != "ivan@example.com" {
				t.Fatalf("expected trimmed email %q, got %q", "ivan@example.com", user.Email)
			}
			if user.PasswordHash == "secret" {
				t.Fatal("password must be hashed")
			}
			if err := authlib.ComparePassword(user.PasswordHash, "secret"); err != nil {
				t.Fatalf("compare password hash: %v", err)
			}

			user.ID = 1
			return user, nil
		})

	user, err := service.Register(context.Background(), authservice.RegisterInput{
		Username: " ivan ",
		Email:    " ivan@example.com ",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if user.ID != 1 {
		t.Fatalf("expected user id 1, got %d", user.ID)
	}
}

func TestRegisterValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	_, err := service.Register(context.Background(), authservice.RegisterInput{
		Username: "ivan",
		Email:    "bad-email",
		Password: "secret",
	})
	if !errors.Is(err, models.ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestLoginSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	passwordHash, err := authlib.HashPassword("secret")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	users.EXPECT().
		GetByUsername(gomock.Any(), "ivan").
		Return(models.User{ID: 42, Username: "ivan", PasswordHash: passwordHash}, nil)

	refreshTokens.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, token models.RefreshToken) (models.RefreshToken, error) {
			if token.UserID != 42 {
				t.Fatalf("expected token user id 42, got %d", token.UserID)
			}
			if token.TokenHash == "" {
				t.Fatal("expected refresh token hash")
			}
			token.ID = 1
			return token, nil
		})

	pair, err := service.Login(context.Background(), authservice.LoginInput{
		Username: " ivan ",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	assertTokenPair(t, pair, 42, "ivan")
}

func TestLoginUserNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	users.EXPECT().
		GetByUsername(gomock.Any(), "ivan").
		Return(models.User{}, storage.ErrNotFound)

	_, err := service.Login(context.Background(), authservice.LoginInput{
		Username: "ivan",
		Password: "secret",
	})
	if !errors.Is(err, authservice.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	passwordHash, err := authlib.HashPassword("secret")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	users.EXPECT().
		GetByUsername(gomock.Any(), "ivan").
		Return(models.User{ID: 42, Username: "ivan", PasswordHash: passwordHash}, nil)

	_, err = service.Login(context.Background(), authservice.LoginInput{
		Username: "ivan",
		Password: "wrong",
	})
	if !errors.Is(err, authservice.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestRefreshSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	refreshTokens.EXPECT().
		GetByHash(gomock.Any(), authlib.HashToken("refresh")).
		Return(models.RefreshToken{
			ID:        7,
			UserID:    42,
			TokenHash: authlib.HashToken("refresh"),
			ExpiresAt: time.Now().Add(time.Hour),
		}, nil)

	users.EXPECT().
		GetByID(gomock.Any(), uint64(42)).
		Return(models.User{ID: 42, Username: "ivan"}, nil)

	tx.EXPECT().
		WithinTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})

	gomock.InOrder(
		refreshTokens.EXPECT().
			Revoke(gomock.Any(), uint64(7)).
			Return(nil),
		refreshTokens.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, token models.RefreshToken) (models.RefreshToken, error) {
				if token.UserID != 42 {
					t.Fatalf("expected token user id 42, got %d", token.UserID)
				}
				token.ID = 8
				return token, nil
			}),
	)

	pair, err := service.Refresh(context.Background(), authservice.RefreshInput{
		RefreshToken: " refresh ",
	})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	assertTokenPair(t, pair, 42, "ivan")
}

func TestRefreshNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	refreshTokens.EXPECT().
		GetByHash(gomock.Any(), authlib.HashToken("refresh")).
		Return(models.RefreshToken{}, storage.ErrNotFound)

	_, err := service.Refresh(context.Background(), authservice.RefreshInput{
		RefreshToken: "refresh",
	})
	if !errors.Is(err, authservice.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestRefreshRevoked(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)
	revokedAt := time.Now()

	refreshTokens.EXPECT().
		GetByHash(gomock.Any(), authlib.HashToken("refresh")).
		Return(models.RefreshToken{
			ID:        7,
			UserID:    42,
			TokenHash: authlib.HashToken("refresh"),
			ExpiresAt: time.Now().Add(time.Hour),
			RevokedAt: &revokedAt,
		}, nil)

	_, err := service.Refresh(context.Background(), authservice.RefreshInput{
		RefreshToken: "refresh",
	})
	if !errors.Is(err, authservice.ErrRefreshTokenRevoked) {
		t.Fatalf("expected ErrRefreshTokenRevoked, got %v", err)
	}
}

func TestRefreshExpired(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	refreshTokens.EXPECT().
		GetByHash(gomock.Any(), authlib.HashToken("refresh")).
		Return(models.RefreshToken{
			ID:        7,
			UserID:    42,
			TokenHash: authlib.HashToken("refresh"),
			ExpiresAt: time.Now().Add(-time.Hour),
		}, nil)

	_, err := service.Refresh(context.Background(), authservice.RefreshInput{
		RefreshToken: "refresh",
	})
	if !errors.Is(err, authservice.ErrRefreshTokenExpired) {
		t.Fatalf("expected ErrRefreshTokenExpired, got %v", err)
	}
}

func TestLogoutSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	refreshTokens.EXPECT().
		GetByHash(gomock.Any(), authlib.HashToken("refresh")).
		Return(models.RefreshToken{
			ID:        7,
			UserID:    42,
			TokenHash: authlib.HashToken("refresh"),
			ExpiresAt: time.Now().Add(time.Hour),
		}, nil)
	refreshTokens.EXPECT().
		Revoke(gomock.Any(), uint64(7)).
		Return(nil)

	if err := service.Logout(context.Background(), authservice.LogoutInput{RefreshToken: " refresh "}); err != nil {
		t.Fatalf("logout: %v", err)
	}
}

func TestLogoutTokenNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)

	refreshTokens.EXPECT().
		GetByHash(gomock.Any(), authlib.HashToken("refresh")).
		Return(models.RefreshToken{}, storage.ErrNotFound)

	if err := service.Logout(context.Background(), authservice.LogoutInput{RefreshToken: "refresh"}); err != nil {
		t.Fatalf("logout: %v", err)
	}
}

func TestLogoutRevokedToken(t *testing.T) {
	ctrl := gomock.NewController(t)
	users, refreshTokens, tx := newMocks(ctrl)
	service := newService(users, refreshTokens, tx)
	revokedAt := time.Now()

	refreshTokens.EXPECT().
		GetByHash(gomock.Any(), authlib.HashToken("refresh")).
		Return(models.RefreshToken{
			ID:        7,
			UserID:    42,
			TokenHash: authlib.HashToken("refresh"),
			ExpiresAt: time.Now().Add(time.Hour),
			RevokedAt: &revokedAt,
		}, nil)

	if err := service.Logout(context.Background(), authservice.LogoutInput{RefreshToken: "refresh"}); err != nil {
		t.Fatalf("logout: %v", err)
	}
}

func newMocks(
	ctrl *gomock.Controller,
) (*mocks.MockUserRepository, *mocks.MockRefreshTokenRepository, *mocks.MockTransactionManager) {
	return mocks.NewMockUserRepository(ctrl),
		mocks.NewMockRefreshTokenRepository(ctrl),
		mocks.NewMockTransactionManager(ctrl)
}

func newService(
	users *mocks.MockUserRepository,
	refreshTokens *mocks.MockRefreshTokenRepository,
	tx *mocks.MockTransactionManager,
) *authservice.AuthService {
	return authservice.New(
		users,
		refreshTokens,
		tx,
		nil,
		testJWTSecret,
		testAccessTTL,
		testRefreshTTL,
	)
}

func assertTokenPair(
	t *testing.T,
	pair models.TokenPair,
	userID uint64,
	username string,
) {
	t.Helper()

	if pair.AccessToken == "" {
		t.Fatal("expected access token")
	}
	if pair.RefreshToken == "" {
		t.Fatal("expected refresh token")
	}

	claims, err := authlib.ParseAccessToken(testJWTSecret, pair.AccessToken)
	if err != nil {
		t.Fatalf("parse access token: %v", err)
	}
	if claims.UserID != userID {
		t.Fatalf("expected user id %d, got %d", userID, claims.UserID)
	}
	if claims.Username != username {
		t.Fatalf("expected username %q, got %q", username, claims.Username)
	}
}
