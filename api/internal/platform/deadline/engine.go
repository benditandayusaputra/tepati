package deadline

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline/deadlinedb"
)

const (
	maxSleep       = 5 * time.Minute
	retryStep      = time.Minute
	listenBackoff  = 5 * time.Second
	channel        = "LISTEN tepati_deadlines"
	maxErrorLength = 500
)

type Clock interface {
	Now() time.Time
}

type Handler interface {
	Handle(ctx context.Context, due Due) error
}

type HandlerFunc func(ctx context.Context, due Due) error

func (f HandlerFunc) Handle(ctx context.Context, due Due) error {
	return f(ctx, due)
}

type Engine struct {
	pool     *pgxpool.Pool
	clock    Clock
	logger   *slog.Logger
	handlers map[string]Handler
	wake     chan struct{}
}

func NewEngine(pool *pgxpool.Pool, clock Clock, logger *slog.Logger) *Engine {
	return &Engine{pool: pool, clock: clock, logger: logger, handlers: map[string]Handler{}, wake: make(chan struct{}, 1)}
}

func (e *Engine) Register(kind string, handler Handler) {
	e.handlers[kind] = handler
}

func (e *Engine) Wake() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) Run(ctx context.Context) {
	go e.listen(ctx)
	for {
		if _, err := e.RunDue(ctx); err != nil {
			e.logger.Error("run due deadlines", slog.String("error", err.Error()))
		}
		timer := time.NewTimer(e.untilNext(ctx))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-e.wake:
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (e *Engine) RunDue(ctx context.Context) (int, error) {
	processed := 0
	for {
		isClaimed, err := e.runOne(ctx)
		if err != nil || !isClaimed {
			return processed, err
		}
		processed++
	}
}

func (e *Engine) runOne(ctx context.Context) (bool, error) {
	isClaimed := false
	err := database.InTx(ctx, e.pool, func(txCtx context.Context, tx pgx.Tx) error {
		queries := deadlinedb.New(tx)
		row, err := queries.ClaimDueDeadline(txCtx, e.clock.Now())
		if database.IsNoRows(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("claim deadline: %w", err)
		}
		isClaimed = true
		due := Due{SubjectType: row.SubjectType, SubjectID: row.SubjectID, Kind: row.Kind, DueAt: row.DueAt, Attempts: int(row.Attempts)}
		return e.settle(txCtx, queries, row.ID, due)
	})
	return isClaimed, err
}

func (e *Engine) settle(ctx context.Context, queries *deadlinedb.Queries, id uuid.UUID, due Due) error {
	now := e.clock.Now()
	handlerErr := e.handle(ctx, due)
	if handlerErr == nil {
		return queries.CompleteDeadline(ctx, deadlinedb.CompleteDeadlineParams{At: &now, ID: id, ClaimedDueAt: due.DueAt})
	}
	e.logger.Error("deadline handler failed", slog.String("kind", due.Kind), slog.String("error", handlerErr.Error()))
	message := handlerErr.Error()
	if len(message) > maxErrorLength {
		message = message[:maxErrorLength]
	}
	retryAt := now.Add(time.Duration(due.Attempts+1) * retryStep)
	return queries.RetryDeadline(ctx, deadlinedb.RetryDeadlineParams{DueAt: retryAt, LastError: message, ID: id})
}

var errNoHandler = errors.New("no handler registered")

func (e *Engine) handle(ctx context.Context, due Due) error {
	handler, found := e.handlers[due.Kind]
	if !found {
		return fmt.Errorf("%w for %s", errNoHandler, due.Kind)
	}
	return database.Nested(ctx, func(nested context.Context) error {
		return handler.Handle(nested, due)
	})
}

func (e *Engine) untilNext(ctx context.Context) time.Duration {
	next, err := deadlinedb.New(e.pool).NextDueAt(ctx)
	if err != nil {
		return maxSleep
	}
	return min(max(next.Sub(e.clock.Now()), 0), maxSleep)
}

func (e *Engine) listen(ctx context.Context) {
	for ctx.Err() == nil {
		if err := e.waitForSignals(ctx); err != nil && ctx.Err() == nil {
			e.logger.Error("listen deadlines", slog.String("error", err.Error()))
			timer := time.NewTimer(listenBackoff)
			select {
			case <-ctx.Done():
			case <-timer.C:
			}
			timer.Stop()
		}
	}
}

func (e *Engine) waitForSignals(ctx context.Context) error {
	conn, err := e.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire listen connection: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, channel); err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	for {
		if _, err := conn.Conn().WaitForNotification(ctx); err != nil {
			return fmt.Errorf("wait notification: %w", err)
		}
		e.Wake()
	}
}
