package usecase

import (
	"context"

	"github.com/google/uuid"
)

type Journal interface {
	FailedCharged(ctx context.Context, id uuid.UUID) error
}

type noJournal struct{}

func (noJournal) FailedCharged(context.Context, uuid.UUID) error {
	return nil
}

func (s *Service) journal() Journal {
	if s.Journal == nil {
		return noJournal{}
	}
	return s.Journal
}
