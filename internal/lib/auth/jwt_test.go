package auth

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestGenerateAndParseAccessToken(t *testing.T) {
	const secret = "secret"

	token, err := GenerateAccessToken(secret, 42, "ivan", time.Minute)
	if err != nil {
		t.Fatalf("generate access token: %v", err)
	}

	claims, err := ParseAccessToken(secret, token)
	if err != nil {
		t.Fatalf("parse access token: %v", err)
	}

	if claims.UserID != 42 {
		t.Fatalf("expected user id 42, got %d", claims.UserID)
	}
	if claims.Username != "ivan" {
		t.Fatalf("expected username %q, got %q", "ivan", claims.Username)
	}
	if claims.Subject != "42" {
		t.Fatalf("expected subject %q, got %q", "42", claims.Subject)
	}
}

func TestParseAccessTokenWithWrongSecret(t *testing.T) {
	token, err := GenerateAccessToken("secret", 42, "ivan", time.Minute)
	if err != nil {
		t.Fatalf("generate access token: %v", err)
	}

	if _, err := ParseAccessToken("wrong", token); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseExpiredAccessToken(t *testing.T) {
	token, err := GenerateAccessToken("secret", 42, "ivan", -time.Minute)
	if err != nil {
		t.Fatalf("generate access token: %v", err)
	}

	if _, err := ParseAccessToken("secret", token); err == nil {
		t.Fatal("expected error")
	}
}

func TestGenerateRefreshToken(t *testing.T) {
	token, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("generate refresh token: %v", err)
	}

	if strings.TrimSpace(token) == "" {
		t.Fatal("expected non-empty token")
	}

	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatalf("decode refresh token: %v", err)
	}
	if len(decoded) != refreshTokenBytes {
		t.Fatalf("expected %d bytes, got %d", refreshTokenBytes, len(decoded))
	}
}

func TestHashToken(t *testing.T) {
	first := HashToken("token")
	second := HashToken("token")
	third := HashToken("another")

	if first == "" {
		t.Fatal("expected non-empty hash")
	}
	if first != second {
		t.Fatal("expected deterministic hash")
	}
	if first == third {
		t.Fatal("expected different hash for different token")
	}
	if len(first) != 64 {
		t.Fatalf("expected sha256 hex length 64, got %d", len(first))
	}
}
