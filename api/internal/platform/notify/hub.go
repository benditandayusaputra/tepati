package notify

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	listenStatement = "LISTEN tepati_notifications"
	listenBackoff   = 5 * time.Second
)

type Hub struct {
	pool        *pgxpool.Pool
	logger      *slog.Logger
	mu          sync.Mutex
	subscribers map[uuid.UUID]map[chan struct{}]struct{}
	observers   []func(context.Context, uuid.UUID)
}

func (h *Hub) Observe(observer func(context.Context, uuid.UUID)) {
	h.observers = append(h.observers, observer)
}

func NewHub(pool *pgxpool.Pool, logger *slog.Logger) *Hub {
	return &Hub{pool: pool, logger: logger, subscribers: map[uuid.UUID]map[chan struct{}]struct{}{}}
}

func (h *Hub) Subscribe(userID uuid.UUID) (<-chan struct{}, func()) {
	signal := make(chan struct{}, 1)
	h.mu.Lock()
	if h.subscribers[userID] == nil {
		h.subscribers[userID] = map[chan struct{}]struct{}{}
	}
	h.subscribers[userID][signal] = struct{}{}
	h.mu.Unlock()
	return signal, func() {
		h.mu.Lock()
		delete(h.subscribers[userID], signal)
		if len(h.subscribers[userID]) == 0 {
			delete(h.subscribers, userID)
		}
		h.mu.Unlock()
	}
}

func (h *Hub) publish(userID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for signal := range h.subscribers[userID] {
		select {
		case signal <- struct{}{}:
		default:
		}
	}
}

func (h *Hub) Run(ctx context.Context) {
	for ctx.Err() == nil {
		err := h.listen(ctx)
		if err == nil || ctx.Err() != nil {
			continue
		}
		h.logger.Error("listen notifications", slog.String("error", err.Error()))
		timer := time.NewTimer(listenBackoff)
		select {
		case <-ctx.Done():
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (h *Hub) listen(ctx context.Context) error {
	conn, err := h.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire listen connection: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, listenStatement); err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	for {
		notification, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			return fmt.Errorf("wait notification: %w", err)
		}
		if userID, err := uuid.Parse(notification.Payload); err == nil {
			h.publish(userID)
			h.notifyObservers(ctx, userID)
		}
	}
}

func (h *Hub) notifyObservers(ctx context.Context, userID uuid.UUID) {
	for _, observer := range h.observers {
		go observer(context.WithoutCancel(ctx), userID)
	}
}
