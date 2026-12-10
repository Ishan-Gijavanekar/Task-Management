package consumer

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"github.com/Ishan-Gijavanekar/notification-service/internal/events"
	"github.com/Ishan-Gijavanekar/notification-service/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AccessChecker interface {
	CheckAccess(context.Context, *events.Decoded, []string) (map[string]bool, error)
}
type Processor struct {
	access     AccessChecker
	repository repository.ProcessingRepository
	now        func() time.Time
}

func NewProcessor(access AccessChecker, repository repository.ProcessingRepository) *Processor {
	return &Processor{access: access, repository: repository, now: time.Now}
}

func (p *Processor) Process(ctx context.Context, subject string, body []byte) error {
	event, err := events.Decode(subject, body)
	if err != nil {
		return err
	}
	recipients, notificationType, title, message := route(event)
	if len(recipients) == 0 {
		_, err = p.repository.ProcessNotifications(ctx, event.Envelope.ID, event.Envelope.Type, nil, p.now().UTC())
		return err
	}
	allowed, err := p.access.CheckAccess(ctx, event, recipients)
	if err != nil {
		return err
	}
	workspaceID, _ := primitive.ObjectIDFromHex(event.Envelope.WorkspaceID)
	projectID, _ := primitive.ObjectIDFromHex(event.Task.ProjectID)
	taskID, _ := primitive.ObjectIDFromHex(event.Task.TaskID)
	candidates := make([]*domain.Notification, 0, len(recipients))
	for _, userID := range recipients {
		if userID == event.Envelope.ActorID || !allowed[userID] {
			continue
		}
		sourceKey := "event:" + event.Envelope.ID
		if strings.HasPrefix(event.Envelope.Type, "comment.") {
			sourceKey = "comment:" + event.Comment.CommentID
		}
		candidate := &domain.Notification{ID: primitive.NewObjectID(), EventID: event.Envelope.ID, SourceKey: sourceKey, WorkspaceID: &workspaceID, ProjectID: &projectID, TaskID: &taskID, UserID: userID, ActorID: event.Envelope.ActorID, Type: notificationType, Title: title, Message: message, Priority: domain.Normal, CreatedAt: p.now().UTC()}
		if err := candidate.Validate(); err != nil {
			return err
		}
		candidates = append(candidates, candidate)
	}
	_, err = p.repository.ProcessNotifications(ctx, event.Envelope.ID, event.Envelope.Type, candidates, p.now().UTC())
	return err
}

func route(event *events.Decoded) ([]string, domain.NotificationType, string, string) {
	switch event.Envelope.Type {
	case "task.assigned":
		if strings.TrimSpace(event.Task.AssigneeID) == "" {
			return nil, "", "", ""
		}
		return []string{event.Task.AssigneeID}, domain.NotificationTaskAssigned, "New task assigned", fmt.Sprintf("You were assigned %q.", event.Task.Title)
	case "task.status_changed":
		recipients := dedupe(event.Task.AssigneeID, event.Task.ReporterID)
		if event.Task.Status == "done" {
			return recipients, domain.NotificationTaskCompleted, "Task completed", fmt.Sprintf("%q was completed.", event.Task.Title)
		}
		return recipients, domain.NotificationTaskStatusChanged, "Task status changed", fmt.Sprintf("%q moved to %s.", event.Task.Title, strings.ReplaceAll(event.Task.Status, "_", " "))
	case "comment.created", "comment.updated":
		if event.Comment.Deleted {
			return nil, "", "", ""
		}
		return dedupe(event.Comment.MentionIDs...), domain.NotificationMentioned, "You were mentioned", "You were mentioned in a task comment."
	default:
		return nil, "", "", ""
	}
}

func dedupe(values ...string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}
