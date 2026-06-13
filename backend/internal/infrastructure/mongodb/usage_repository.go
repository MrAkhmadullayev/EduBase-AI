package mongodb

import (
	"context"
	"time"

	"edubase-ai/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UsageRepository struct {
	collection *mongo.Collection
}

func NewUsageRepository(db *mongo.Database) *UsageRepository {
	return &UsageRepository{collection: db.Collection(usageEventsCollection)}
}

func (r *UsageRepository) Create(ctx context.Context, event *domain.UsageEvent) error {
	id, err := objectIDOrNew(event.ID)
	if err != nil {
		return err
	}
	userID, err := objectIDFromHex(event.UserID)
	if err != nil {
		return err
	}
	sessionID, err := objectIDFromHex(event.SessionID)
	if err != nil {
		return err
	}
	messageID, err := objectIDFromHex(event.MessageID)
	if err != nil {
		return err
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now().UTC()
	}
	if event.TotalTokens == 0 {
		event.TotalTokens = event.InputTokens + event.OutputTokens
	}

	doc := usageEventDoc{
		ID:           id,
		UserID:       userID,
		SessionID:    sessionID,
		MessageID:    messageID,
		Provider:     event.Provider,
		ModelID:      event.ModelID,
		InputTokens:  event.InputTokens,
		OutputTokens: event.OutputTokens,
		TotalTokens:  event.TotalTokens,
		CreatedAt:    event.CreatedAt,
	}
	if _, err := r.collection.InsertOne(ctx, doc); err != nil {
		return mapMongoError(err)
	}
	event.ID = id.Hex()
	return nil
}

func (r *UsageRepository) AggregateTotals(ctx context.Context) (domain.TokenUsage, error) {
	cursor, err := r.collection.Aggregate(ctx, []bson.M{
		{
			"$group": bson.M{
				"_id":           nil,
				"input_tokens":  bson.M{"$sum": "$input_tokens"},
				"output_tokens": bson.M{"$sum": "$output_tokens"},
				"total_tokens":  bson.M{"$sum": "$total_tokens"},
			},
		},
	})
	if err != nil {
		return domain.TokenUsage{}, err
	}
	defer cursor.Close(ctx)

	if !cursor.Next(ctx) {
		return domain.TokenUsage{}, cursor.Err()
	}
	var result struct {
		InputTokens  int `bson:"input_tokens"`
		OutputTokens int `bson:"output_tokens"`
		TotalTokens  int `bson:"total_tokens"`
	}
	if err := cursor.Decode(&result); err != nil {
		return domain.TokenUsage{}, err
	}
	return domain.TokenUsage{
		InputTokens:  result.InputTokens,
		OutputTokens: result.OutputTokens,
		TotalTokens:  result.TotalTokens,
	}.Normalized(), nil
}
