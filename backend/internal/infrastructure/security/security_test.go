package security

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"edubase-ai/internal/domain"
)

func TestBcryptHasher(t *testing.T) {
	hasher := NewBcryptHasher()
	hash, err := hasher.Hash("StrongPassword123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if hash == "StrongPassword123" {
		t.Fatal("password hash must not equal plaintext")
	}
	if err := hasher.Compare("StrongPassword123", hash); err != nil {
		t.Fatalf("compare valid password: %v", err)
	}
	if err := hasher.Compare("wrong-password", hash); err == nil {
		t.Fatal("expected invalid password comparison to fail")
	}
}

func TestJWTService(t *testing.T) {
	service := NewJWTService("test-secret-with-enough-length", time.Hour)
	user := &domain.User{
		ID:       "665f2d56e1a2b3c4d5e6f701",
		Email:    "admin@example.com",
		Role:     domain.RoleAdmin,
		FullName: "Admin",
	}

	token, expiresAt, err := service.IssueAccessToken(user)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	if token == "" || expiresAt.IsZero() {
		t.Fatal("expected token and expiry")
	}

	claims, err := service.ValidateAccessToken(token)
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if claims.UserID != user.ID || claims.Email != user.Email || claims.Role != user.Role {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestAESCipher(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("12345678901234567890123456789012"))
	cipher, err := NewAESCipher(key)
	if err != nil {
		t.Fatalf("create cipher: %v", err)
	}

	encrypted, err := cipher.Encrypt("secret-value")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if !strings.HasPrefix(encrypted, "v1:") {
		t.Fatalf("expected encrypted value prefix, got %q", encrypted)
	}
	if strings.Contains(encrypted, "secret-value") {
		t.Fatal("ciphertext must not contain plaintext")
	}

	decrypted, err := cipher.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if decrypted != "secret-value" {
		t.Fatalf("unexpected decrypted value: %q", decrypted)
	}
}
