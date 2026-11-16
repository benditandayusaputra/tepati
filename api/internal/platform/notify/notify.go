package notify

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/notify/notifydb"
)

const (
	UrgencyNormal = "NORMAL"
	UrgencyUrgent = "URGENT"
)

type Notification struct {
	ID        uuid.UUID
	Type      string
	Urgency   string
	Title     string
	Body      string
	Link      string
	CreatedAt time.Time
}

func SendToOrganization(ctx context.Context, db notifydb.DBTX, orgID uuid.UUID, notification Notification) error {
	userID, err := notifydb.New(db).OwnerOfOrganization(ctx, orgID)
	if err != nil {
		return fmt.Errorf("find owner of organization: %w", err)
	}
	return Send(ctx, db, userID, notification)
}

func Send(ctx context.Context, db notifydb.DBTX, userID uuid.UUID, notification Notification) error {
	urgency := notification.Urgency
	if urgency == "" {
		urgency = UrgencyNormal
	}
	queries := notifydb.New(db)
	err := queries.InsertNotification(ctx, notifydb.InsertNotificationParams{
		ID: notification.ID, UserID: userID, Type: notification.Type, Urgency: urgency, Title: notification.Title,
		Body: notification.Body, Link: notification.Link, CreatedAt: notification.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert notification %s: %w", notification.Type, err)
	}
	if err := queries.SignalNotification(ctx, userID.String()); err != nil {
		return fmt.Errorf("signal notification: %w", err)
	}
	return nil
}
