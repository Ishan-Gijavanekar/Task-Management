package service

import (
	"context"
	"errors"
	"strings"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
)

func (s *Service) GetPreferances(ctx context.Context, actorID string) (*domain.NotificationPreferances, error) {
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return nil, domain.ErrInvalidArgument
	}
	preferances, err := s.preferances.GetPreferances(ctx, actorID)
	if errors.Is(err, domain.ErrNotFound) {
		defaults := domain.DefaultPreferances(actorID)
		return &defaults, nil
	}

	if err != nil {
		return nil, err
	}

	return preferances, nil
}

func (s *Service) UpdatePreferances(ctx context.Context, actorID string, input domain.UpdatePreferanceInput) (*domain.NotificationPreferances, error) {
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return nil, domain.ErrInvalidArgument
	}
	if input.Mentions == nil && input.TaskUpdates == nil && input.EmailEnabled == nil {
		return s.GetPreferances(ctx, actorID)
	}

	return s.preferances.UpdatePreferances(ctx, actorID, input, s.now().UTC())
}
