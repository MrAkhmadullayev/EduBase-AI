package domain

import "time"

type MessageRole string

const (
	MessageRoleSystem    MessageRole = "system"
	MessageRoleUser      MessageRole = "user"
	MessageRoleAssistant MessageRole = "assistant"
)

type MessageStatus string

const (
	MessageStatusCompleted MessageStatus = "completed"
	MessageStatusFailed    MessageStatus = "failed"
)

type ChatSession struct {
	ID            string    `json:"id"`
	UserID        string    `json:"userId"`
	Title         string    `json:"title"`
	Archived      bool      `json:"archived"`
	IsGenerating  bool      `json:"isGenerating"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	LastMessageAt time.Time `json:"lastMessageAt"`
}

type TokenUsage struct {
	InputTokens  int `json:"inputTokens"`
	OutputTokens int `json:"outputTokens"`
	TotalTokens  int `json:"totalTokens"`
}

func (u TokenUsage) Normalized() TokenUsage {
	if computed := u.InputTokens + u.OutputTokens; computed > 0 {
		u.TotalTokens = computed
	}
	return u
}

type Message struct {
	ID         string        `json:"id"`
	SessionID  string        `json:"sessionId"`
	UserID     string        `json:"userId"`
	Role        MessageRole   `json:"role"`
	Content     string        `json:"content"`
	Attachments []Attachment  `json:"attachments,omitempty"`
	Status      MessageStatus `json:"status"`
	TokenUsage  TokenUsage    `json:"tokenUsage"`
	CreatedAt   time.Time     `json:"createdAt"`
}
