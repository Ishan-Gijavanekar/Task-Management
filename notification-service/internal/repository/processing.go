package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const consumerName = "notification-service-v1"

type ProcessingRepository interface {
	ProcessNotifications(context.Context, string, string, []*domain.Notification, time.Time) (bool, error)
}

func (r *Mongorepository) ProcessNotifications(ctx context.Context, eventID, eventType string, candidates []*domain.Notification, processedAt time.Time) (bool, error) {
	markerID := consumerName + ":" + eventID
	session, err := r.notifications.Database().Client().StartSession()
	if err != nil {
		return false, fmt.Errorf("start processing transaction: %w", err)
	}
	defer session.EndSession(ctx)
	created := false
	_, err = session.WithTransaction(ctx, func(tx mongo.SessionContext) (any, error) {
		created = false
		marker := domain.ProcessedEvent{ID: markerID, EventID: eventID, Type: eventType, Outcome: "processed", ProcessedAt: processedAt}
		if _, insertErr := r.processedEvents.InsertOne(tx, marker); insertErr != nil {
			return nil, insertErr
		}
		for _, notification := range candidates {
			var preferences domain.NotificationPreferances
			preferenceErr := r.preferances.FindOne(tx, bson.M{"_id": notification.UserID}).Decode(&preferences)
			if errors.Is(preferenceErr, mongo.ErrNoDocuments) {
				preferences = domain.DefaultPreferances(notification.UserID)
			} else if preferenceErr != nil {
				return nil, preferenceErr
			}
			if !preferences.Allows(notification.Type) {
				marker.SkippedCount++
				continue
			}
			filter := bson.M{"sourceKey": notification.SourceKey, "userId": notification.UserID, "type": notification.Type}
			result, upsertErr := r.notifications.UpdateOne(tx, filter, bson.M{"$setOnInsert": notification}, options.Update().SetUpsert(true))
			if upsertErr != nil {
				return nil, upsertErr
			}
			if result.UpsertedCount == 1 {
				marker.CreatedCount++
				created = true
			} else {
				marker.DuplicateCount++
			}
		}
		if marker.CreatedCount == 0 && marker.DuplicateCount == 0 {
			marker.Outcome = "skipped"
		}
		_, updateErr := r.processedEvents.ReplaceOne(tx, bson.M{"_id": markerID}, marker)
		return nil, updateErr
	})
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("process notifications: %w", err)
	}
	return created, nil
}
