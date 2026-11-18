package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/notify/domain"
)

type Clock interface {
	Now() time.Time
}

type InboxQuery struct {
	Filter domain.InboxFilter
	After  *uuid.UUID
}

type Repository interface {
	List(ctx context.Context, userID uuid.UUID, query InboxQuery) ([]Notification, error)
	Unread(ctx context.Context, userID uuid.UUID) (int, error)
	Latest(ctx context.Context, userID uuid.UUID) (*Notification, error)
	MarkRead(ctx context.Context, userID, notificationID uuid.UUID, at time.Time) (bool, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID, at time.Time) error
	Signal(ctx context.Context, userID uuid.UUID) error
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
	Items      []Notification
	Unread     int
	Filter     domain.InboxFilter
	NextCursor *uuid.UUID
}

type Snapshot struct {
	Unread int
	Latest *Notification
}

type Service struct {
	Repository Repository
	Clock      Clock
}

func (s *Service) Inbox(ctx context.Context, userID uuid.UUID, query InboxQuery) (Inbox, error) {
	query.Filter = domain.ParseInboxFilter(string(query.Filter))
	rows, err := s.Repository.List(ctx, userID, query)
	if err != nil {
		return Inbox{}, err
	}
	unread, err := s.Repository.Unread(ctx, userID)
	items, cursor := pageOf(rows)
	return Inbox{Items: items, Unread: unread, Filter: query.Filter, NextCursor: cursor}, err
}

func pageOf(rows []Notification) ([]Notification, *uuid.UUID) {
	if !domain.HasMoreInbox(len(rows)) {
		return rows, nil
	}
	page := rows[:domain.InboxPageSize]
	cursor := page[len(page)-1].ID
	return page, &cursor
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
	return s.Repository.Signal(ctx, userID)
}

func (s *Service) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	if err := s.Repository.MarkAllRead(ctx, userID, s.Clock.Now()); err != nil {
		return err
	}
	return s.Repository.Signal(ctx, userID)
}
