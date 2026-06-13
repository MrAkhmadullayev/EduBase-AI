package mongodb

import (
	"context"
	"errors"
	"time"

	"edubase-ai/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	usersCollection         = "users"
	chatSessionsCollection  = "chat_sessions"
	messagesCollection      = "messages"
	systemConfigsCollection = "system_configs"
	usageEventsCollection   = "usage_events"
	attachmentsCollection   = "attachments"
)

type tokenUsageDoc struct {
	InputTokens  int `bson:"input_tokens" json:"inputTokens"`
	OutputTokens int `bson:"output_tokens" json:"outputTokens"`
	TotalTokens  int `bson:"total_tokens" json:"totalTokens"`
}

type userDoc struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Email        string             `bson:"email"`
	PasswordHash string             `bson:"password_hash"`
	FullName     string             `bson:"full_name"`
	Role         domain.Role        `bson:"role"`
	Status       domain.UserStatus  `bson:"status"`
	CreatedAt    time.Time          `bson:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at"`
	LastSeenAt   time.Time          `bson:"last_seen_at"`
}

type chatSessionDoc struct {
	ID            primitive.ObjectID `bson:"_id,omitempty"`
	UserID        primitive.ObjectID `bson:"user_id"`
	Title         string             `bson:"title"`
	Archived      bool               `bson:"archived"`
	IsGenerating  bool               `bson:"is_generating"`
	CreatedAt     time.Time          `bson:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at"`
	LastMessageAt time.Time          `bson:"last_message_at"`
}

type messageDoc struct {
	ID         primitive.ObjectID   `bson:"_id,omitempty"`
	SessionID  primitive.ObjectID   `bson:"session_id"`
	UserID     primitive.ObjectID   `bson:"user_id"`
	Role        domain.MessageRole   `bson:"role"`
	Content     string               `bson:"content"`
	Attachments []attachmentDoc      `bson:"attachments,omitempty"`
	Status      domain.MessageStatus `bson:"status"`
	TokenUsage  tokenUsageDoc        `bson:"token_usage"`
	CreatedAt   time.Time            `bson:"created_at"`
}

type systemConfigDoc struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	Key            string             `bson:"key"`
	ValueEncrypted string             `bson:"value_encrypted"`
	IsSecret       bool               `bson:"is_secret"`
	UpdatedBy      primitive.ObjectID `bson:"updated_by,omitempty"`
	CreatedAt      time.Time          `bson:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at"`
}

type usageEventDoc struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	UserID       primitive.ObjectID `bson:"user_id"`
	SessionID    primitive.ObjectID `bson:"session_id"`
	MessageID    primitive.ObjectID `bson:"message_id"`
	Provider     string             `bson:"provider"`
	ModelID      string             `bson:"model_id"`
	InputTokens  int                `bson:"input_tokens"`
	OutputTokens int                `bson:"output_tokens"`
	TotalTokens  int                `bson:"total_tokens"`
	CreatedAt    time.Time          `bson:"created_at"`
}

type attachmentDoc struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	MessageID    primitive.ObjectID `bson:"message_id"`
	Type         domain.AttachmentType `bson:"type"`
	FileName     string             `bson:"file_name"`
	FileSize     int64              `bson:"file_size"`
	MimeType     string             `bson:"mime_type"`
	BytescaleURL string             `bson:"bytescale_url"`
	ThumbnailURL string             `bson:"thumbnail_url,omitempty"`
	Analysis     string             `bson:"analysis,omitempty"`
	CreatedAt    time.Time          `bson:"created_at"`
}

func objectIDFromHex(id string) (primitive.ObjectID, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return primitive.NilObjectID, domain.ErrInvalidInput
	}
	return objectID, nil
}

func objectIDOrNew(id string) (primitive.ObjectID, error) {
	if id == "" {
		return primitive.NewObjectID(), nil
	}
	return objectIDFromHex(id)
}

func mapMongoError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, mongo.ErrNoDocuments) {
		return domain.ErrNotFound
	}
	if mongo.IsDuplicateKeyError(err) {
		return domain.ErrConflict
	}
	return err
}

func tokenUsageToDoc(usage domain.TokenUsage) tokenUsageDoc {
	usage = usage.Normalized()
	return tokenUsageDoc{
		InputTokens:  usage.InputTokens,
		OutputTokens: usage.OutputTokens,
		TotalTokens:  usage.TotalTokens,
	}
}

func tokenUsageFromDoc(doc tokenUsageDoc) domain.TokenUsage {
	return domain.TokenUsage{
		InputTokens:  doc.InputTokens,
		OutputTokens: doc.OutputTokens,
		TotalTokens:  doc.TotalTokens,
	}.Normalized()
}

func collectionStorageBytes(ctx context.Context, db *mongo.Database, name string) (int64, error) {
	var stats struct {
		StorageSize int64 `bson:"storageSize"`
		Size        int64 `bson:"size"`
	}
	err := db.RunCommand(ctx, bson.D{{Key: "collStats", Value: name}}).Decode(&stats)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return 0, nil
		}
		return 0, err
	}
	if stats.StorageSize > 0 {
		return stats.StorageSize, nil
	}
	return stats.Size, nil
}
