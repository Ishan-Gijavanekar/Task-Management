package consumer

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/events"
	"github.com/Ishan-Gijavanekar/notification-service/internal/repository"
	"github.com/nats-io/nats.go/jetstream"
)

const DurableName = "notification-service-v1"

type Runner struct {
	consumer    jetstream.Consumer
	processor   *Processor
	deadLetters repository.DeadLetterRepository
	logger      *slog.Logger
	timeout     time.Duration
}

func NewRunner(ctx context.Context, js jetstream.JetStream, stream string, processor *Processor, deadLetters repository.DeadLetterRepository, logger *slog.Logger, timeout time.Duration) (*Runner, error) {
	consumer, err := js.CreateOrUpdateConsumer(ctx, stream, jetstream.ConsumerConfig{Durable: DurableName, AckPolicy: jetstream.AckExplicitPolicy, DeliverPolicy: jetstream.DeliverAllPolicy, FilterSubjects: []string{"events.task.*.v1", "events.comment.*.v1"}, AckWait: 60 * time.Second, MaxAckPending: 32, MaxDeliver: -1})
	if err != nil {
		return nil, err
	}
	return &Runner{consumer: consumer, processor: processor, deadLetters: deadLetters, logger: logger, timeout: timeout}, nil
}

func (r *Runner) Run(ctx context.Context) error {
	messages, err := r.consumer.Messages(jetstream.PullMaxMessages(1))
	if err != nil {
		return err
	}
	defer messages.Stop()
	for {
		message, err := messages.Next()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			r.logger.Warn("consumer receive failed", "error", err)
			continue
		}
		processingCtx, cancel := context.WithTimeout(ctx, r.timeout)
		err = r.processor.Process(processingCtx, message.Subject(), message.Data())
		cancel()
		if err == nil {
			ackCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			ackErr := message.DoubleAck(ackCtx)
			stop()
			if ackErr != nil {
				r.logger.Warn("consumer acknowledgment failed", "error", ackErr)
			}
			continue
		}
		if errors.Is(err, events.ErrInvalidEvent) {
			metadata, metadataErr := message.Metadata()
			if metadataErr == nil {
				quarantineCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
				quarantineErr := r.deadLetters.Quarantine(quarantineCtx, DurableName, metadata.Stream, metadata.Sequence.Stream, message.Subject(), message.Data(), "invalid_event", time.Now().UTC())
				stop()
				if quarantineErr == nil {
					_ = message.Ack()
					continue
				}
			}
		}
		_ = message.NakWithDelay(5 * time.Second)
	}
}
