package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/infrastructure/logger"
	"edubase-ai/internal/repository"
)

type ChatUsecase struct {
	chats        repository.ChatSessionRepository
	messages     repository.MessageRepository
	usage        repository.UsageRepository
	configs      *ConfigUsecase
	ai           AIClient
	defaultTitle string
}

type StreamEventType string

const (
	StreamEventDelta StreamEventType = "message.delta"
	StreamEventDone  StreamEventType = "message.done"
	StreamEventError        StreamEventType = "error"
	StreamEventTitleUpdated StreamEventType = "title.updated"
)

type StreamEvent struct {
	Type      StreamEventType
	Delta     string
	MessageID string
	Usage     domain.TokenUsage
	Err       error
	Title     string
}

func NewChatUsecase(
	chats repository.ChatSessionRepository,
	messages repository.MessageRepository,
	usage repository.UsageRepository,
	configs *ConfigUsecase,
	ai AIClient,
) *ChatUsecase {
	return &ChatUsecase{
		chats:        chats,
		messages:     messages,
		usage:        usage,
		configs:      configs,
		ai:           ai,
		defaultTitle: "New chat",
	}
}

func (uc *ChatUsecase) CreateSession(ctx context.Context, userID, title string) (*domain.ChatSession, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = uc.defaultTitle
	}
	now := time.Now().UTC()
	session := &domain.ChatSession{
		UserID:        userID,
		Title:         title,
		Archived:      false,
		CreatedAt:     now,
		UpdatedAt:     now,
		LastMessageAt: now,
	}
	
	logger.InfoCtx(ctx, "creating new chat session", logger.Fields{
		"user_id": userID,
		"title":   title,
	})
	
	if err := uc.chats.Create(ctx, session); err != nil {
		logger.ErrorCtx(ctx, "failed to create chat session", logger.Fields{
			"user_id": userID,
			"title":   title,
			"error":   err.Error(),
		})
		return nil, err
	}
	
	logger.InfoCtx(ctx, "chat session created successfully", logger.Fields{
		"user_id":    userID,
		"session_id": session.ID,
		"title":      title,
	})
	return session, nil
}

func (uc *ChatUsecase) ListSessions(ctx context.Context, userID string) ([]domain.ChatSession, error) {
	logger.InfoCtx(ctx, "listing chat sessions", logger.Fields{"user_id": userID})
	sessions, err := uc.chats.ListByUser(ctx, userID)
	if err != nil {
		logger.ErrorCtx(ctx, "failed to list chat sessions", logger.Fields{
			"user_id": userID,
			"error":   err.Error(),
		})
		return nil, err
	}
	logger.InfoCtx(ctx, "chat sessions retrieved", logger.Fields{
		"user_id": userID,
		"count":   len(sessions),
	})
	return sessions, nil
}

func (uc *ChatUsecase) GetMessages(ctx context.Context, userID, sessionID string) ([]domain.Message, error) {
	logger.InfoCtx(ctx, "retrieving messages for session", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
	})
	if err := uc.ensureOwnedSession(ctx, userID, sessionID); err != nil {
		logger.ErrorCtx(ctx, "unauthorized access to session", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return nil, err
	}
	messages, err := uc.messages.ListBySession(ctx, sessionID, userID)
	if err != nil {
		logger.ErrorCtx(ctx, "failed to retrieve messages", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return nil, err
	}
	logger.InfoCtx(ctx, "messages retrieved", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
		"count":      len(messages),
	})
	return messages, nil
}

func (uc *ChatUsecase) DeleteSession(ctx context.Context, userID, sessionID string) error {
	logger.InfoCtx(ctx, "deleting chat session", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
	})
	if err := uc.ensureOwnedSession(ctx, userID, sessionID); err != nil {
		logger.ErrorCtx(ctx, "unauthorized delete attempt", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return err
	}
	if err := uc.messages.DeleteBySessionAndUser(ctx, sessionID, userID); err != nil {
		logger.ErrorCtx(ctx, "failed to delete messages", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return err
	}
	if err := uc.chats.DeleteByIDAndUser(ctx, sessionID, userID); err != nil {
		logger.ErrorCtx(ctx, "failed to delete session", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return err
	}
	logger.InfoCtx(ctx, "chat session deleted successfully", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
	})
	return nil
}

func (uc *ChatUsecase) UpdateTitle(ctx context.Context, userID, sessionID, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return domain.ErrInvalidInput
	}
	logger.InfoCtx(ctx, "updating chat title", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
		"new_title":  title,
	})
	if err := uc.ensureOwnedSession(ctx, userID, sessionID); err != nil {
		return err
	}
	return uc.chats.UpdateTitle(ctx, sessionID, userID, title)
}

