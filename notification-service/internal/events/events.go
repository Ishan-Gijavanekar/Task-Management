package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const MaxEventBytes = 240 * 1024

var ErrInvalidEvent = errors.New("invalid event")

func invalid(code string) error { return fmt.Errorf("%w: %s", ErrInvalidEvent, code) }

type Envelope struct {
	ID               string          `json:"id"`
	Type             string          `json:"type"`
	Version          int             `json:"version"`
	Source           string          `json:"source"`
	WorkspaceID      string          `json:"workspaceId"`
	AggregateType    string          `json:"aggregateType"`
	AggregateID      string          `json:"aggregateId"`
	AggregateVersion int64           `json:"aggregateVersion"`
	ActorID          string          `json:"actorId"`
	OccurredAt       time.Time       `json:"occurredAt"`
	Data             json.RawMessage `json:"data"`
}

type TaskPayload struct {
	TaskID             string     `json:"taskId"`
	ProjectID          string     `json:"projectId"`
	Title              string     `json:"title"`
	AssigneeID         string     `json:"assigneeId"`
	PreviousAssigneeID string     `json:"previousAssigneeId"`
	ReporterID         string     `json:"reporterId"`
	Status             string     `json:"status"`
	PreviousStatus     string     `json:"previousStatus"`
	Priority           string     `json:"priority"`
	Archived           bool       `json:"archived"`
	DueDate            *time.Time `json:"dueDate"`
	PreviousDueDate    *time.Time `json:"previousDueDate"`
}

type CommentPayload struct {
	CommentID  string   `json:"commentId"`
	TaskID     string   `json:"taskId"`
	ProjectID  string   `json:"projectId"`
	AuthorID   string   `json:"authorId"`
	MentionIDs []string `json:"mentionIds"`
	Deleted    bool     `json:"deleted"`
}

type Decoded struct {
	Envelope Envelope
	Task     TaskPayload
	Comment  CommentPayload
}

func Decode(subject string, body []byte) (*Decoded, error) {
	if len(body) == 0 || len(body) > MaxEventBytes {
		return nil, invalid("invalid_payload")
	}
	var envelope Envelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, invalid("invalid_envelope")
	}
	expected := "events." + envelope.Type + ".v1"
	if subject != expected || envelope.Version != 1 || envelope.Source != "task-service" || (!strings.HasPrefix(envelope.Type, "task.") && !strings.HasPrefix(envelope.Type, "comment.")) {
		return nil, invalid("unsupported_version_or_subject")
	}
	if envelope.ID == "" || (envelope.AggregateType != "task" && envelope.AggregateType != "comment") || envelope.AggregateVersion <= 0 || envelope.OccurredAt.IsZero() {
		return nil, invalid("invalid_envelope")
	}
	if _, err := primitive.ObjectIDFromHex(envelope.WorkspaceID); err != nil {
		return nil, invalid("invalid_workspace")
	}
	if _, err := primitive.ObjectIDFromHex(envelope.AggregateID); err != nil {
		return nil, invalid("invalid_aggregate")
	}
	if envelope.AggregateType == "comment" {
		var comment CommentPayload
		if err := json.Unmarshal(envelope.Data, &comment); err != nil {
			return nil, invalid("invalid_payload")
		}
		if comment.CommentID != envelope.AggregateID {
			return nil, invalid("aggregate_mismatch")
		}
		if _, err := primitive.ObjectIDFromHex(comment.TaskID); err != nil {
			return nil, invalid("invalid_task")
		}
		if _, err := primitive.ObjectIDFromHex(comment.ProjectID); err != nil {
			return nil, invalid("invalid_project")
		}
		return &Decoded{Envelope: envelope, Comment: comment, Task: TaskPayload{TaskID: comment.TaskID, ProjectID: comment.ProjectID}}, nil
	}
	var task TaskPayload
	if err := json.Unmarshal(envelope.Data, &task); err != nil {
		return nil, invalid("invalid_payload")
	}
	if task.TaskID != envelope.AggregateID {
		return nil, invalid("aggregate_mismatch")
	}
	if _, err := primitive.ObjectIDFromHex(task.ProjectID); err != nil {
		return nil, invalid("invalid_project")
	}
	return &Decoded{Envelope: envelope, Task: task}, nil
}
