package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Ishan-Gijavanekar/task-service/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type OutboxRepository interface {
	ClaimPublication(context.Context, time.Time, time.Duration, int) (*domain.Publication, error)
	MarkPublished(context.Context, primitive.ObjectID, string, time.Time, time.Duration) error
	MarkPublicationFailure(context.Context, primitive.ObjectID, string, time.Time, bool, string) error
}

func (r *MongoRepository) ClaimPublication(ctx context.Context, now time.Time, lease time.Duration, maxAttempts int) (*domain.Publication, error) {
	if lease <= 0 || maxAttempts <= 0 {
		return nil, domain.ErrInvalidArgument
	}
	token := primitive.NewObjectID().Hex()
	leaseUntil := now.Add(lease)
	filter := bson.M{"schemaVersion": 1, "attempts": bson.M{"$lt": maxAttempts}, "$or": bson.A{
		bson.M{"status": "pending", "availableAt": bson.M{"$lte": now}},
		bson.M{"status": "processing", "leaseUntil": bson.M{"$lte": now}},
	}}
	update := bson.M{"$set": bson.M{"status": "processing", "leaseToken": token, "leaseUntil": leaseUntil, "updatedAt": now}, "$inc": bson.M{"attempts": 1}}
	opts := options.FindOneAndUpdate().SetSort(bson.D{{Key: "createdAt", Value: 1}, {Key: "_id", Value: 1}}).SetReturnDocument(options.After)
	var publication domain.Publication
	err := r.outbox.FindOneAndUpdate(ctx, filter, update, opts).Decode(&publication)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("claim publication: %w", err)
	}
	return &publication, nil
}

func (r *MongoRepository) MarkPublished(ctx context.Context, id primitive.ObjectID, token string, now time.Time, retention time.Duration) error {
	expiresAt := now.Add(retention)
	filter := bson.M{"_id": id, "status": "processing", "leaseToken": token, "leaseUntil": bson.M{"$gt": now}}
	update := bson.M{"$set": bson.M{"status": "published", "publishedAt": now, "expiresAt": expiresAt, "updatedAt": now}, "$unset": bson.M{"leaseToken": "", "leaseUntil": "", "lastError": ""}}
	result, err := r.outbox.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("mark publication published: %w", err)
	}
	if result.MatchedCount == 0 {
		return domain.ErrConflict
	}
	return nil
}

func (r *MongoRepository) MarkPublicationFailure(ctx context.Context, id primitive.ObjectID, token string, retryAt time.Time, exhausted bool, safeError string) error {
	status := "pending"
	if exhausted {
		status = "failed"
	}
	filter := bson.M{"_id": id, "status": "processing", "leaseToken": token}
	update := bson.M{"$set": bson.M{"status": status, "availableAt": retryAt, "updatedAt": time.Now().UTC(), "lastError": safeError}, "$unset": bson.M{"leaseToken": "", "leaseUntil": ""}}
	result, err := r.outbox.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("mark publication failure: %w", err)
	}
	if result.MatchedCount == 0 {
		return domain.ErrConflict
	}
	return nil
}
