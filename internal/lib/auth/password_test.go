package auth

import "testing"

func TestHashAndComparePassword(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
	if hash == "secret" {
		t.Fatal("password hash must not equal raw password")
	}
	if err := ComparePassword(hash, "secret"); err != nil {
		t.Fatalf("compare password: %v", err)
	}
}

func TestComparePasswordInvalid(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	if err := ComparePassword(hash, "wrong"); err == nil {
		t.Fatal("expected password mismatch")
	}
}
