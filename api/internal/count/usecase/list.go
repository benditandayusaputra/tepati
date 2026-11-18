package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type Filter struct {
	PartnershipID *uuid.UUID
	Status        string
	List          kernel.ListFilter
}

type CountQuery struct {
	OrgID         uuid.UUID
	PartnershipID *uuid.UUID
	Status        string
	Text          string
	FromDate      *time.Time
	ToDate        *time.Time
	After         *kernel.Cursor
}

func (s *Service) List(ctx context.Context, actor Actor, filter Filter) (kernel.Page[CountRecord], uuid.UUID, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return kernel.Page[CountRecord]{}, uuid.Nil, err
	}
	counts, err := repo.Counts(ctx, CountQuery{
		OrgID: own.ID, PartnershipID: filter.PartnershipID, Status: filter.Status, Text: filter.List.Text,
		FromDate: filter.List.From, ToDate: filter.List.To, After: filter.List.After,
	})
	if err != nil {
		return kernel.Page[CountRecord]{}, uuid.Nil, err
	}
	return kernel.PageOf(counts, cursorOf), own.ID, nil
}

func cursorOf(count CountRecord) kernel.Cursor {
	return kernel.Cursor{At: count.OccurredAt, ID: count.ID}
}
