package worker

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/Ishan-Gijavanekar/task-service/internal/repository"
)

type EventPublisher interface {
	Publish(context.Context, string, string, []byte) error
	Available() bool
}

type OutboxConfig struct {
	Workers, MaxAttempts                                                                                            int
	PollInterval, PublishTimeout, DatabaseTimeout, LeaseDuration, BaseRetryDelay, MaxRetryDelay, PublishedRetention time.Duration
}

type Outbox struct {
	repo      repository.OutboxRepository
	publisher EventPublisher
	cfg       OutboxConfig
	logger    *slog.Logger
}

func NewOutbox(repo repository.OutboxRepository, publisher EventPublisher, cfg OutboxConfig, logger *slog.Logger) *Outbox {
	return &Outbox{repo: repo, publisher: publisher, cfg: cfg, logger: logger}
}

func (w *Outbox) Run(ctx context.Context) {
	var group sync.WaitGroup
	for range w.cfg.Workers {
		group.Add(1)
		go func() { defer group.Done(); w.loop(ctx) }()
	}
	group.Wait()
}

func (w *Outbox) loop(ctx context.Context) {
	ticker := time.NewTicker(w.cfg.PollInterval)
	defer ticker.Stop()
	for {
		if !w.processOne(ctx) {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
		if ctx.Err() != nil {
			return
		}
	}
}

func (w *Outbox) processOne(ctx context.Context) bool {
	if !w.publisher.Available() {
		return false
	}
	now := time.Now().UTC()
	dbCtx, cancel := context.WithTimeout(ctx, w.cfg.DatabaseTimeout)
	publication, err := w.repo.ClaimPublication(dbCtx, now, w.cfg.LeaseDuration, w.cfg.MaxAttempts)
	cancel()
	if err != nil {
		w.logger.Warn("outbox claim failed", "error", err)
		return false
	}
	if publication == nil {
		return false
	}
	publishCtx, stop := context.WithTimeout(ctx, w.cfg.PublishTimeout)
	err = w.publisher.Publish(publishCtx, publication.Subject, publication.EventID, publication.Body)
	stop()
	dbCtx, cancel = context.WithTimeout(context.WithoutCancel(ctx), w.cfg.DatabaseTimeout)
	defer cancel()
	if err == nil {
		if markErr := w.repo.MarkPublished(dbCtx, publication.ID, publication.LeaseToken, time.Now().UTC(), w.cfg.PublishedRetention); markErr != nil {
			w.logger.Warn("outbox completion failed", "error", markErr)
		}
		return true
	}
	exhausted := publication.Attempts >= w.cfg.MaxAttempts
	retryAt := time.Now().UTC().Add(w.retryDelay(publication.Attempts))
	if markErr := w.repo.MarkPublicationFailure(dbCtx, publication.ID, publication.LeaseToken, retryAt, exhausted, "publish_failed"); markErr != nil {
		w.logger.Warn("outbox failure update failed", "error", markErr)
	}
	return true
}

func (w *Outbox) retryDelay(attempt int) time.Duration {
	delay := w.cfg.BaseRetryDelay
	for i := 1; i < attempt && delay < w.cfg.MaxRetryDelay/2; i++ {
		delay *= 2
	}
	if delay > w.cfg.MaxRetryDelay {
		delay = w.cfg.MaxRetryDelay
	}
	half := delay / 2
	if half <= 0 {
		return delay
	}
	return half + time.Duration(rand.Int64N(int64(delay-half)+1))
}
