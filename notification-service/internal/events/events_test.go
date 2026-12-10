package events

import (
	"encoding/json"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestDecodeTaskEvent(t *testing.T) {
	taskID, workspaceID, projectID := primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex(), primitive.NewObjectID().Hex()
	data, _ := json.Marshal(TaskPayload{TaskID: taskID, ProjectID: projectID, AssigneeID: "user-2"})
	body, _ := json.Marshal(Envelope{ID: "event-1", Type: "task.assigned", Version: 1, Source: "task-service", WorkspaceID: workspaceID, AggregateType: "task", AggregateID: taskID, AggregateVersion: 1, ActorID: "user-1", OccurredAt: time.Now().UTC(), Data: data})
	decoded, err := Decode("events.task.assigned.v1", body)
	if err != nil || decoded.Task.AssigneeID != "user-2" {
		t.Fatalf("unexpected decode: %#v %v", decoded, err)
	}
}

func TestDecodeRejectsSubjectMismatch(t *testing.T) {
	if _, err := Decode("events.task.updated.v1", []byte(`{"type":"task.assigned"}`)); err == nil {
		t.Fatal("expected invalid envelope")
	}
}
