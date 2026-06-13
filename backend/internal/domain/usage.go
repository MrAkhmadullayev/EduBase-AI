package domain

import "time"

type UsageEvent struct {
	ID           string    `json:"id"`
	UserID       string    `json:"userId"`
	SessionID    string    `json:"sessionId"`
	MessageID    string    `json:"messageId"`
	Provider     string    `json:"provider"`
	ModelID      string    `json:"modelId"`
	InputTokens  int       `json:"inputTokens"`
	OutputTokens int       `json:"outputTokens"`
	TotalTokens  int       `json:"totalTokens"`
	CreatedAt    time.Time `json:"createdAt"`
}

type AdminMetrics struct {
	TotalInputTokens  int64     `json:"totalInputTokens"`
	TotalOutputTokens int64     `json:"totalOutputTokens"`
	TotalTokens       int64     `json:"totalTokens"`
	ChatStorageBytes  int64     `json:"chatStorageBytes"`
	ActiveUsers24h    int64     `json:"activeUsers24h"`
	ActiveUsers7d     int64     `json:"activeUsers7d"`
	TotalUsers        int64     `json:"totalUsers"`
	TotalChats        int64     `json:"totalChats"`
	TotalMessages     int64     `json:"totalMessages"`
	GeneratedAt       time.Time `json:"generatedAt"`
}
