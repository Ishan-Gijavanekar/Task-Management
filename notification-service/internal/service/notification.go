package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CreateNotificationInput struct {
	EventID     string
	SourceKey   string
	WorkspaceID *primitive.ObjectID
	ProjectID   *primitive.ObjectID
	taskID      *primitive.ObjectID
	UserID      string
	ActorID     string
	Type        domain.NotificationType
	Title       string
	Message     string
	Priority    domain.NotificationPriority
}

type CreateNotificationResult struct {
	Notification *domain.Notification
	Created      bool
	Skipped      bool
	Reason       string
}

const (
	SkipReasonSelfNotification   = "self_notification"
	SkipReasonPreferanceDisabled = "preferance_disabled"
)

func (s *Service) CreateNotification(ctx context.Context, input CreateNotificationInput) (*CreateNotificationResult, error) {
	sourceKey := strings.TrimSpace(input.SourceKey)
	eventID := strings.TrimSpace(input.EventID)
	if sourceKey == "" && eventID != "" {
		sourceKey = "event:" + eventID
	}

	priority := input.Priority
	if priority == "" {
		priority = domain.Normal
	}

	notification := &domain.Notification{
		ID:          primitive.NewObjectID(),
		EventID:     eventID,
		SourceKey:   sourceKey,
		WorkspaceID: input.WorkspaceID,
		ProjectID:   input.ProjectID,
		TaskID:      input.taskID,
		UserID:      strings.TrimSpace(input.UserID),
		ActorID:     strings.TrimSpace(input.ActorID),
		Type:        input.Type,
		Title:       strings.TrimSpace(input.Title),
		Message:     strings.TrimSpace(input.Message),
		Priority:    priority,
		CreatedAt:   s.now().UTC(),
	}

	if err := notification.Validate(); err != nil {
		return nil, err
	}

	if notification.ActorID != "" && notification.ActorID == notification.UserID && !notification.Type.AllowSelfNotification() {
		return &CreateNotificationResult{
			Skipped: true,
			Reason:  SkipReasonSelfNotification,
		}, nil
	}

	preferances, err := s.preferances.GetPreferances(ctx, notification.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		defaults := domain.DefaultPreferances(notification.UserID)
		preferances = &defaults
		err = nil
	}
	if err != nil {
		return nil, fmt.Errorf("get recepient preferance: %w", err)
	}
	if !preferances.Allows(notification.Type) {
		return &CreateNotificationResult{
			Skipped: true,
			Reason:  SkipReasonPreferanceDisabled,
		}, nil
	}

	stored, created, err := s.notifications.Create(ctx, notification)
	if err != nil {
		return nil, fmt.Errorf("presist notification: %w", err)
	}

	return &CreateNotificationResult{
		Notification: stored,
		Created:      created,
	}, nil
}

func (s *Service) ListNotifications(ctx context.Context, actorID string, filter domain.NotificationFIlter) (*domain.NotificationPage, error) {
	if actorID = strings.TrimSpace(actorID); actorID == "" {
		return nil, domain.ErrInvalidArgument
	}

	filter.UserID = actorID
	filter.Limit = domain.NormalizeLimit(filter.Limit)

	if err := filter.Validate(); err != nil {
		return nil, err
	}

	return s.notifications.List(ctx, filter)
}

func (s *Service) GetNotification(ctx context.Context, actorID string, notificationID string) (*domain.Notification, error) {
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return nil, domain.ErrInvalidArgument
	}
	id, err := primitive.ObjectIDFromHex(notificationID)
	if err != nil || id.IsZero() {
		return nil, fmt.Errorf("%w invalid notificationID", domain.ErrInvalidArgument)
	}
	return s.notifications.GetByID(ctx, actorID, id)
}

func (s *Service) GetUnreadCount(ctx context.Context, actorID string) (int64, error) {
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return 0, domain.ErrInvalidArgument
	}
	return s.notifications.CountUnread(ctx, actorID)
}

func (s *Service) MarkNotificationread(ctx context.Context, actorID string, notificationID string) error {
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return domain.ErrInvalidArgument
	}
	id, err := primitive.ObjectIDFromHex(notificationID)
	if err != nil || id.IsZero() {
		return fmt.Errorf("%w invalid notificationID", domain.ErrInvalidArgument)
	}
	return s.notifications.MarkRead(ctx, actorID, id, s.now().UTC())
}

func (s *Service) MarkAllNotificationRows(ctx context.Context, actorID string) (int64, error) {
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return 0, domain.ErrInvalidArgument
	}
	return s.notifications.MarkAllRead(ctx, actorID, s.now().UTC())
}
