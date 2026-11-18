package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, repo Repository) error) error
	Reader() Repository
}

type Repository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	Organization(ctx context.Context, orgID uuid.UUID) (Organization, error)
	Identity(ctx context.Context, orgID uuid.UUID) (Identity, error)
	CountNewSince(ctx context.Context, orgID uuid.UUID, since time.Time) (int, error)
	HasRecentDecline(ctx context.Context, pair Pair, since time.Time) (bool, error)
	HasOpenPartnership(ctx context.Context, pair Pair) (bool, error)
	ActivePartnership(ctx context.Context, pair Pair) (PartnershipRef, error)
	Products(ctx context.Context, consignorID uuid.UUID, ids []uuid.UUID) ([]ProductRef, error)
	NextNumber(ctx context.Context, at time.Time) (string, error)
	ProposalWriter
	ProposalReader
	AgreementWriter
	Effects
}

type ProposalWriter interface {
	InsertProposal(ctx context.Context, proposal ProposalRecord) error
	InsertRevision(ctx context.Context, revision RevisionRecord) error
	LockProposal(ctx context.Context, id uuid.UUID) (ProposalRecord, error)
	UpdateTurn(ctx context.Context, proposal ProposalRecord) error
	Decide(ctx context.Context, decision Decision) error
}

type ProposalReader interface {
	Proposal(ctx context.Context, id, orgID uuid.UUID) (ProposalRecord, error)
	Revisions(ctx context.Context, proposalID uuid.UUID) ([]RevisionRecord, error)
	ProposalsOf(ctx context.Context, orgID uuid.UUID) ([]ProposalRecord, error)
}

type AgreementWriter interface {
	ActiveTerms(ctx context.Context, partnershipID uuid.UUID) (domain.Terms, error)
	OpenPartnership(ctx context.Context, opening PartnershipOpening) error
	ActivateAgreement(ctx context.Context, version AgreementVersion) error
}

type Effects interface {
	ScheduleExpiry(ctx context.Context, proposalID uuid.UUID, at time.Time) error
	CancelExpiry(ctx context.Context, proposalID uuid.UUID, at time.Time) error
	Notify(ctx context.Context, orgID uuid.UUID, notice Notice) error
}

type Documents interface {
	Offer(ctx context.Context, offer AgreementOffer) (uuid.UUID, error)
	Accept(ctx context.Context, actor Actor, documentID uuid.UUID) error
	Void(ctx context.Context, documentID uuid.UUID) error
}

type Actor struct {
	UserID         uuid.UUID
	IsVerified     bool
	HasFreshStepUp bool
	StepUpMethod   string
	IP             string
	UserAgent      string
}

type Organization struct {
	ID       uuid.UUID
	Type     string
	Name     string
	Timezone *time.Location
}

type Identity struct {
	OrgName   string
	Address   string
	OwnerName string
	Email     string
	WhatsApp  string
}

type Pair struct {
	ConsignorID uuid.UUID
	StoreID     uuid.UUID
	InitiatorID uuid.UUID
}

type PartnershipRef struct {
	ID          uuid.UUID
	AgreementID uuid.UUID
	Version     int
}

type ProductRef struct {
	ID            uuid.UUID
	Name          string
	SKU           string
	Unit          string
	ShelfLifeDays *int
}

type ProposalRecord struct {
	ID             uuid.UUID
	Number         string
	Kind           string
	ConsignorID    uuid.UUID
	StoreID        uuid.UUID
	FromOrgID      uuid.UUID
	InitiatorOrgID uuid.UUID
	AwaitingOrgID  uuid.UUID
	PartnershipID  *uuid.UUID
	LedgerID       uuid.UUID
	Status         string
	RevisionNo     int
	ExpiresAt      time.Time
	DecisionReason string
	DecidedAt      *time.Time
	ConsignorName  string
	StoreName      string
	UpdatedAt      time.Time
}

func (p ProposalRecord) turn() domain.Turn {
	return domain.Turn{Status: p.Status, AwaitingOrgKey: p.AwaitingOrgID.String(), AuthorOrgKey: p.FromOrgID.String()}
}

func (p ProposalRecord) otherParty(orgID uuid.UUID) uuid.UUID {
	if orgID == p.ConsignorID {
		return p.StoreID
	}
	return p.ConsignorID
}

func (p ProposalRecord) nameOf(orgID uuid.UUID) string {
	if orgID == p.ConsignorID {
		return p.ConsignorName
	}
	return p.StoreName
}

type ItemRecord struct {
	ProductID uuid.UUID
	Item      domain.Item
}

type RevisionRecord struct {
	ID              uuid.UUID
	ProposalID      uuid.UUID
	No              int
	AuthorOrgID     uuid.UUID
	AuthorUserID    uuid.UUID
	Terms           domain.Terms
	Message         string
	AuthorIdentity  Identity
	TargetIdentity  Identity
	OfferDocumentID uuid.UUID
	CreatedAt       time.Time
	Items           []ItemRecord
}

func (r RevisionRecord) domainItems() []domain.Item {
	items := make([]domain.Item, 0, len(r.Items))
	for _, item := range r.Items {
		items = append(items, item.Item)
	}
	return items
}

type Decision struct {
	ProposalID    uuid.UUID
	Status        string
	Reason        string
	At            time.Time
	PartnershipID *uuid.UUID
}

type PartnershipOpening struct {
	ID          uuid.UUID
	ConsignorID uuid.UUID
	StoreID     uuid.UUID
	DocumentID  uuid.UUID
	At          time.Time
}

type AgreementVersion struct {
	ID               uuid.UUID
	PartnershipID    uuid.UUID
	Version          int
	PreviousID       *uuid.UUID
	SourceDocumentID uuid.UUID
	Terms            domain.Terms
	Items            []ItemRecord
	At               time.Time
}

type Notice struct {
	Type  string
	Title string
	Link  string
	At    time.Time
}

type AgreementOffer struct {
	Actor         Actor
	OffererOrgID  uuid.UUID
	AcceptorOrgID uuid.UUID
	Kind          string
	LedgerID      uuid.UUID
	Text          domain.AgreementText
}
