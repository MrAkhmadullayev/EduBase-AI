package mongodb

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	indexes := []struct {
		collection string
		models     []mongo.IndexModel
	}{
		{
			collection: usersCollection,
			models: []mongo.IndexModel{
				{
					Keys:    bson.D{{Key: "email", Value: 1}},
					Options: options.Index().SetUnique(true).SetName("users_email_unique"),
				},
				{
					Keys:    bson.D{{Key: "last_seen_at", Value: -1}},
					Options: options.Index().SetName("users_last_seen_at_desc"),
				},
			},
		},
		{
			collection: chatSessionsCollection,
			models: []mongo.IndexModel{
				{
					Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "last_message_at", Value: -1}},
					Options: options.Index().SetName("chat_sessions_user_last_message"),
				},
				{
					Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "archived", Value: 1}},
					Options: options.Index().SetName("chat_sessions_user_archived"),
				},
			},
		},
		{
			collection: messagesCollection,
			models: []mongo.IndexModel{
				{
					Keys:    bson.D{{Key: "session_id", Value: 1}, {Key: "created_at", Value: 1}},
					Options: options.Index().SetName("messages_session_created"),
				},
				{
					Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: 1}},
					Options: options.Index().SetName("messages_user_created"),
				},
			},
		},
		{
			collection: systemConfigsCollection,
			models: []mongo.IndexModel{
				{
					Keys:    bson.D{{Key: "key", Value: 1}},
					Options: options.Index().SetUnique(true).SetName("system_configs_key_unique"),
				},
			},
		},
		{
			collection: usageEventsCollection,
			models: []mongo.IndexModel{
				{
					Keys:    bson.D{{Key: "created_at", Value: -1}},
					Options: options.Index().SetName("usage_events_created"),
				},
				{
					Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}},
					Options: options.Index().SetName("usage_events_user_created"),
				},
			},
		},
		{
			collection: attachmentsCollection,
			models: []mongo.IndexModel{
				{
					Keys:    bson.D{{Key: "message_id", Value: 1}},
					Options: options.Index().SetName("attachments_message_id"),
				},
				{
					Keys:    bson.D{{Key: "created_at", Value: -1}},
					Options: options.Index().SetName("attachments_created"),
				},
			},
		},
	}

	for _, index := range indexes {
		if _, err := db.Collection(index.collection).Indexes().CreateMany(ctx, index.models); err != nil {
			return err
		}
	}
	return nil
}