func (uc *ChatUsecase) StreamMessage(ctx context.Context, userID, sessionID, content string, attachments []domain.Attachment) (<-chan StreamEvent, error) {
	content = strings.TrimSpace(content)
	if content == "" && len(attachments) == 0 {
		logger.WarningCtx(ctx, "stream message: empty content provided", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
		})
		return nil, domain.ErrInvalidInput
	}
	
	logger.InfoCtx(ctx, "starting stream message", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
		"content":    content,
	})
	
	if err := uc.ensureOwnedSession(ctx, userID, sessionID); err != nil {
		logger.ErrorCtx(ctx, "stream message: unauthorized access", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return nil, err
	}

	now := time.Now().UTC()
	userMessage := &domain.Message{
		SessionID: sessionID,
		UserID:    userID,
		Role:      domain.MessageRoleUser,
		Content:     content,
		Attachments: attachments,
		Status:      domain.MessageStatusCompleted,
		CreatedAt:   now,
	}
	
	logger.DebugCtx(ctx, "saving user message", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
		"content_len": len(content),
	})
	
	if err := uc.messages.Create(ctx, userMessage); err != nil {
		logger.ErrorCtx(ctx, "stream message: failed to save user message", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return nil, err
	}
	
	if err := uc.chats.Touch(ctx, sessionID, userID, now); err != nil {
		logger.ErrorCtx(ctx, "stream message: failed to touch session", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return nil, err
	}

	history, err := uc.messages.ListBySession(ctx, sessionID, userID)
	if err != nil {
		logger.ErrorCtx(ctx, "stream message: failed to fetch history", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return nil, err
	}
	
	logger.DebugCtx(ctx, "chat history retrieved", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
		"message_count": len(history),
	})
	
	settings, err := uc.configs.GetAISettings(ctx)
	if err != nil {
		logger.ErrorCtx(ctx, "stream message: failed to get AI settings", logger.Fields{
			"user_id": userID,
			"error":   err.Error(),
		})
		return nil, err
	}

	events := make(chan StreamEvent, 32)
	aiMessages := make([]AIMessage, 0, len(history))
	for _, message := range history {
		if (message.Content == "" && len(message.Attachments) == 0) || message.Status == domain.MessageStatusFailed {
			logger.DebugCtx(ctx, "skipping message in history", logger.Fields{
				"status":  message.Status,
				"content_empty": message.Content == "",
			})
			continue
		}
		aiMessages = append(aiMessages, AIMessage{
			Role:        message.Role,
			Content:     message.Content,
			Attachments: message.Attachments,
		})
	}
	
	logger.InfoCtx(ctx, "starting AI streaming", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
		"ai_message_count": len(aiMessages),
		"model_id":   settings.ModelID,
	})

	if err := uc.chats.SetGenerating(contextWithoutCancel(ctx), sessionID, userID, true); err != nil {
		logger.ErrorCtx(ctx, "failed to set generating status", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
	}

	go uc.runAIStream(ctx, events, settings, aiMessages, userID, sessionID)
	return events, nil
}

func (uc *ChatUsecase) ensureOwnedSession(ctx context.Context, userID, sessionID string) error {
	session, err := uc.chats.FindByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.UserID != userID {
		return domain.ErrForbidden
	}
	return nil
}

func (uc *ChatUsecase) runAIStream(
	ctx context.Context,
	events chan<- StreamEvent,
	settings AISettings,
	aiMessages []AIMessage,
	userID string,
	sessionID string,
) {
	defer close(events)
	defer func() {
		_ = uc.chats.SetGenerating(contextWithoutCancel(ctx), sessionID, userID, false)
	}()

	var assistant strings.Builder
	var usage domain.TokenUsage

	logger.InfoCtx(ctx, "AI stream started", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
		"model":      settings.ModelID,
	})

	bgCtx := contextWithoutCancel(ctx)
	now := time.Now().UTC()

	assistantMessage := &domain.Message{
		SessionID:  sessionID,
		UserID:     userID,
		Role:       domain.MessageRoleAssistant,
		Content:    "",
		Status:     "generating",
		CreatedAt:  now,
	}
	
	if err := uc.messages.Create(bgCtx, assistantMessage); err != nil {
		logger.ErrorCtx(ctx, "failed to create initial assistant message", logger.Fields{
			"error": err.Error(),
		})
	}

	lastUpdate := time.Now()

	err := uc.ai.StreamChat(bgCtx, settings, aiMessages, func(event AIStreamEvent) error {
		if event.Usage.InputTokens > 0 {
			usage.InputTokens = event.Usage.InputTokens
		}
		if event.Usage.OutputTokens > 0 {
			usage.OutputTokens = event.Usage.OutputTokens
		}
		usage = usage.Normalized()

		if event.Delta == "" {
			return nil
		}
		
		logger.DebugCtx(ctx, "AI delta received", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"delta":      event.Delta,
		})
		
		assistant.WriteString(event.Delta)

		if assistantMessage.ID != "" && time.Since(lastUpdate) > 1 * time.Second {
			lastUpdate = time.Now()
			_ = uc.messages.UpdateContentAndStatus(bgCtx, assistantMessage.ID, assistant.String(), "generating", usage.Normalized())
		}

		return sendStreamEvent(ctx, events, StreamEvent{Type: StreamEventDelta, Delta: event.Delta})
	})

	now = time.Now().UTC()
	text := strings.TrimSpace(assistant.String())
	
	logger.DebugCtx(ctx, "AI stream processing complete", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
		"response_length": len(text),
		"input_tokens":    usage.InputTokens,
		"output_tokens":   usage.OutputTokens,
		"has_error":       err != nil,
	})
	
	if err != nil {
		logger.ErrorCtx(ctx, "AI stream error occurred", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
			"response_received": text != "",
		})
		
		if text != "" {
			logger.InfoCtx(ctx, "saving failed message with partial content", logger.Fields{
				"user_id":    userID,
				"session_id": sessionID,
				"content_len": len(text),
			})
			if assistantMessage.ID != "" {
				if err := uc.messages.UpdateContentAndStatus(bgCtx, assistantMessage.ID, text, domain.MessageStatusFailed, usage.Normalized()); err != nil {
					logger.ErrorCtx(ctx, "failed to update failed message", logger.Fields{"error": err.Error()})
				}
			} else {
				failed := &domain.Message{
					SessionID:  sessionID,
					UserID:     userID,
					Role:       domain.MessageRoleAssistant,
					Content:    text,
					Status:     domain.MessageStatusFailed,
					TokenUsage: usage.Normalized(),
					CreatedAt:  now,
				}
				if err := uc.messages.Create(bgCtx, failed); err != nil {
					logger.ErrorCtx(ctx, "failed to save failed message", logger.Fields{"error": err.Error()})
				}
			}
			_ = uc.chats.Touch(bgCtx, sessionID, userID, now)
		}
		_ = sendStreamEvent(ctx, events, StreamEvent{Type: StreamEventError, Err: err})
		return
	}

	// **FIX: Check if response is empty and log/reject if needed**
	if text == "" {
		logger.ErrorCtx(ctx, "AI returned empty response", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"input_tokens":  usage.InputTokens,
			"output_tokens": usage.OutputTokens,
		})
		if assistantMessage.ID != "" {
			_ = uc.messages.UpdateContentAndStatus(bgCtx, assistantMessage.ID, text, domain.MessageStatusFailed, usage.Normalized())
		}
		_ = sendStreamEvent(ctx, events, StreamEvent{
			Type: StreamEventError,
			Err:  fmt.Errorf("AI model returned empty response - please try again"),
		})
		return
	}

	logger.InfoCtx(ctx, "saving assistant message", logger.Fields{
		"user_id":    userID,
		"session_id": sessionID,
		"content_len": len(text),
		"status":     domain.MessageStatusCompleted,
	})
	
	if assistantMessage.ID != "" {
		if err := uc.messages.UpdateContentAndStatus(bgCtx, assistantMessage.ID, text, domain.MessageStatusCompleted, usage.Normalized()); err != nil {
			logger.ErrorCtx(ctx, "failed to update assistant message", logger.Fields{"error": err.Error()})
			_ = sendStreamEvent(ctx, events, StreamEvent{Type: StreamEventError, Err: err})
			return
		}
	} else {
		assistantMessage.Content = text
		assistantMessage.Status = domain.MessageStatusCompleted
		assistantMessage.TokenUsage = usage.Normalized()
		if err := uc.messages.Create(bgCtx, assistantMessage); err != nil {
			logger.ErrorCtx(ctx, "failed to save assistant message", logger.Fields{"error": err.Error()})
			_ = sendStreamEvent(ctx, events, StreamEvent{Type: StreamEventError, Err: err})
			return
		}
	}

	usage = usage.Normalized()
	if err := uc.usage.Create(contextWithoutCancel(ctx), &domain.UsageEvent{
		UserID:       userID,
		SessionID:    sessionID,
		MessageID:    assistantMessage.ID,
		Provider:     "aws-bedrock",
		ModelID:      settings.ModelID,
		InputTokens:  usage.InputTokens,
		OutputTokens: usage.OutputTokens,
		TotalTokens:  usage.TotalTokens,
		CreatedAt:    now,
	}); err != nil {
		logger.ErrorCtx(ctx, "failed to save usage event", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
	}
	
	_ = uc.chats.Touch(contextWithoutCancel(ctx), sessionID, userID, now)
	
	logger.InfoCtx(ctx, "AI stream completed successfully", logger.Fields{
		"user_id":     userID,
		"session_id":  sessionID,
		"message_id":  assistantMessage.ID,
		"content_len": len(text),
		"usage": map[string]int{
			"input":  usage.InputTokens,
			"output": usage.OutputTokens,
			"total":  usage.TotalTokens,
		},
	})
	
	_ = sendStreamEvent(ctx, events, StreamEvent{
		Type:      StreamEventDone,
		MessageID: assistantMessage.ID,
		Usage:     usage,
	})

	// Auto-generate title for first message in chat
	session, sessionErr := uc.chats.FindByID(contextWithoutCancel(ctx), sessionID)
	if sessionErr == nil && session.Title == uc.defaultTitle {
		// Find the user's first message content
		firstUserContent := ""
		for _, msg := range aiMessages {
			if msg.Role == domain.MessageRoleUser {
				firstUserContent = msg.Content
				break
			}
		}
		if firstUserContent != "" {
			newTitle := uc.generateTitle(contextWithoutCancel(ctx), settings, firstUserContent, userID, sessionID)
			if newTitle != "" {
				if err := uc.chats.UpdateTitle(contextWithoutCancel(ctx), sessionID, userID, newTitle); err != nil {
					logger.ErrorCtx(ctx, "failed to update auto-generated title", logger.Fields{
						"session_id": sessionID,
						"error":      err.Error(),
					})
				} else {
					logger.InfoCtx(ctx, "auto-generated title set", logger.Fields{
						"session_id": sessionID,
						"title":      newTitle,
					})
					_ = sendStreamEvent(ctx, events, StreamEvent{
						Type:  StreamEventTitleUpdated,
						Title: newTitle,
					})
				}
			}
		}
	}
}

