package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Ishan-Gijavanekar/task-service/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type outboxRepoStub struct {
	publication       *domain.Publication
	published, failed bool
}

func (r *outboxRepoStub) ClaimPublication(context.Context, time.Time, time.Duration, int) (*domain.Publication, error) {
	value := r.publication
	r.publication = nil
	return value, nil
}
func (r *outboxRepoStub) MarkPublished(context.Context, primitive.ObjectID, string, time.Time, time.Duration) error {
	r.published = true
	return nil
}
func (r *outboxRepoStub) MarkPublicationFailure(context.Context, primitive.ObjectID, string, time.Time, bool, string) error {
	r.failed = true
	return nil
}

type publisherStub struct{ err error }

func (p publisherStub) Publish(context.Context, string, string, []byte) error { return p.err }
func (p publisherStub) Available() bool                                       { return true }

func testOutbox(repo *outboxRepoStub, publisher publisherStub) *Outbox {
	return NewOutbox(repo, publisher, OutboxConfig{Workers: 1, MaxAttempts: 3, PollInterval: time.Millisecond, PublishTimeout: time.Second, DatabaseTimeout: time.Second, LeaseDuration: time.Second, BaseRetryDelay: time.Millisecond, MaxRetryDelay: time.Second, PublishedRetention: time.Hour}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestOutboxMarksAcknowledgedPublication(t *testing.T) {
	repo := &outboxRepoStub{publication: &domain.Publication{ID: primitive.NewObjectID(), Subject: "events.task.created.v1", EventID: "event", LeaseToken: "lease"}}
	if !testOutbox(repo, publisherStub{}).processOne(context.Background()) || !repo.published || repo.failed {
		t.Fatal("expected publication to be marked published")
	}
}

func TestOutboxRetriesPublishFailure(t *testing.T) {
	repo := &outboxRepoStub{publication: &domain.Publication{ID: primitive.NewObjectID(), Subject: "events.task.created.v1", EventID: "event", LeaseToken: "lease", Attempts: 1}}
	if !testOutbox(repo, publisherStub{err: errors.New("nats unavailable")}).processOne(context.Background()) || !repo.failed || repo.published {
		t.Fatal("expected failed publication to be rescheduled")
	}
}
