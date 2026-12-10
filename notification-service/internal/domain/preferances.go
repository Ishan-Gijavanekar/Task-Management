package domain

import (
	"fmt"
	"strings"
	"time"
)

type NotificationPreferances struct {
	UserID       string    `json:"userId" bson:"_id"`
	Mentions     bool      `json:"mentions" bson:"mentions"`
	TaskUpdates  bool      `json:"taskUpdates" bson:"taskUpdates"`
	EmailEnabled bool      `json:"emailEnabled" bson:"emailEnabled"`
	UpdatedAt    time.Time `json:"updatedAt,omitempty" bson:"updatedAt,omitempty"`
}

type UpdatePreferanceInput struct {
	Mentions     *bool `json:"mentions,omitempty"`
	TaskUpdates  *bool `json:"taskUpdates,omitempty"`
	EmailEnabled *bool `json:"emailEnabled,omitempty"`
}

func DefaultPreferances(userId string) NotificationPreferances {
	return NotificationPreferances{
		UserID:       userId,
		Mentions:     true,
		TaskUpdates:  true,
		EmailEnabled: false,
	}
}

func (p NotificationPreferances) Validate() error {
	if strings.TrimSpace(p.UserID) == "" {
		return fmt.Errorf("%w userId is required", ErrInvalidArgument)
	}

	return nil
}

func (p NotificationPreferances) Allows(notificationType NotificationType) bool {
	if !notificationType.IsValid() {
		return false
	}

	switch {
	case notificationType == NotificationMentioned:
		return p.Mentions
	case notificationType.IsTaskUpdate():
		return p.TaskUpdates
	default:
		return true
	}
}
