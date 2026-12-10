package messaging

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type Publisher struct {
	stream     string
	js         jetstream.JetStream
	connection *nats.Conn
}

func NewPublisher(js jetstream.JetStream, stream string, connection *nats.Conn) *Publisher {
	return &Publisher{js: js, stream: stream, connection: connection}
}

func (p *Publisher) Available() bool { return p.connection != nil && p.connection.IsConnected() }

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
