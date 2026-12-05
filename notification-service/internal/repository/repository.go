package repository

import (
	"context"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NotificationRepository interface {
	Create(ctx context.Context, notification *domain.Notification) (*domain.Notification, bool, error)
	GetByID(ctx context.Context, userID string, id primitive.ObjectID) (*domain.Notification, error)
	List(ctx context.Context, filter domain.NotificationFIlter) (*domain.NotificationPage, error)
	CountUnread(ctx context.Context, userID string) (int64, error)
	MarkRead(ctx context.Context, userID string, id primitive.ObjectID, readAt time.Time) error
	MarkAllRead(ctx context.Context, userID string, readAt time.Time) (int64, error)
}

type PreferanceRepository interface {
	GetPreferances(ctx context.Context, userID string) (*domain.NotificationPreferances, error)
	UpdatePreferances(ctx context.Context, userID string, input domain.UpdatePreferanceInput, updatedAt time.Time) (*domain.NotificationPreferances, error)
}
