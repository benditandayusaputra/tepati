package mail

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/platform/mail/maildb"
)

const (
	batchSize       = 20
	maxSendAttempts = 5
	fallbackPoll    = time.Minute
)

type Clock interface {
	Now() time.Time
}

type Sender interface {
	Send(ctx context.Context, message Message) error
}

type Worker struct {
	pool     *pgxpool.Pool
	sender   Sender
	renderer Renderer
	clock    Clock
	logger   *slog.Logger
	wake     chan struct{}
}

func NewWorker(pool *pgxpool.Pool, sender Sender, renderer Renderer, clock Clock, logger *slog.Logger) *Worker {
	return &Worker{pool: pool, sender: sender, renderer: renderer, clock: clock, logger: logger, wake: make(chan struct{}, 1)}
}

func (w *Worker) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(fallbackPoll)
	defer ticker.Stop()
	for {
		if err := w.deliverPending(ctx); err != nil {
			w.logger.Error("deliver pending email", slog.String("error", err.Error()))
		}
		select {
		case <-ctx.Done():
			return
		case <-w.wake:
		case <-ticker.C:
		}
	}
}

func (w *Worker) deliverPending(ctx context.Context) error {
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		queries := maildb.New(tx)
		pending, err := queries.ClaimPendingEmails(ctx, batchSize)
		if err != nil {
			return fmt.Errorf("claim pending email: %w", err)
		}
		for _, email := range pending {
			if err := w.deliver(ctx, queries, email); err != nil {
				return err
			}
		}
		return nil
	})
}

func (w *Worker) deliver(ctx context.Context, queries *maildb.Queries, email maildb.ClaimPendingEmailsRow) error {
	if sendErr := w.send(ctx, email); sendErr != nil {
		w.logger.Warn("email attempt failed", slog.String("template", email.Template), slog.String("error", sendErr.Error()))
		return queries.MarkEmailAttemptFailed(ctx, maildb.MarkEmailAttemptFailedParams{ID: email.ID, MaxAttempts: maxSendAttempts})
	}
	sentAt := w.clock.Now()
	return queries.MarkEmailSent(ctx, maildb.MarkEmailSentParams{ID: email.ID, SentAt: &sentAt})
}

func (w *Worker) send(ctx context.Context, email maildb.ClaimPendingEmailsRow) error {
	var payload map[string]string
	if err := json.Unmarshal(email.Payload, &payload); err != nil {
		return fmt.Errorf("decode payload: %w", err)
	}
	message, err := w.renderer.Render(email.ToEmail, email.Template, payload)
	if err != nil {
		return err
	}
	return w.sender.Send(ctx, message)
}
