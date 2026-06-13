package usecase

import (
	"context"
	"time"

	"edubase-ai/internal/domain"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(password, hash string) error
}

type TokenClaims struct {
	UserID string
	Email  string
	Role   domain.Role
}

type TokenService interface {
	IssueAccessToken(user *domain.User) (token string, expiresAt time.Time, err error)
	ValidateAccessToken(token string) (*TokenClaims, error)
}

type ConfigCipher interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(ciphertext string) (string, error)
}

type AISettings struct {
	AWSAccessKeyID     string
	AWSSecretAccessKey string
	AWSRegion          string
	ModelID            string
	MaxTokens          int
	Temperature        float64
}

type AIMessage struct {
	Role        domain.MessageRole
	Content     string
	Attachments []domain.Attachment
}

type AIStreamEvent struct {
	Delta string
	Usage domain.TokenUsage
}

type AIClient interface {
	StreamChat(ctx context.Context, settings AISettings, messages []AIMessage, onEvent func(AIStreamEvent) error) error
}
