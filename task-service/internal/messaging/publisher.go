package messaging

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
)

type Publisher struct {
	stream string
	js     jetstream.JetStream
}

func NewPublisher(js jetstream.JetStream, stream string) *Publisher {
	return &Publisher{js: js, stream: stream}
}

func (p *Publisher) Publish(ctx context.Context, subject, eventID string, body []byte) error {
	ack, err := p.js.Publish(ctx, subject, body, jetstream.WithMsgID(eventID), jetstream.WithExpectStream(p.stream))
	if err != nil {
		return fmt.Errorf("publish event: %w", err)
	}
	if ack.Stream != p.stream {
		return fmt.Errorf("unexpected acknowledgment stream %q", ack.Stream)
	}
	return nil
}
