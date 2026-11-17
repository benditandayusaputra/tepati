package usecase

import (
	"context"

	"github.com/google/uuid"
)

type Journal interface {
	DropDeparted(ctx context.Context, id uuid.UUID) error
	DropStocked(ctx context.Context, id uuid.UUID) error
	DropCancelled(ctx context.Context, id uuid.UUID) error
	DropConfirmed(ctx context.Context, id uuid.UUID) error
}

type noJournal struct{}

func (noJournal) DropDeparted(context.Context, uuid.UUID) error {
	return nil
}

func (noJournal) DropStocked(context.Context, uuid.UUID) error {
	return nil
}

func (noJournal) DropCancelled(context.Context, uuid.UUID) error {
	return nil
}

func (noJournal) DropConfirmed(context.Context, uuid.UUID) error {
	return nil
}

func (s *Service) journal() Journal {
	if s.Journal == nil {
		return noJournal{}
	}
	return s.Journal
}
