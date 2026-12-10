package consumer

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"github.com/Ishan-Gijavanekar/notification-service/internal/events"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type accessStub struct{ allowed map[string]bool }

func (a accessStub) CheckAccess(context.Context, *events.Decoded, []string) (map[string]bool, error) {
	return a.allowed, nil
}

type processingStub struct {
	candidates []*domain.Notification
	eventID    string
}

func (r *processingStub) ProcessNotifications(_ context.Context, eventID, _ string, candidates []*domain.Notification, _ time.Time) (bool, error) {
	r.eventID, r.candidates = eventID, candidates
	return true, nil
}

func assignedEvent(t *testing.T, actor, assignee string) []byte {
	t.Helper()
	taskID, workspaceID, projectID := primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex()
	data, _ := json.Marshal(events.TaskPayload{TaskID: taskID, ProjectID: projectID, Title: "Ship notifications", AssigneeID: assignee, ReporterID: actor, Status: "todo", Priority: "high"})
	body, err := json.Marshal(events.Envelope{ID: "event-1", Type: "task.assigned", Version: 1, Source: "task-service", WorkspaceID: workspaceID, AggregateType: "task", AggregateID: taskID, AggregateVersion: 1, ActorID: actor, OccurredAt: time.Now().UTC(), Data: data})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestProcessorCreatesAuthorizedAssignment(t *testing.T) {
	repository := &processingStub{}
	processor := NewProcessor(accessStub{allowed: map[string]bool{"user-2": true}}, repository)
	if err := processor.Process(context.Background(), "events.task.assigned.v1", assignedEvent(t, "user-1", "user-2")); err != nil {
		t.Fatal(err)
	}
	if repository.eventID != "event-1" || len(repository.candidates) != 1 || repository.candidates[0].UserID != "user-2" {
		t.Fatalf("unexpected processing result %#v", repository)
	}
}

func TestProcessorSuppressesSelfAssignment(t *testing.T) {
	repository := &processingStub{}
	processor := NewProcessor(accessStub{allowed: map[string]bool{"user-1": true}}, repository)
	if err := processor.Process(context.Background(), "events.task.assigned.v1", assignedEvent(t, "user-1", "user-1")); err != nil {
		t.Fatal(err)
	}
	if len(repository.candidates) != 0 {
		t.Fatal("self notification must be suppressed")
	}
}
