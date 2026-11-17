package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/notify/domain"
	"github.com/benditandayusaputra/tepati/api/internal/notify/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify/notifydb"
)

func (r Repository) UpsertSubscription(ctx context.Context, userID uuid.UUID, subscription usecase.PushSubscription, at time.Time) error {
	err := r.queries.UpsertPushSubscription(ctx, notifydb.UpsertPushSubscriptionParams{
		ID: subscription.ID, UserID: userID, Endpoint: subscription.Endpoint, P256dh: subscription.P256dh, Auth: subscription.Auth,
		UserAgent: subscription.UserAgent, CreatedAt: at,
	})
	if err != nil {
		return fmt.Errorf("upsert push subscription: %w", err)
	}
	return nil
}

func (r Repository) DeleteSubscription(ctx context.Context, userID uuid.UUID, endpoint string) error {
	if err := r.queries.DeletePushSubscription(ctx, notifydb.DeletePushSubscriptionParams{Endpoint: endpoint, UserID: userID}); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

func (r Repository) DeleteSubscriptionByID(ctx context.Context, subscriptionID uuid.UUID) error {
	if err := r.queries.DeletePushSubscriptionByID(ctx, subscriptionID); err != nil {
		return fmt.Errorf("delete gone push subscription: %w", err)
	}
	return nil
}

func (r Repository) Subscriptions(ctx context.Context, userID uuid.UUID) ([]usecase.PushSubscription, error) {
	rows, err := r.queries.ListPushSubscriptions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list push subscriptions: %w", err)
	}
	subscriptions := make([]usecase.PushSubscription, 0, len(rows))
	for _, row := range rows {
		subscriptions = append(subscriptions, usecase.PushSubscription{ID: row.ID, Endpoint: row.Endpoint, P256dh: row.P256dh, Auth: row.Auth})
	}
	return subscriptions, nil
}

func (r Repository) MarkPushSuccess(ctx context.Context, subscriptionID uuid.UUID, at time.Time) error {
	if err := r.queries.MarkPushSuccess(ctx, notifydb.MarkPushSuccessParams{ID: subscriptionID, At: &at}); err != nil {
		return fmt.Errorf("mark push success: %w", err)
	}
	return nil
}

func (r Repository) ClaimPushable(ctx context.Context, userID uuid.UUID, since, at time.Time) ([]usecase.Pushable, error) {
	rows, err := r.queries.ClaimPushable(ctx, notifydb.ClaimPushableParams{At: &at, UserID: userID, Since: since, Types: domain.PushTypes})
	if err != nil {
		return nil, fmt.Errorf("claim pushable notifications: %w", err)
	}
	pending := make([]usecase.Pushable, 0, len(rows))
	for _, row := range rows {
		pending = append(pending, usecase.Pushable{ID: row.ID, Title: row.Title, Link: row.Link})
	}
	return pending, nil
}

func (r Repository) MarkDelivered(ctx context.Context, userID, notificationID uuid.UUID, at time.Time) (bool, error) {
	count, err := r.queries.MarkNotificationDelivered(ctx, notifydb.MarkNotificationDeliveredParams{At: &at, ID: notificationID, UserID: userID})
	if err != nil {
		return false, fmt.Errorf("mark notification delivered: %w", err)
	}
	return count > 0, nil
}

func (r Repository) InsertNotification(ctx context.Context, userID uuid.UUID, notice usecase.Pushable, at time.Time) error {
	return notify.Send(ctx, database.ExecutorOf(ctx, r.pool), userID, notify.Notification{
		ID: notice.ID, Type: notice.Type, Title: notice.Title, Link: notice.Link, CreatedAt: at,
	})
}

func (r Repository) OwnedOrganizationID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	id, err := r.queries.OwnedOrganizationID(ctx, userID)
	if database.IsNoRows(err) {
		return uuid.Nil, kernel.ErrNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("get owned organization: %w", err)
	}
	return id, nil
}

func (r Repository) Receipts(ctx context.Context, link, kind string) ([]usecase.Receipt, error) {
	rows, err := r.queries.NotificationReceipts(ctx, notifydb.NotificationReceiptsParams{Link: link, Type: kind})
	if err != nil {
		return nil, fmt.Errorf("list receipts: %w", err)
	}
	receipts := make([]usecase.Receipt, 0, len(rows))
	for _, row := range rows {
		receipts = append(receipts, usecase.Receipt{RecipientName: row.RecipientName, SentAt: row.CreatedAt, DeliveredAt: row.DeliveredAt, ReadAt: row.ReadAt})
	}
	return receipts, nil
}
