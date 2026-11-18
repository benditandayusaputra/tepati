package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type Filter struct {
	PartnershipID *uuid.UUID
	SubjectID     *uuid.UUID
	Group         string
	List          kernel.ListFilter
}

type DisputeQuery struct {
	OrgID         uuid.UUID
	PartnershipID *uuid.UUID
	SubjectID     *uuid.UUID
	Statuses      []string
	Text          string
	FromDate      *time.Time
	ToDate        *time.Time
	After         *kernel.Cursor
}

func (s *Service) List(ctx context.Context, actor Actor, filter Filter) (kernel.Page[Record], uuid.UUID, error) {
	statuses, isKnown := domain.StatusesOf(filter.Group)
	if !isKnown {
		return kernel.Page[Record]{}, uuid.Nil, kernel.Invalid("status", "OPTION_UNKNOWN")
	}
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return kernel.Page[Record]{}, uuid.Nil, err
	}
	records, err := repo.List(ctx, DisputeQuery{
		OrgID: own.ID, PartnershipID: filter.PartnershipID, SubjectID: filter.SubjectID, Statuses: statuses,
		Text: filter.List.Text, FromDate: filter.List.From, ToDate: filter.List.To, After: filter.List.After,
	})
	if err != nil {
		return kernel.Page[Record]{}, uuid.Nil, err
	}
	return kernel.PageOf(records, cursorOf), own.ID, nil
}

func cursorOf(record Record) kernel.Cursor {
	return kernel.Cursor{At: record.CreatedAt, ID: record.ID}
}
