package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/notify/domain"
)

const (
	testTitle = "Uji pemberitahuan dorong dari Tepati"
	testLink  = "/app/pemberitahuan"
)

type Pusher interface {
	PublicKey() string
	Send(ctx context.Context, subscription PushSubscription, payload []byte) (int, error)
}

type PushRepository interface {
	UpsertSubscription(ctx context.Context, userID uuid.UUID, subscription PushSubscription, at time.Time) error
	DeleteSubscription(ctx context.Context, userID uuid.UUID, endpoint string) error
	DeleteSubscriptionByID(ctx context.Context, subscriptionID uuid.UUID) error
	Subscriptions(ctx context.Context, userID uuid.UUID) ([]PushSubscription, error)
	MarkPushSuccess(ctx context.Context, subscriptionID uuid.UUID, at time.Time) error
	ClaimPushable(ctx context.Context, userID uuid.UUID, since, at time.Time) ([]Pushable, error)
	MarkDelivered(ctx context.Context, userID, notificationID uuid.UUID, at time.Time) (bool, error)
	InsertNotification(ctx context.Context, userID uuid.UUID, notice Pushable, at time.Time) error
	OwnedOrganizationID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error)
	Receipts(ctx context.Context, link, kind string) ([]Receipt, error)
}

type PushSubscription struct {
	ID        uuid.UUID
	Endpoint  string
	P256dh    string
	Auth      string
	UserAgent string
}

type Pushable struct {
	ID    uuid.UUID
	Type  string
	Title string
	Link  string
}

type Receipt struct {
	RecipientName string
	SentAt        time.Time
	DeliveredAt   *time.Time
	ReadAt        *time.Time
}

type PushService struct {
	Repository    PushRepository
	Pusher        Pusher
	Clock         Clock
	IDs           IDGenerator
	AllowLoopback bool
}

type IDGenerator interface {
	NewID() uuid.UUID
}

func (s *PushService) PublicKey() string {
	return s.Pusher.PublicKey()
}

func (s *PushService) Subscribe(ctx context.Context, userID uuid.UUID, subscription PushSubscription) error {
	if !domain.IsAllowedEndpoint(subscription.Endpoint, s.AllowLoopback) || subscription.P256dh == "" || subscription.Auth == "" {
		return kernel.Invalid("endpoint", "PUSH_ENDPOINT_INVALID")
	}
	subscription.ID = s.IDs.NewID()
	return s.Repository.UpsertSubscription(ctx, userID, subscription, s.Clock.Now())
}

func (s *PushService) Unsubscribe(ctx context.Context, userID uuid.UUID, endpoint string) error {
	return s.Repository.DeleteSubscription(ctx, userID, endpoint)
}

func (s *PushService) SendTest(ctx context.Context, userID uuid.UUID) error {
	notice := Pushable{ID: s.IDs.NewID(), Type: "PUSH_TEST", Title: testTitle, Link: testLink}
	return s.Repository.InsertNotification(ctx, userID, notice, s.Clock.Now())
}

func (s *PushService) Dispatch(ctx context.Context, userID uuid.UUID) error {
	now := s.Clock.Now()
	pending, err := s.Repository.ClaimPushable(ctx, userID, now.Add(-domain.PushWindow), now)
	if err != nil || len(pending) == 0 {
		return err
	}
	subscriptions, err := s.Repository.Subscriptions(ctx, userID)
	if err != nil {
		return err
	}
	for _, notice := range pending {
		if err := s.pushToAll(ctx, subscriptions, notice); err != nil {
			return err
		}
	}
	return nil
}

func (s *PushService) pushToAll(ctx context.Context, subscriptions []PushSubscription, notice Pushable) error {
	payload, err := json.Marshal(map[string]string{"id": notice.ID.String(), "title": notice.Title, "link": notice.Link})
	if err != nil {
		return fmt.Errorf("encode push payload: %w", err)
	}
	for _, subscription := range subscriptions {
		status, err := s.Pusher.Send(ctx, subscription, payload)
		switch {
		case err != nil:
			continue
		case domain.IsGone(status):
			err = s.Repository.DeleteSubscriptionByID(ctx, subscription.ID)
		default:
			err = s.Repository.MarkPushSuccess(ctx, subscription.ID, s.Clock.Now())
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *PushService) Delivered(ctx context.Context, userID, notificationID uuid.UUID) error {
	_, err := s.Repository.MarkDelivered(ctx, userID, notificationID, s.Clock.Now())
	return err
}

const closureLinkPrefix = "/app/jadwal/toko/"

func (s *PushService) ClosureReceipts(ctx context.Context, userID uuid.UUID) ([]Receipt, error) {
	orgID, err := s.Repository.OwnedOrganizationID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.Repository.Receipts(ctx, closureLinkPrefix+orgID.String(), "CLOSURE_ANNOUNCED")
}
