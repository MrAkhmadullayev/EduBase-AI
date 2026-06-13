package mongodb

import (
	"context"
	"time"

	"edubase-ai/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type SystemConfigRepository struct {
	collection *mongo.Collection
}

func NewSystemConfigRepository(db *mongo.Database) *SystemConfigRepository {
	return &SystemConfigRepository{collection: db.Collection(systemConfigsCollection)}
}

func (r *SystemConfigRepository) Upsert(ctx context.Context, config *domain.SystemConfig) error {
	now := time.Now().UTC()
	if config.UpdatedAt.IsZero() {
		config.UpdatedAt = now
	}
	updatedBy, err := objectIDFromHex(config.UpdatedBy)
	if err != nil {
		return err
	}

	update := bson.M{
		"$set": bson.M{
			"value_encrypted": config.ValueEncrypted,
			"is_secret":       config.IsSecret,
			"updated_by":      updatedBy,
			"updated_at":      config.UpdatedAt,
		},
		"$setOnInsert": bson.M{
			"_id":        primitive.NewObjectID(),
			"key":        config.Key,
			"created_at": config.UpdatedAt,
		},
	}

	_, err = r.collection.UpdateOne(
		ctx,
		bson.M{"key": config.Key},
		update,
		options.Update().SetUpsert(true),
	)
	return mapMongoError(err)
}

func (r *SystemConfigRepository) FindAll(ctx context.Context) ([]domain.SystemConfig, error) {
	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "key", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	configs := make([]domain.SystemConfig, 0)
	for cursor.Next(ctx) {
		var doc systemConfigDoc
		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}
		configs = append(configs, systemConfigFromDoc(doc))
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return configs, nil
}

func (r *SystemConfigRepository) FindByKey(ctx context.Context, key string) (*domain.SystemConfig, error) {
	var doc systemConfigDoc
	err := r.collection.FindOne(ctx, bson.M{"key": key}).Decode(&doc)
	if err != nil {
		return nil, mapMongoError(err)
	}
	config := systemConfigFromDoc(doc)
	return &config, nil
}

func systemConfigFromDoc(doc systemConfigDoc) domain.SystemConfig {
	updatedBy := ""
	if !doc.UpdatedBy.IsZero() {
		updatedBy = doc.UpdatedBy.Hex()
	}
	return domain.SystemConfig{
		ID:             doc.ID.Hex(),
		Key:            doc.Key,
		ValueEncrypted: doc.ValueEncrypted,
		IsSecret:       doc.IsSecret,
		UpdatedBy:      updatedBy,
		CreatedAt:      doc.CreatedAt,
		UpdatedAt:      doc.UpdatedAt,
	}
}
