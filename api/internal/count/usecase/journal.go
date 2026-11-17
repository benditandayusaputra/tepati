package usecase

import (
	"context"

	"github.com/google/uuid"
)

type Journal interface {
	CountRecorded(ctx context.Context, id uuid.UUID) error
	CountConfirmed(ctx context.Context, id uuid.UUID) error
	CountCorrected(ctx context.Context, id uuid.UUID) error
}

type noJournal struct{}

func (noJournal) CountRecorded(context.Context, uuid.UUID) error {
	return nil
}

func (noJournal) CountConfirmed(context.Context, uuid.UUID) error {
	return nil
}

func (noJournal) CountCorrected(context.Context, uuid.UUID) error {
	return nil
}

func (s *Service) journal() Journal {
	if s.Journal == nil {
		return noJournal{}
	}
	return s.Journal
}
