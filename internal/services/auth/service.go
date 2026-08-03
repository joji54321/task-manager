package authservice

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"taskmanager/internal/domain/models"
	authlib "taskmanager/internal/lib/auth"
	"taskmanager/internal/lib/logger"
	"taskmanager/internal/repository"
	"taskmanager/internal/storage"
	"time"
)

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrRefreshTokenExpired = errors.New("refresh token expired")
	ErrRefreshTokenRevoked = errors.New("refresh token revoked")
)

type AuthService struct {
	users         repository.UserRepository
	refreshTokens repository.RefreshTokenRepository
	tx            repository.TransactionManager
	log           logger.Logger
	jwtSecret     string
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

func New(
	users repository.UserRepository,
	refreshTokens repository.RefreshTokenRepository,
	tx repository.TransactionManager,
	log logger.Logger,
	jwtSecret string,
	accessTTL time.Duration,
	refreshTTL time.Duration,
) *AuthService {
	return &AuthService{
		users:         users,
		refreshTokens: refreshTokens,
		tx:            tx,
		log:           log,
		jwtSecret:     jwtSecret,
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	in RegisterInput,
) (models.User, error) {
	op := "authservice.Register"
	s.logDebug(op, "username", in.Username, "email", in.Email)

	username := strings.TrimSpace(in.Username)
	email := strings.TrimSpace(in.Email)

	passwordHash, err := authlib.HashPassword(in.Password)
	if err != nil {
		return models.User{}, fmt.Errorf("hash password: %w", err)
	}

	user := models.User{
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
	}

	if err := user.Validate(); err != nil {
		return models.User{}, err
	}

	created, err := s.users.Create(ctx, user)
	if err != nil {
		return models.User{}, fmt.Errorf("create user: %w", err)
	}

	return created, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	in LoginInput,
) (models.TokenPair, error) {
	op := "authservice.Login"
	s.logDebug(op, "username", in.Username)

	user, err := s.users.GetByUsername(ctx, strings.TrimSpace(in.Username))
	if errors.Is(err, storage.ErrNotFound) {
		return models.TokenPair{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.TokenPair{}, fmt.Errorf("get user by username: %w", err)
	}

	if err := authlib.ComparePassword(user.PasswordHash, in.Password); err != nil {
		return models.TokenPair{}, ErrInvalidCredentials
	}

	return s.issueTokenPair(ctx, user)
}

func (s *AuthService) Refresh(
	ctx context.Context,
	in RefreshInput,
) (models.TokenPair, error) {
	op := "authservice.Refresh"
	s.logDebug(op)

	tokenHash := authlib.HashToken(strings.TrimSpace(in.RefreshToken))

	token, err := s.refreshTokens.GetByHash(ctx, tokenHash)
	if errors.Is(err, storage.ErrNotFound) {
		return models.TokenPair{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.TokenPair{}, fmt.Errorf("get refresh token: %w", err)
	}

	if token.RevokedAt != nil {
		return models.TokenPair{}, ErrRefreshTokenRevoked
	}
	if time.Now().After(token.ExpiresAt) {
		return models.TokenPair{}, ErrRefreshTokenExpired
	}

	user, err := s.users.GetByID(ctx, token.UserID)
	if err != nil {
		return models.TokenPair{}, fmt.Errorf("get refresh token user: %w", err)
	}

	var pair models.TokenPair
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.refreshTokens.Revoke(txCtx, token.ID); err != nil {
			return fmt.Errorf("revoke old refresh token: %w", err)
		}

		pair, err = s.issueTokenPair(txCtx, user)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return models.TokenPair{}, err
	}

	return pair, nil
}

func (s *AuthService) Logout(
	ctx context.Context,
	in LogoutInput,
) error {
	op := "authservice.Logout"
	s.logDebug(op)

	tokenHash := authlib.HashToken(strings.TrimSpace(in.RefreshToken))

	token, err := s.refreshTokens.GetByHash(ctx, tokenHash)
	if errors.Is(err, storage.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get refresh token: %w", err)
	}

	if token.RevokedAt != nil {
		return nil
	}

	if err := s.refreshTokens.Revoke(ctx, token.ID); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
}

func (s *AuthService) issueTokenPair(
	ctx context.Context,
	user models.User,
) (models.TokenPair, error) {
	op := "authservice.issueTokenPair"
	s.logDebug(op, "user_id", user.ID, "username", user.Username)

	accessToken, err := authlib.GenerateAccessToken(
		s.jwtSecret,
		user.ID,
		user.Username,
		s.accessTTL,
	)
	if err != nil {
		return models.TokenPair{}, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, err := authlib.GenerateRefreshToken()
	if err != nil {
		return models.TokenPair{}, err
	}

	token := models.RefreshToken{
		UserID:    user.ID,
		TokenHash: authlib.HashToken(refreshToken),
		ExpiresAt: time.Now().Add(s.refreshTTL),
	}

	if err := token.Validate(); err != nil {
		return models.TokenPair{}, err
	}

	if _, err := s.refreshTokens.Create(ctx, token); err != nil {
		return models.TokenPair{}, fmt.Errorf("create refresh token: %w", err)
	}

	return models.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) logInfo(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Info("operation started", append([]any{"op", op}, args...)...)
}

func (s *AuthService) logDebug(op string, args ...any) {
	if s.log == nil {
		return
	}

	s.log.Debug("operation input", append([]any{"op", op}, args...)...)
}
