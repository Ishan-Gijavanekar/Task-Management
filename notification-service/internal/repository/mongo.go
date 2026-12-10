package repository

import (
	"context"
	"errors"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	NotificationCollection = "notifications"
	PreferancesCollection  = "notification_preferences"
)

type Mongorepository struct {
	notifications   *mongo.Collection
	preferances     *mongo.Collection
	processedEvents *mongo.Collection
	deadLetters     *mongo.Collection
}

func NewMongoRepository(db *mongo.Database) *Mongorepository {
	return &Mongorepository{
		notifications:   db.Collection(NotificationCollection),
		preferances:     db.Collection(PreferancesCollection),
		processedEvents: db.Collection("processed_events"),
		deadLetters:     db.Collection("dead_letters"),
	}
}

func (r *Mongorepository) Ping(ctx context.Context) error {
	return r.notifications.Database().Client().Ping(ctx, nil)
}

func mapMongoError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, mongo.ErrNoDocuments):
		return domain.ErrNotFound
	case mongo.IsDuplicateKeyError(err):
		return domain.ErrConflict
	default:
		return err
	}
}

var (
	_NotificationRepository = (*Mongorepository)(nil)
	_PreferanceRepository   = (*Mongorepository)(nil)
)
