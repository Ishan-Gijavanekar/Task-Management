package service

import (
	"context"
	"errors"
	"strings"

	"github.com/Ishan-Gijavanekar/task-service/internal/domain"
	"github.com/Ishan-Gijavanekar/task-service/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NotificationAccessResult struct {
	UserID     string `json:"userId"`
	Allowed    bool   `json:"allowed"`
	ReasonCode string `json:"reasonCode,omitempty"`
}
type NotificationAccessRequest struct {
	WorkspaceID, ProjectID, TaskID string
	UserIDs                        []string
}
type NotificationAccess struct{ repo repository.TaskRepository }

func NewNotificationAccess(repo repository.TaskRepository) *NotificationAccess {
	return &NotificationAccess{repo: repo}
}

func (s *NotificationAccess) Check(ctx context.Context, input NotificationAccessRequest) ([]NotificationAccessResult, error) {
	if len(input.UserIDs) == 0 || len(input.UserIDs) > 100 {
		return nil, domain.ErrInvalidArgument
	}
	wid, err := primitive.ObjectIDFromHex(input.WorkspaceID)
	if err != nil {
		return nil, domain.ErrInvalidArgument
	}
	pid, err := primitive.ObjectIDFromHex(input.ProjectID)
	if err != nil {
		return nil, domain.ErrInvalidArgument
	}
	tid, err := primitive.ObjectIDFromHex(input.TaskID)
	if err != nil {
		return nil, domain.ErrInvalidArgument
	}
	task, err := s.repo.Get(ctx, wid, tid, false)
	if err != nil {
		return nil, err
	}
	if task.ProjectID != pid {
		return nil, domain.ErrNotFound
	}
	project, err := s.repo.GetProject(ctx, wid, pid, false)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	results := make([]NotificationAccessResult, 0, len(input.UserIDs))
	for _, raw := range input.UserIDs {
		userID := strings.TrimSpace(raw)
		if userID == "" || seen[userID] {
			continue
		}
		seen[userID] = true
		result := NotificationAccessResult{UserID: userID, ReasonCode: "not_active_member"}
		membership, membershipErr := s.repo.GetMembership(ctx, wid, userID)
		if membershipErr == nil && membership.Status == domain.MembershipActive {
			if project.Visibility != domain.ProjectPrivate || membership.Role == domain.RoleOwner || membership.Role == domain.RoleAdmin {
				result.Allowed, result.ReasonCode = true, ""
			} else {
				result.ReasonCode = "private_project"
			}
		} else if membershipErr != nil && !errors.Is(membershipErr, domain.ErrNotFound) {
			return nil, membershipErr
		}
		results = append(results, result)
	}
	return results, nil
}
