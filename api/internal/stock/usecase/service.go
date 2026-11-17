package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/stock/domain"
)

type Clock interface {
	Now() time.Time
}

type Repository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	IsParty(ctx context.Context, partnershipID, orgID uuid.UUID) (bool, error)
	Batches(ctx context.Context, partnershipID, orgID uuid.UUID) ([]Batch, error)
	Combined(ctx context.Context, orgID uuid.UUID) ([]Holding, error)
	Card(ctx context.Context, request CardRequest) ([]Movement, error)
}

type Organization struct {
	ID   uuid.UUID
	Type string
	Zone *time.Location
}

type Batch struct {
	ID            uuid.UUID
	ProductID     uuid.UUID
	ProductName   string
	SKU           string
	Unit          string
	ShelfLifeDays *int
	ExpiresOn     *time.Time
	StockedAt     time.Time
	DropID        uuid.UUID
	DropNumber    string
	Remaining     int
	Status        string
	AgeDays       int
}

type Holding struct {
	ProductID     uuid.UUID
	ProductName   string
	Unit          string
	PartnershipID uuid.UUID
	PartnerName   string
	Units         int
}

type CardRequest struct {
	OrgID         uuid.UUID
	PartnershipID uuid.UUID
	ProductID     uuid.UUID
}

type Movement struct {
	Type         string
	Qty          int
	OccurredAt   time.Time
	SourceType   string
	SourceID     uuid.UUID
	SourceNumber string
}

type Actor struct {
	UserID uuid.UUID
}

type Service struct {
	Repository Repository
	Clock      Clock
}

func (s *Service) PartnershipStock(ctx context.Context, actor Actor, partnershipID uuid.UUID) ([]Batch, error) {
	own, err := s.partyOf(ctx, actor, partnershipID)
	if err != nil {
		return nil, err
	}
	batches, err := s.Repository.Batches(ctx, partnershipID, own.ID)
	if err != nil {
		return nil, err
	}
	local := s.Clock.Now().In(own.Zone)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	held := make([]Batch, 0, len(batches))
	for _, batch := range batches {
		if batch.Remaining <= 0 {
			continue
		}
		batch.Status = domain.BatchStatus(batch.ExpiresOn, batch.ShelfLifeDays, today)
		batch.AgeDays = domain.AgeDays(batch.StockedAt.In(own.Zone), today)
		held = append(held, batch)
	}
	return held, nil
}

func (s *Service) Combined(ctx context.Context, actor Actor) ([]Holding, error) {
	own, err := s.Repository.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	return s.Repository.Combined(ctx, own.ID)
}

func (s *Service) Card(ctx context.Context, actor Actor, partnershipID, productID uuid.UUID) ([]Movement, error) {
	own, err := s.partyOf(ctx, actor, partnershipID)
	if err != nil {
		return nil, err
	}
	return s.Repository.Card(ctx, CardRequest{OrgID: own.ID, PartnershipID: partnershipID, ProductID: productID})
}

func (s *Service) partyOf(ctx context.Context, actor Actor, partnershipID uuid.UUID) (Organization, error) {
	own, err := s.Repository.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Organization{}, err
	}
	isParty, err := s.Repository.IsParty(ctx, partnershipID, own.ID)
	if err != nil {
		return Organization{}, err
	}
	if !isParty {
		return Organization{}, kernel.ErrNotFound
	}
	return own, nil
}
