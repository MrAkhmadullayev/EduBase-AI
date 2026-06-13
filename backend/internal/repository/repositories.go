package repository

import (
	"context"
	"time"

	"edubase-ai/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id string) (*domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
	UpdateLastSeen(ctx context.Context, id string, seenAt time.Time) error
	Count(ctx context.Context) (int64, error)
	CountActiveSince(ctx context.Context, since time.Time) (int64, error)
}

type ChatSessionRepository interface {
	Create(ctx context.Context, session *domain.ChatSession) error
	ListByUser(ctx context.Context, userID string) ([]domain.ChatSession, error)
	FindByID(ctx context.Context, id string) (*domain.ChatSession, error)
	DeleteByIDAndUser(ctx context.Context, id, userID string) error
	Touch(ctx context.Context, id, userID string, at time.Time) error
	SetGenerating(ctx context.Context, id, userID string, generating bool) error
	UpdateTitle(ctx context.Context, id, userID, title string) error
	Count(ctx context.Context) (int64, error)
	StorageBytes(ctx context.Context) (int64, error)
}

type MessageRepository interface {
	Create(ctx context.Context, message *domain.Message) error
	ListBySession(ctx context.Context, sessionID, userID string) ([]domain.Message, error)
	DeleteBySessionAndUser(ctx context.Context, sessionID, userID string) error
	UpdateContentAndStatus(ctx context.Context, messageID string, content string, status domain.MessageStatus, usage domain.TokenUsage) error
	Count(ctx context.Context) (int64, error)
	StorageBytes(ctx context.Context) (int64, error)
}

type SystemConfigRepository interface {
	Upsert(ctx context.Context, config *domain.SystemConfig) error
	FindAll(ctx context.Context) ([]domain.SystemConfig, error)
	FindByKey(ctx context.Context, key string) (*domain.SystemConfig, error)
}

type UsageRepository interface {
	Create(ctx context.Context, event *domain.UsageEvent) error
	AggregateTotals(ctx context.Context) (domain.TokenUsage, error)
}
