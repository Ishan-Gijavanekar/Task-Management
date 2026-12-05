package service

import (
	"fmt"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/repository"
)

type Service struct {
	notifications repository.NotificationRepository
	preferances   repository.PreferanceRepository
	now           func() time.Time
}

func New(notifications repository.NotificationRepository, preferances repository.PreferanceRepository) (*Service, error) {
	if notifications == nil {
		return nil, fmt.Errorf("%w: notification repository is required")
	}
	if preferances == nil {
		return nil, fmt.Errorf("%w: preferances repository is required")
	}

	return &Service{
		notifications: notifications,
		preferances:   preferances,
		now:           time.Now,
	}, nil
}
