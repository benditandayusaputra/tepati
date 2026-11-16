package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type Clock interface {
	Now() time.Time
}

type Repository interface {
	List(ctx context.Context, userID uuid.UUID) ([]Notification, error)
	Unread(ctx context.Context, userID uuid.UUID) (int, error)
	Latest(ctx context.Context, userID uuid.UUID) (*Notification, error)
	MarkRead(ctx context.Context, userID, notificationID uuid.UUID, at time.Time) (bool, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID, at time.Time) error
}

type Notification struct {
	ID        uuid.UUID
	Type      string
	Urgency   string
	Title     string
	Body      string
	Link      string
	ReadAt    *time.Time
	CreatedAt time.Time
}

type Inbox struct {
	Items  []Notification
	Unread int
}

type Snapshot struct {
	Unread int
	Latest *Notification
}

type Service struct {
	Repository Repository
	Clock      Clock
}

func (s *Service) Inbox(ctx context.Context, userID uuid.UUID) (Inbox, error) {
	items, err := s.Repository.List(ctx, userID)
	if err != nil {
		return Inbox{}, err
	}
	unread, err := s.Repository.Unread(ctx, userID)
	return Inbox{Items: items, Unread: unread}, err
}

func (s *Service) Snapshot(ctx context.Context, userID uuid.UUID) (Snapshot, error) {
	unread, err := s.Repository.Unread(ctx, userID)
	if err != nil {
		return Snapshot{}, err
	}
	latest, err := s.Repository.Latest(ctx, userID)
	return Snapshot{Unread: unread, Latest: latest}, err
}

func (s *Service) MarkRead(ctx context.Context, userID, notificationID uuid.UUID) error {
	isMarked, err := s.Repository.MarkRead(ctx, userID, notificationID, s.Clock.Now())
	if err != nil {
		return err
	}
	if !isMarked {
		return kernel.ErrNotFound
	}
	return nil
}

func (s *Service) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	return s.Repository.MarkAllRead(ctx, userID, s.Clock.Now())
}
