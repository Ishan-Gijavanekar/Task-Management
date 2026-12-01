package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (r *Mongorepository) Create(ctx context.Context, notification *domain.Notification) (*domain.Notification, bool, error) {
	if notification == nil {
		return nil, false, domain.ErrInvalidArgument
	}
	if err := notification.Validate(); err != nil {
		return nil, false, err
	}

	filter := bson.M{
		"sourceKey": notification.SourceKey,
		"userId":    notification.UserID,
		"type":      notification.Type,
	}
	candidate := *notification
	if candidate.ID.IsZero() {
		candidate.ID = primitive.NewObjectID()
	}
	update := bson.M{
		"$setOnInsert": candidate,
	}

	result, err := r.notifications.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			var exsisting domain.Notification
			findErr := r.notifications.FindOne(ctx, filter).Decode(&exsisting)

			if findErr == nil {
				return &exsisting, false, nil
			}

			if errors.Is(findErr, mongo.ErrNoDocuments) {
				return nil, false, domain.ErrConflict
			}

			return nil, false, findErr
		}

		return nil, false, fmt.Errorf("create notification: %w", err)
	}

	var stored domain.Notification
	err = r.notifications.FindOne(ctx, filter).Decode(&stored)
	if err != nil {
		return nil, false, mapMongoError(err)
	}

	return &stored, result.UpsertedCount == 1, nil
}

func (r *Mongorepository) GetByID(ctx context.Context, userID string, id primitive.ObjectID) (*domain.Notification, error) {
	if userID == "" || id.IsZero() {
		return nil, domain.ErrInvalidArgument
	}

	filter := bson.M{
		"_id":    id,
		"userId": userID,
	}
	var notification domain.Notification
	err := r.notifications.FindOne(ctx, filter).Decode(&notification)
	if err != nil {
		return nil, mapMongoError(err)
	}

	return &notification, nil
}

func (r *Mongorepository) List(ctx context.Context, filter domain.NotificationFIlter) (*domain.NotificationPage, error) {
	if err := filter.Validate(); err != nil {
		return nil, err
	}

	limit := domain.NormalizeLimit(filter.Limit)
	query := bson.M{"userId": filter.UserID}

	if filter.WorkspaceID != nil {
		query["workspaceId"] = *filter.WorkspaceID
	}
	if filter.UnreadOnly {
		query["readAt"] = nil
	}
	if filter.Type != "" {
		query["type"] = filter.Type
	}

	cursor, err := domain.DecodeCursor(filter.Cursor)
	if err != nil {
		return nil, err
	}

	if cursor != nil {
		query["$or"] = bson.A{
			bson.M{
				"createdAt": bson.M{"$lt": cursor.CreatedAt},
			},
			bson.M{
				"createdAt": cursor.CreatedAt,
				"_id":       bson.M{"$lt": cursor.ID},
			},
		}
	}

	findOptions := options.Find().SetSort(
		bson.D{
			{Key: "createdAt0", Value: -1},
			{Key: "_id", Value: -4},
		},
	).SetLimit(limit + 1)

	dbCursor, err := r.notifications.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("List Notification %w", err)
	}
	defer dbCursor.Close(ctx)

	items := make([]domain.Notification, 0)
	if err := dbCursor.All(ctx, &items); err != nil {
		return nil, err
	}

	page := &domain.NotificationPage{
		Notification: items,
		HasMore:      false,
	}

	if int64(len(items)) > limit {
		page.HasMore = true
		page.Notification = items[:limit]
		lastItem := page.Notification[len(page.Notification)-1]

		nextCursor, err := domain.EncodeCursor(lastItem)
		if err != nil {
			return nil, err
		}

		page.NextCursor = nextCursor
	}

	return page, err
}

func (r *Mongorepository) CountUnread(ctx context.Context, userID string) (int64, error) {
	if userID == "" {
		return 0, domain.ErrInvalidArgument
	}

	filter := bson.M{
		"userId": userID,
		"readAt": nil,
	}
	count, err := r.notifications.CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("count unread notification %w", err)
	}

	return count, nil
}

func (r *Mongorepository) MarkRead(ctx context.Context, userID string, id primitive.ObjectID, readAt time.Time) error {
	if userID == "" || id.IsZero() || readAt.IsZero() {
		return domain.ErrInvalidArgument
	}

	filter := bson.M{
		"_id":    id,
		"userId": userID,
		"readAt": nil,
	}

	update := bson.M{
		"$set": bson.M{"readAt": readAt.UTC()},
	}

	result, err := r.notifications.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("mark notification as read %w", err)
	}
	if result.MatchedCount == 1 {
		return nil
	}

	_, err = r.GetByID(ctx, userID, id)
	return err
}

func (r *Mongorepository) MarkAllRead(ctx context.Context, userID string, readAt time.Time) (int64, error) {
	if userID == "" || readAt.IsZero() {
		return 0, domain.ErrInvalidArgument
	}

	filter := bson.M{
		"userId": userID,
		"readAt": nil,
	}

	update := bson.M{
		"$set": bson.M{"readAt": readAt.UTC()},
	}

	result, err := r.notifications.UpdateMany(ctx, filter, update)
	if err != nil {
		return 0, fmt.Errorf("mark all read notifications %w", err)
	}

	return result.MatchedCount, nil
}
