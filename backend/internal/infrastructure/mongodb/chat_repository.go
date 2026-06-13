package mongodb

import (
	"context"
	"time"

	"edubase-ai/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ChatSessionRepository struct {
	db         *mongo.Database
	collection *mongo.Collection
}

func NewChatSessionRepository(db *mongo.Database) *ChatSessionRepository {
	return &ChatSessionRepository{db: db, collection: db.Collection(chatSessionsCollection)}
}

func (r *ChatSessionRepository) Create(ctx context.Context, session *domain.ChatSession) error {
	id, err := objectIDOrNew(session.ID)
	if err != nil {
		return err
	}
	userID, err := objectIDFromHex(session.UserID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if session.CreatedAt.IsZero() {
		session.CreatedAt = now
	}
	if session.UpdatedAt.IsZero() {
		session.UpdatedAt = now
	}
	if session.LastMessageAt.IsZero() {
		session.LastMessageAt = now
	}

	doc := chatSessionDoc{
		ID:            id,
		UserID:        userID,
		Title:         session.Title,
		Archived:      session.Archived,
		IsGenerating:  session.IsGenerating,
		CreatedAt:     session.CreatedAt,
		UpdatedAt:     session.UpdatedAt,
		LastMessageAt: session.LastMessageAt,
	}
	if _, err := r.collection.InsertOne(ctx, doc); err != nil {
		return mapMongoError(err)
	}
	session.ID = id.Hex()
	return nil
}

func (r *ChatSessionRepository) ListByUser(ctx context.Context, userID string) ([]domain.ChatSession, error) {
	objectID, err := objectIDFromHex(userID)
	if err != nil {
		return nil, err
	}
	cursor, err := r.collection.Find(
		ctx,
		bson.M{"user_id": objectID, "archived": false},
		options.Find().SetSort(bson.D{{Key: "last_message_at", Value: -1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	sessions := make([]domain.ChatSession, 0)
	for cursor.Next(ctx) {
		var doc chatSessionDoc
		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}
		sessions = append(sessions, chatSessionFromDoc(doc))
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return sessions, nil
}

func (r *ChatSessionRepository) FindByID(ctx context.Context, id string) (*domain.ChatSession, error) {
	objectID, err := objectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	var doc chatSessionDoc
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&doc)
	if err != nil {
		return nil, mapMongoError(err)
	}
	session := chatSessionFromDoc(doc)
	return &session, nil
}

func (r *ChatSessionRepository) DeleteByIDAndUser(ctx context.Context, id, userID string) error {
	sessionID, err := objectIDFromHex(id)
	if err != nil {
		return err
	}
	ownerID, err := objectIDFromHex(userID)
	if err != nil {
		return err
	}
	res, err := r.collection.DeleteOne(ctx, bson.M{"_id": sessionID, "user_id": ownerID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ChatSessionRepository) Touch(ctx context.Context, id, userID string, at time.Time) error {
	sessionID, err := objectIDFromHex(id)
	if err != nil {
		return err
	}
	ownerID, err := objectIDFromHex(userID)
	if err != nil {
		return err
	}
	res, err := r.collection.UpdateOne(ctx, bson.M{"_id": sessionID, "user_id": ownerID}, bson.M{
		"$set": bson.M{
			"last_message_at": at,
			"updated_at":      at,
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

func (r *ChatSessionRepository) SetGenerating(ctx context.Context, id, userID string, generating bool) error {
	sessionID, err := objectIDFromHex(id)
	if err != nil {
		return err
	}
	ownerID, err := objectIDFromHex(userID)
	if err != nil {
		return err
	}
	res, err := r.collection.UpdateOne(ctx, bson.M{"_id": sessionID, "user_id": ownerID}, bson.M{
		"$set": bson.M{
			"is_generating": generating,
			"updated_at":    time.Now().UTC(),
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

func (r *ChatSessionRepository) UpdateTitle(ctx context.Context, id, userID, title string) error {
	sessionID, err := objectIDFromHex(id)
	if err != nil {
		return err
	}
	ownerID, err := objectIDFromHex(userID)
	if err != nil {
		return err
	}
	res, err := r.collection.UpdateOne(ctx, bson.M{"_id": sessionID, "user_id": ownerID}, bson.M{
		"$set": bson.M{
			"title":      title,
			"updated_at": time.Now().UTC(),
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

func (r *ChatSessionRepository) Count(ctx context.Context) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{})
}

func (r *ChatSessionRepository) StorageBytes(ctx context.Context) (int64, error) {
	return collectionStorageBytes(ctx, r.db, chatSessionsCollection)
}

func chatSessionFromDoc(doc chatSessionDoc) domain.ChatSession {
	return domain.ChatSession{
		ID:            doc.ID.Hex(),
		UserID:        doc.UserID.Hex(),
		Title:         doc.Title,
		Archived:      doc.Archived,
		IsGenerating:  doc.IsGenerating,
		CreatedAt:     doc.CreatedAt,
		UpdatedAt:     doc.UpdatedAt,
		LastMessageAt: doc.LastMessageAt,
	}
}
