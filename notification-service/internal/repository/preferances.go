package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (r *Mongorepository) GetPreferances(ctx context.Context, userID string) (*domain.NotificationPreferances, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, domain.ErrInvalidArgument
	}

	filter := bson.M{"_id": userID}
	var preferances domain.NotificationPreferances

	err := r.preferances.FindOne(ctx, filter).Decode(&preferances)
	if err != nil {
		return nil, mapMongoError(err)
	}

	return &preferances, nil
}

func (r *Mongorepository) UpdatePreferances(ctx context.Context, userID string, input domain.UpdatePreferanceInput, updatedAt time.Time) (*domain.NotificationPreferances, error) {
	if strings.TrimSpace(userID) == "" || updatedAt.IsZero() {
		return nil, domain.ErrInvalidArgument
	}

	defaults := domain.DefaultPreferances(userID)
	set := bson.M{"updatedAt": updatedAt.UTC()}

	setOnInsert := bson.M{}

	if input.Mentions != nil {
		set["mentions"] = *input.Mentions
	} else {
		setOnInsert["mentions"] = defaults.Mentions
	}

	if input.TaskUpdates != nil {
		set["taskUpdates"] = *input.TaskUpdates
	} else {
		setOnInsert["taskUpdates"] = defaults.TaskUpdates
	}

	if input.EmailEnabled != nil {
		set["emailEnabled"] = *input.EmailEnabled
	} else {
		setOnInsert["emailEnabled"] = defaults.EmailEnabled
	}

	update := bson.M{"$set": set}

	if len(setOnInsert) > 0 {
		update["$setOnInsert"] = setOnInsert
	}
	filter := bson.M{"_id": userID}
	updateOptions := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var preferances domain.NotificationPreferances
	err := r.preferances.FindOneAndUpdate(ctx, filter, update, updateOptions).Decode(&preferances)

	if err != nil {
		return nil, fmt.Errorf("update notification preferances: %w", mapMongoError(err))
	}

	return &preferances, nil
}
