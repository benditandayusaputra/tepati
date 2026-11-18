package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/notify/domain"
	"github.com/benditandayusaputra/tepati/api/internal/notify/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify/notifydb"
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *notifydb.Queries
}

func New(pool *pgxpool.Pool) Repository {
	return Repository{pool: pool, queries: notifydb.New(pool)}
}

func (r Repository) List(ctx context.Context, userID uuid.UUID, query usecase.InboxQuery) ([]usecase.Notification, error) {
	rows, err := r.queries.ListNotificationsPage(ctx, notifydb.ListNotificationsPageParams{
		UserID: userID, OnlyUnread: query.Filter.IsUnreadOnly(), OnlyUrgent: query.Filter.IsUrgentOnly(),
		AfterID: query.After, RowLimit: domain.InboxFetchLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	items := make([]usecase.Notification, 0, len(rows))
	for _, row := range rows {
		items = append(items, usecase.Notification(row))
	}
	return items, nil
}

func (r Repository) Unread(ctx context.Context, userID uuid.UUID) (int, error) {
	count, err := r.queries.CountUnreadNotifications(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}
	return int(count), nil
}

func (r Repository) Latest(ctx context.Context, userID uuid.UUID) (*usecase.Notification, error) {
	row, err := r.queries.LatestNotification(ctx, userID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("latest notification: %w", err)
	}
	latest := usecase.Notification(row)
	return &latest, nil
}

func (r Repository) MarkRead(ctx context.Context, userID, notificationID uuid.UUID, at time.Time) (bool, error) {
	rows, err := r.queries.MarkNotificationRead(ctx, notifydb.MarkNotificationReadParams{At: &at, ID: notificationID, UserID: userID})
	if err != nil {
		return false, fmt.Errorf("mark notification read: %w", err)
	}
	return rows > 0, nil
}

func (r Repository) MarkAllRead(ctx context.Context, userID uuid.UUID, at time.Time) error {
	if err := r.queries.MarkAllNotificationsRead(ctx, notifydb.MarkAllNotificationsReadParams{At: &at, UserID: userID}); err != nil {
		return fmt.Errorf("mark all notifications read: %w", err)
	}
	return nil
}

func (r Repository) Signal(ctx context.Context, userID uuid.UUID) error {
	if err := r.queries.SignalNotification(ctx, userID.String()); err != nil {
		return fmt.Errorf("signal notification: %w", err)
	}
	return nil
}