func (uc *ChatUsecase) generateTitle(ctx context.Context, settings AISettings, userMessage string, userID, sessionID string) string {
	prompt := fmt.Sprintf("Generate a very short title (3-6 words, no quotes, no punctuation at the end) that summarizes this message. Reply with ONLY the title, nothing else.\n\nMessage: %s", userMessage)

	titleMessages := []AIMessage{
		{Role: domain.MessageRoleUser, Content: prompt},
	}

	var title strings.Builder
	titleSettings := settings
	titleSettings.MaxTokens = 30
	titleSettings.Temperature = 0.3

	err := uc.ai.StreamChat(ctx, titleSettings, titleMessages, func(event AIStreamEvent) error {
		if event.Delta != "" {
			title.WriteString(event.Delta)
		}
		return nil
	})
	if err != nil {
		logger.ErrorCtx(ctx, "failed to generate title", logger.Fields{
			"user_id":    userID,
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return ""
	}

	result := strings.TrimSpace(title.String())
	result = strings.Trim(result, "\"'")
	if result == "" {
		return ""
	}
	// Limit to 80 chars
	if len(result) > 80 {
		result = result[:80]
	}
	return result
}

func sendStreamEvent(ctx context.Context, events chan<- StreamEvent, event StreamEvent) error {
	select {
	case <-ctx.Done():
		// If client disconnected, don't abort the stream. Just try to send or drop if full.
		select {
		case events <- event:
		default:
		}
		return nil
	case events <- event:
		return nil
	}
}

func contextWithoutCancel(ctx context.Context) context.Context {
	return context.WithoutCancel(ctx)
}
