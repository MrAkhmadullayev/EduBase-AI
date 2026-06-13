package usecase

import (
	"context"
	"time"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/repository"
)

type MetricsUsecase struct {
	users    repository.UserRepository
	chats    repository.ChatSessionRepository
	messages repository.MessageRepository
	usage    repository.UsageRepository
}

func NewMetricsUsecase(
	users repository.UserRepository,
	chats repository.ChatSessionRepository,
	messages repository.MessageRepository,
	usage repository.UsageRepository,
) *MetricsUsecase {
	return &MetricsUsecase{users: users, chats: chats, messages: messages, usage: usage}
}

func (uc *MetricsUsecase) GetAdminMetrics(ctx context.Context) (*domain.AdminMetrics, error) {
	now := time.Now().UTC()
	tokens, err := uc.usage.AggregateTotals(ctx)
	if err != nil {
		return nil, err
	}
	chatStorage, err := uc.chats.StorageBytes(ctx)
	if err != nil {
		return nil, err
	}
	messageStorage, err := uc.messages.StorageBytes(ctx)
	if err != nil {
		return nil, err
	}
	active24h, err := uc.users.CountActiveSince(ctx, now.Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	active7d, err := uc.users.CountActiveSince(ctx, now.Add(-7*24*time.Hour))
	if err != nil {
		return nil, err
	}
	totalUsers, err := uc.users.Count(ctx)
	if err != nil {
		return nil, err
	}
	totalChats, err := uc.chats.Count(ctx)
	if err != nil {
		return nil, err
	}
	totalMessages, err := uc.messages.Count(ctx)
	if err != nil {
		return nil, err
	}

	return &domain.AdminMetrics{
		TotalInputTokens:  int64(tokens.InputTokens),
		TotalOutputTokens: int64(tokens.OutputTokens),
		TotalTokens:       int64(tokens.TotalTokens),
		ChatStorageBytes:  chatStorage + messageStorage,
		ActiveUsers24h:    active24h,
		ActiveUsers7d:     active7d,
		TotalUsers:        totalUsers,
		TotalChats:        totalChats,
		TotalMessages:     totalMessages,
		GeneratedAt:       now,
	}, nil
}
