package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Ishan-Gijavanekar/task-service/internal/domain"
	"github.com/Ishan-Gijavanekar/task-service/internal/events"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestTaskPublicationsIncludeOnlyChangedSpecializations(t *testing.T) {
	now := time.Date(2026, 12, 10, 3, 4, 5, 0, time.UTC)
	previous := &domain.Task{ID: primitive.NewObjectID(), WorkspaceID: primitive.NewObjectID(), ProjectID: primitive.NewObjectID(), Title: "Task", AssigneeID: "user-1", ReporterID: "reporter", Status: domain.StatusTodo, Priority: domain.PriorityHigh, Version: 1}
	current := *previous
	current.AssigneeID = "user-2"
	current.Status = domain.StatusInProgress
	current.Version = 2
	activity := event(&current, "actor", events.TaskUpdated, now)
	publications, err := taskPublications(previous, &current, activity)
	if err != nil {
		t.Fatal(err)
	}
	if len(publications) != 3 {
		t.Fatalf("expected update, assignment, and status events; got %d", len(publications))
	}
	want := []string{events.TaskUpdated, events.TaskAssigned, events.TaskStatusChanged}
	for i, publication := range publications {
		if publication.Type != want[i] || publication.Status != "pending" {
			t.Fatalf("unexpected publication %#v", publication)
		}
		var envelope events.Envelope
		if err := json.Unmarshal(publication.Body, &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.ID != publication.EventID {
			t.Fatal("stored event ID must match envelope")
		}
	}
}

func TestTaskPublicationsDoNotRepeatUnchangedAssignment(t *testing.T) {
	task := &domain.Task{ID: primitive.NewObjectID(), WorkspaceID: primitive.NewObjectID(), ProjectID: primitive.NewObjectID(), Title: "Task", AssigneeID: "user-1", ReporterID: "reporter", Status: domain.StatusTodo, Priority: domain.PriorityHigh, Version: 2}
	previous := *task
	publications, err := taskPublications(&previous, task, event(task, "actor", events.TaskUpdated, time.Now().UTC()))
	if err != nil {
		t.Fatal(err)
	}
	if len(publications) != 1 || publications[0].Type != events.TaskUpdated {
		t.Fatalf("unexpected publications: %#v", publications)
	}
}
