package domain

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	DefaultPageLimit int64 = 50
	MaxPageLimit     int64 = 100
)

type NotificationFIlter struct {
	UserID      string
	WorkspaceID *primitive.ObjectID
	UnreadOnly  bool
	Type        NotificationType
	Limit       int64
	Cursor      string
}

type NotificationPage struct {
	Notification []Notification `json:"notifications"`
	NextCursor   string         `json:"nextCursor.omitempty"`
	HasMore      bool           `json:"hasMore"`
}

type NotificationCursor struct {
	ID        primitive.ObjectID `json:"id"`
	CreatedAt time.Time          `json:"createdAT"`
}

func NormalizeLimit(limit int64) int64 {
	if limit <= 0 {
		return DefaultPageLimit
	}

	if limit > MaxPageLimit {
		return MaxPageLimit
	}

	return limit
}

func EncodeCursor(notification Notification) (string, error) {
	cursor := NotificationCursor{
		ID:        notification.ID,
		CreatedAt: notification.CreatedAt.UTC(),
	}
	data, err := json.Marshal(cursor)

	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}

func DecodeCursor(value string) (*NotificationCursor, error) {
	if value == "" {
		return nil, nil
	}
	if len(value) > 1024 {
		return nil, ErrInvalidArgument
	}
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, ErrInvalidCursor
	}

	var cursor NotificationCursor
	if err := json.Unmarshal(data, &cursor); err != nil {
		return nil, ErrInvalidCursor
	}
	if cursor.ID.IsZero() || cursor.CreatedAt.IsZero() {
		return nil, ErrInvalidCursor
	}

	return &cursor, nil
}

func (f NotificationFIlter) Validate() error {
	if strings.TrimSpace(f.UserID) == "" {
		return ErrInvalidArgument
	}
	if f.Type != "" && !f.Type.IsValid() {
		return ErrInvalidArgument
	}
	if f.WorkspaceID != nil && f.WorkspaceID.IsZero() {
		return ErrInvalidArgument
	}
	return nil
}
