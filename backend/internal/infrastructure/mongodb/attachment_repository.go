package mongodb

import (
	"context"
	"time"

	"edubase-ai/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AttachmentRepository interface {
	Create(ctx context.Context, attachment *domain.Attachment) error
	GetByMessageID(ctx context.Context, messageID string) ([]domain.Attachment, error)
	Delete(ctx context.Context, attachmentID string) error
}

type attachmentRepository struct {
	db *mongo.Database
}

func NewAttachmentRepository(db *mongo.Database) AttachmentRepository {
	return &attachmentRepository{db: db}
}

func (r *attachmentRepository) Create(ctx context.Context, attachment *domain.Attachment) error {
	messageOID, err := objectIDFromHex(attachment.MessageID)
	if err != nil {
		return err
	}

	doc := attachmentDoc{
		ID:           primitive.NewObjectID(),
		MessageID:    messageOID,
		Type:         attachment.Type,
		FileName:     attachment.FileName,
		FileSize:     attachment.FileSize,
		MimeType:     attachment.MimeType,
		BytescaleURL: attachment.BytescaleURL,
		ThumbnailURL: attachment.ThumbnailURL,
		Analysis:     attachment.Analysis,
		CreatedAt:    time.Now(),
	}

	_, err = r.db.Collection(attachmentsCollection).InsertOne(ctx, doc)
	if err != nil {
		return mapMongoError(err)
	}

	attachment.ID = doc.ID.Hex()
	attachment.CreatedAt = doc.CreatedAt

	return nil
}

func (r *attachmentRepository) GetByMessageID(ctx context.Context, messageID string) ([]domain.Attachment, error) {
	messageOID, err := objectIDFromHex(messageID)
	if err != nil {
		return nil, err
	}

	cursor, err := r.db.Collection(attachmentsCollection).Find(ctx, bson.M{
		"message_id": messageOID,
	})
	if err != nil {
		return nil, mapMongoError(err)
	}
	defer cursor.Close(ctx)

	var docs []attachmentDoc
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, mapMongoError(err)
	}

	attachments := make([]domain.Attachment, len(docs))
	for i, doc := range docs {
		attachments[i] = domain.Attachment{
			ID:           doc.ID.Hex(),
			MessageID:    doc.MessageID.Hex(),
			Type:         doc.Type,
			FileName:     doc.FileName,
			FileSize:     doc.FileSize,
			MimeType:     doc.MimeType,
			BytescaleURL: doc.BytescaleURL,
			ThumbnailURL: doc.ThumbnailURL,
			Analysis:     doc.Analysis,
			CreatedAt:    doc.CreatedAt,
		}
	}

	return attachments, nil
}

func (r *attachmentRepository) Delete(ctx context.Context, attachmentID string) error {
	oid, err := objectIDFromHex(attachmentID)
	if err != nil {
		return err
	}

	res, err := r.db.Collection(attachmentsCollection).DeleteOne(ctx, bson.M{
		"_id": oid,
	})
	if err != nil {
		return mapMongoError(err)
	}

	if res.DeletedCount == 0 {
		return domain.ErrNotFound
	}

	return nil
}
