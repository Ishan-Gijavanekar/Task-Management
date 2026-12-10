package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NotificationPriority string

const (
	High   NotificationPriority = "high"
	Normal NotificationPriority = "normal"
	Medium NotificationPriority = "medium"
	Low    NotificationPriority = "low"
)

func (t NotificationPriority) IsValid() bool {
	switch t {
	case High, Normal, Medium, Low:
		return true

	default:
		return false
	}
}

type Notification struct {
	ID          primitive.ObjectID   `json:"id" bson:"_id,omitempty"`
	EventID     string               `json:"-" bson:"eventId,omitempty"`
	SourceKey   string               `json:"-" bson:"sourceKey,omitempty"`
	WorkspaceID *primitive.ObjectID  `json:"workspaceId,omitempty" bson:"workspaceId,omitempty"`
	ProjectID   *primitive.ObjectID  `json:"projectId,omitempty" bson:"projectId,omitempty"`
	TaskID      *primitive.ObjectID  `json:"taskId,omitempty" bson:"taskId,omitempty"`
	UserID      string               `json:"userId" bson:"userId"`
	ActorID     string               `json:"actorId,omitempty" bson:"actorId,omitempty"`
	Type        NotificationType     `json:"type" bson:"type"`
	Title       string               `json:"title" bson:"title"`
	Message     string               `json:"message" bson:"message"`
	Priority    NotificationPriority `json:"priority" bson:"priority"`
	ReadAt      *time.Time           `json:"readAt,omitempty" bson:"readAt,omitempty"`
	CreatedAt   time.Time            `json:"createdAt" bson:"createdAt"`
}

func (n Notification) IsRead() bool {
	return n.ReadAt != nil
}

func (n Notification) Validate() error {
	if strings.TrimSpace(n.UserID) == "" {
		return fmt.Errorf("%s userId is required", ErrInvalidArgument)
	}

	if strings.TrimSpace(n.SourceKey) == "" || len(n.SourceKey) > 512 {
		return fmt.Errorf("%s SourceKey is required", ErrInvalidArgument)
	}

	if !n.Type.IsValid() {
		return fmt.Errorf("%s Notification type is invalid", ErrInvalidArgument)
	}

	if strings.TrimSpace(n.Title) == "" || utf8.RuneCountInString(n.Title) > 200 {
		return fmt.Errorf("%s title is required", ErrInvalidArgument)
	}

	if strings.TrimSpace(n.Message) == "" || utf8.RuneCountInString((n.Message)) > 2000 {
		return fmt.Errorf("%s message is invalid or required", ErrInvalidArgument)
	}

	if !n.Priority.IsValid() {
		return fmt.Errorf("%s Priority is invalid", ErrInvalidArgument)
	}

	if n.WorkspaceID != nil && n.WorkspaceID.IsZero() {
		return fmt.Errorf("%w: inavlid workspace", ErrInvalidArgument)
	}

	if n.ProjectID != nil && n.ProjectID.IsZero() {
		return fmt.Errorf("%w: inavlid projectId", ErrInvalidArgument)
	}

	if n.TaskID != nil && n.TaskID.IsZero() {
		return fmt.Errorf("%w: inavlid taskId", ErrInvalidArgument)
	}

	if n.Type.IsTaskUpdate() || n.Type == NotificationMentioned {
		if n.WorkspaceID == nil || n.TaskID == nil {
			return fmt.Errorf("%w: workspaceId and taskId are required", ErrInvalidArgument)
		}
	}

	if n.CreatedAt.IsZero() {
		return fmt.Errorf("%w createdAt is required", ErrInvalidArgument)
	}

	return nil
}
