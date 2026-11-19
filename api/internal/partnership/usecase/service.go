package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	proposaldomain "github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
)

const partnerLink = "/app/mitra/"

type Clock interface {
	Now() time.Time
}

type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, repo Repository) error) error
	Reader() Repository
}

type Repository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	Partnerships(ctx context.Context, orgID uuid.UUID) ([]Record, error)
	Lock(ctx context.Context, id, orgID uuid.UUID) (Locked, error)
	AgreementVersions(ctx context.Context, partnershipID uuid.UUID) ([]AgreementVersion, error)
	Documents(ctx context.Context, partnershipID uuid.UUID) ([]DocumentRef, error)
	SetShowOnPublic(ctx context.Context, partnershipID uuid.UUID, isShown bool) error
	RequestEnding(ctx context.Context, change EndingChange) error
	WithdrawEnding(ctx context.Context, partnershipID uuid.UUID) error
	Notify(ctx context.Context, orgID uuid.UUID, notice Notice) error
}

type Organization struct {
	ID   uuid.UUID
	Type string
	Name string
}

type Record struct {
	ID            uuid.UUID
	Status        string
	StartedAt     time.Time
	IsShown       bool
	EndingOn      *time.Time
	ConsignorID   uuid.UUID
	StoreID       uuid.UUID
	ConsignorName string
	StoreName     string
	ConsignorLogo *uuid.UUID
	StoreLogo     *uuid.UUID
	StoreZone     *time.Location
	Balances      domain.Balances
}

func (r Record) PartnerName(orgID uuid.UUID) string {
	if orgID == r.ConsignorID {
		return r.StoreName
	}
	return r.ConsignorName
}

func (r Record) PartnerImage(orgID uuid.UUID) *uuid.UUID {
	if orgID == r.ConsignorID {
		return r.StoreLogo
	}
	return r.ConsignorLogo
}

type Locked struct {
	ID          uuid.UUID
	Status      string
	ConsignorID uuid.UUID
	StoreID     uuid.UUID
	RequestedBy *uuid.UUID
	StoreZone   *time.Location
}

type AgreementLine struct {
	ProductID      uuid.UUID
	IsDiscontinued bool
	Item           proposaldomain.Item
}

type AgreementVersion struct {
	ID             uuid.UUID
	Version        int
	Status         string
	CreatedAt      time.Time
	Terms          proposaldomain.Terms
	DocumentID     *uuid.UUID
	DocumentNumber string
	Lines          []AgreementLine
}

type DocumentRef struct {
	ID          uuid.UUID
	Number      string
	Kind        string
	Status      string
	EffectiveAt *time.Time
	CreatedAt   time.Time
}

type EndingChange struct {
	PartnershipID uuid.UUID
	RequestedBy   uuid.UUID
	At            time.Time
	Request       domain.EndingRequest
}

type Notice struct {
	Type  string
	Title string
	Link  string
	At    time.Time
}

type Actor struct {
	UserID uuid.UUID
}

type Service struct {
	Store Store
	Clock Clock
}

type Summary struct {
	Record
	MyOrgID uuid.UUID
}

func (s *Service) List(ctx context.Context, actor Actor) ([]Summary, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	records, err := repo.Partnerships(ctx, own.ID)
	if err != nil {
		return nil, err
	}
	summaries := make([]Summary, 0, len(records))
	for _, record := range records {
		summaries = append(summaries, Summary{Record: record, MyOrgID: own.ID})
	}
	return summaries, nil
}

type Detail struct {
	Summary
	MyType     string
	Agreements []AgreementVersion
	Documents  []DocumentRef
	Blockers   []domain.Blocker
}

func (s *Service) Get(ctx context.Context, actor Actor, partnershipID uuid.UUID) (Detail, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Detail{}, err
	}
	record, err := findRecord(ctx, repo, own.ID, partnershipID)
	if err != nil {
		return Detail{}, err
	}
	agreements, err := repo.AgreementVersions(ctx, partnershipID)
	if err != nil {
		return Detail{}, err
	}
	documents, err := repo.Documents(ctx, partnershipID)
	if err != nil {
		return Detail{}, err
	}
	return Detail{
		Summary: Summary{Record: record, MyOrgID: own.ID}, MyType: own.Type, Agreements: agreements, Documents: documents,
		Blockers: domain.BlockersOf(record.Balances),
	}, nil
}

func findRecord(ctx context.Context, repo Repository, orgID, partnershipID uuid.UUID) (Record, error) {
	records, err := repo.Partnerships(ctx, orgID)
	if err != nil {
		return Record{}, err
	}
	for _, record := range records {
		if record.ID == partnershipID {
			return record, nil
		}
	}
	return Record{}, kernel.ErrNotFound
}

func (s *Service) ShowOnPublic(ctx context.Context, actor Actor, partnershipID uuid.UUID) error {
	return s.setShown(ctx, actor, visibilityChange{partnershipID: partnershipID, isShown: true})
}

func (s *Service) HideFromPublic(ctx context.Context, actor Actor, partnershipID uuid.UUID) error {
	return s.setShown(ctx, actor, visibilityChange{partnershipID: partnershipID})
}

type visibilityChange struct {
	partnershipID uuid.UUID
	isShown       bool
}

func (s *Service) setShown(ctx context.Context, actor Actor, change visibilityChange) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		own, err := repo.OwnedOrganization(ctx, actor.UserID)
		if err != nil {
			return err
		}
		locked, err := repo.Lock(ctx, change.partnershipID, own.ID)
		if err != nil {
			return err
		}
		if own.ID != locked.StoreID {
			return kernel.ErrForbidden
		}
		return repo.SetShowOnPublic(ctx, change.partnershipID, change.isShown)
	})
}
