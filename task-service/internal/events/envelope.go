package events

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const MaxEventBytes = 240 * 1024

type Envelope struct {
	ID               string          `json:"id"`
	Type             string          `json:"type"`
	Version          int             `json:"version"`
	Source           string          `json:"source"`
	WorkspaceID      string          `json:"workspaceId"`
	AggregateType    string          `json:"aggregateType"`
	AggregateID      string          `json:"aggregateId"`
	AggregateVersion int64           `json:"aggregateVersion"`
	ActorID          string          `json:"actorId,omitempty"`
	OccurredAt       time.Time       `json:"occurredAt"`
	Data             json.RawMessage `json:"data"`
}

type Message struct {
	EventID string
	Type    string
	Subject string
	Body    []byte
}

func NewMessage(activityID primitive.ObjectID, kind, workspaceID, aggregateType, aggregateID string, aggregateVersion int64, actorID string, occurredAt time.Time, payload any) (Message, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return Message{}, fmt.Errorf("marshal event data: %w", err)
	}
	envelope := Envelope{
		ID:               SourceTaskService + ":" + activityID.Hex() + ":" + kind,
		Type:             kind,
		Version:          SchemaVersion,
		Source:           SourceTaskService,
		WorkspaceID:      workspaceID,
		AggregateType:    aggregateType,
		AggregateID:      aggregateID,
		AggregateVersion: aggregateVersion,
		ActorID:          strings.TrimSpace(actorID),
		OccurredAt:       occurredAt.UTC(),
		Data:             data,
	}
	if err := envelope.Validate(Subject(kind)); err != nil {
		return Message{}, err
	}
	body, err := json.Marshal(envelope)
	if err != nil {
		return Message{}, fmt.Errorf("marshal event envelope: %w", err)
	}
	if len(body) > MaxEventBytes {
		return Message{}, fmt.Errorf("event exceeds %d bytes", MaxEventBytes)
	}
	return Message{EventID: envelope.ID, Type: kind, Subject: Subject(kind), Body: body}, nil
}

func (e Envelope) Validate(subject string) error {
	kind, ok := TypeFromSubject(subject)
	if !ok || kind != e.Type || !IsSupported(e.Type) {
		return fmt.Errorf("unsupported event subject or type")
	}
	if strings.TrimSpace(e.ID) == "" || e.Version != SchemaVersion || e.Source != SourceTaskService {
		return fmt.Errorf("invalid event identity")
	}
	if _, err := primitive.ObjectIDFromHex(e.WorkspaceID); err != nil {
		return fmt.Errorf("invalid workspaceId")
	}
	if _, err := primitive.ObjectIDFromHex(e.AggregateID); err != nil {
		return fmt.Errorf("invalid aggregateId")
	}
	if e.AggregateVersion <= 0 || strings.TrimSpace(e.AggregateType) == "" || e.OccurredAt.IsZero() {
		return fmt.Errorf("invalid event aggregate")
	}
	if len(e.Data) == 0 || bytes.Equal(e.Data, []byte("null")) || e.Data[0] != '{' {
		return fmt.Errorf("event data must be an object")
	}
	return nil
}
