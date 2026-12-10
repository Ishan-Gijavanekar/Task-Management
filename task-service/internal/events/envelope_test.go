package events

import (
	"bytes"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestNewMessageIsDeterministic(t *testing.T) {
	activityID := primitive.NewObjectID()
	workspaceID := primitive.NewObjectID().Hex()
	taskID := primitive.NewObjectID().Hex()
	payload := TaskPayload{TaskID: taskID, ProjectID: primitive.NewObjectID().Hex(), Title: "Test", ReporterID: "user-1", Status: "todo", Priority: "normal"}
	now := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	first, err := NewMessage(activityID, TaskCreated, workspaceID, "task", taskID, 1, "user-1", now, payload)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewMessage(activityID, TaskCreated, workspaceID, "task", taskID, 1, "user-1", now, payload)
	if err != nil {
		t.Fatal(err)
	}
	if first.EventID != second.EventID || !bytes.Equal(first.Body, second.Body) {
		t.Fatal("event identity and body must be stable")
	}
	if first.Subject != "events.task.created.v1" {
		t.Fatalf("unexpected subject %q", first.Subject)
	}
}

func TestEnvelopeRejectsSubjectMismatch(t *testing.T) {
	e := Envelope{ID: "id", Type: TaskCreated, Version: 1, Source: SourceTaskService, WorkspaceID: primitive.NewObjectID().Hex(), AggregateType: "task", AggregateID: primitive.NewObjectID().Hex(), AggregateVersion: 1, OccurredAt: time.Now(), Data: []byte(`{}`)}
	if err := e.Validate(Subject(TaskUpdated)); err == nil {
		t.Fatal("expected subject mismatch")
	}
}
