package mongodb

import (
	"context"
	"time"

	"edubase-ai/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MessageRepository struct {
	db         *mongo.Database
	collection *mongo.Collection
}

func NewMessageRepository(db *mongo.Database) *MessageRepository {
	return &MessageRepository{db: db, collection: db.Collection(messagesCollection)}
}

func (r *MessageRepository) Create(ctx context.Context, message *domain.Message) error {
	id, err := objectIDOrNew(message.ID)
	if err != nil {
		return err
	}
	sessionID, err := objectIDFromHex(message.SessionID)
	if err != nil {
		return err
	}
	userID, err := objectIDFromHex(message.UserID)
	if err != nil {
		return err
	}
	if message.CreatedAt.IsZero() {
		message.CreatedAt = time.Now().UTC()
	}
	if message.Status == "" {
		message.Status = domain.MessageStatusCompleted
	}

	doc := messageDoc{
		ID:         id,
		SessionID:  sessionID,
		UserID:     userID,
		Role:        message.Role,
		Content:     message.Content,
		Attachments: attachmentsToDoc(message.Attachments),
		Status:      message.Status,
		TokenUsage:  tokenUsageToDoc(message.TokenUsage),
		CreatedAt:   message.CreatedAt,
	}
	if _, err := r.collection.InsertOne(ctx, doc); err != nil {
		return mapMongoError(err)
	}
	message.ID = id.Hex()
	return nil
}

func (r *MessageRepository) ListBySession(ctx context.Context, sessionID, userID string) ([]domain.Message, error) {
	sessionObjectID, err := objectIDFromHex(sessionID)
	if err != nil {
		return nil, err
	}
	userObjectID, err := objectIDFromHex(userID)
	if err != nil {
		return nil, err
	}
	cursor, err := r.collection.Find(
		ctx,
		bson.M{"session_id": sessionObjectID, "user_id": userObjectID},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	messages := make([]domain.Message, 0)
	for cursor.Next(ctx) {
		var doc messageDoc
		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}
		messages = append(messages, messageFromDoc(doc))
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return messages, nil
}

func (r *MessageRepository) DeleteBySessionAndUser(ctx context.Context, sessionID, userID string) error {
	sessionObjectID, err := objectIDFromHex(sessionID)
	if err != nil {
		return err
	}
	userObjectID, err := objectIDFromHex(userID)
	if err != nil {
		return err
	}
	_, err = r.collection.DeleteMany(ctx, bson.M{"session_id": sessionObjectID, "user_id": userObjectID})
	return err
}

func (r *MessageRepository) UpdateContentAndStatus(ctx context.Context, messageID string, content string, status domain.MessageStatus, usage domain.TokenUsage) error {
	id, err := objectIDFromHex(messageID)
	if err != nil {
		return err
	}
	res, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{
		"$set": bson.M{
			"content":     content,
			"status":      status,
			"token_usage": tokenUsageToDoc(usage),
		},
	})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *MessageRepository) Count(ctx context.Context) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{})
}

func (r *MessageRepository) StorageBytes(ctx context.Context) (int64, error) {
	return collectionStorageBytes(ctx, r.db, messagesCollection)
}

func messageFromDoc(doc messageDoc) domain.Message {
	return domain.Message{
		ID:          doc.ID.Hex(),
		SessionID:   doc.SessionID.Hex(),
		UserID:      doc.UserID.Hex(),
		Role:        doc.Role,
		Content:     doc.Content,
		Attachments: attachmentsFromDoc(doc.Attachments),
		Status:      doc.Status,
		TokenUsage:  tokenUsageFromDoc(doc.TokenUsage),
		CreatedAt:   doc.CreatedAt,
	}
}

func attachmentsToDoc(attachments []domain.Attachment) []attachmentDoc {
	if len(attachments) == 0 {
		return nil
	}
	docs := make([]attachmentDoc, len(attachments))
	for i, a := range attachments {
		id, _ := objectIDOrNew(a.ID)
		msgID, _ := objectIDFromHex(a.MessageID)
		docs[i] = attachmentDoc{
			ID:           id,
			MessageID:    msgID,
			Type:         a.Type,
			FileName:     a.FileName,
			FileSize:     a.FileSize,
			MimeType:     a.MimeType,
			BytescaleURL: a.BytescaleURL,
			ThumbnailURL: a.ThumbnailURL,
			Analysis:     a.Analysis,
			CreatedAt:    a.CreatedAt,
		}
	}
	return docs
}

func attachmentsFromDoc(docs []attachmentDoc) []domain.Attachment {
	if len(docs) == 0 {
		return nil
	}
	attachments := make([]domain.Attachment, len(docs))
	for i, d := range docs {
		attachments[i] = domain.Attachment{
			ID:           d.ID.Hex(),
			MessageID:    d.MessageID.Hex(),
			Type:         d.Type,
			FileName:     d.FileName,
			FileSize:     d.FileSize,
			MimeType:     d.MimeType,
			BytescaleURL: d.BytescaleURL,
			ThumbnailURL: d.ThumbnailURL,
			Analysis:     d.Analysis,
			CreatedAt:    d.CreatedAt,
		}
	}
	return attachments
}
