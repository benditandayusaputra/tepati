package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
)

const (
	DeadlineRespond    = "DISPUTE_RESPOND"
	DeadlineEscalation = "DISPUTE_ESCALATION"

	SideStore     = "STORE"
	SideConsignor = "CONSIGNOR"

	maxEvidence = 5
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
	DisputePartnership(ctx context.Context, disputeID uuid.UUID) (uuid.UUID, error)
	LockPartnership(ctx context.Context, partnershipID uuid.UUID) (Parties, error)
	NextNumber(ctx context.Context, at time.Time) (string, error)
	Insert(ctx context.Context, dispute Record) error
	Lock(ctx context.Context, disputeID uuid.UUID) (Record, error)
	Update(ctx context.Context, dispute Record) error
	AppendRound(ctx context.Context, round Round) error
	ActiveByReason(ctx context.Context, partnershipID uuid.UUID, reason string) ([]uuid.UUID, error)
	InsertCorrection(ctx context.Context, correction CorrectionRecord) error
	SealResolution(ctx context.Context, dispute Record) (uuid.UUID, error)
	IsOwnEvidence(ctx context.Context, fileIDs []uuid.UUID, userID uuid.UUID) (bool, error)
	ScheduleDeadline(ctx context.Context, kind string, disputeID uuid.UUID, due time.Time) error
	CancelDeadlines(ctx context.Context, disputeID uuid.UUID, at time.Time) error
	Notify(ctx context.Context, orgID uuid.UUID, notice Notice) error
	Reader
}

type Reader interface {
	Get(ctx context.Context, disputeID, orgID uuid.UUID) (Record, error)
	Rounds(ctx context.Context, disputeID uuid.UUID) ([]Round, error)
	CorrectionOf(ctx context.Context, disputeID uuid.UUID) (*CorrectionRecord, error)
	List(ctx context.Context, orgID uuid.UUID, filter Filter) ([]Record, error)
}

type Subject interface {
	Describe(ctx context.Context, claim Claim) (Description, error)
	Assess(ctx context.Context, claim Claim) (bool, error)
	Apply(ctx context.Context, outcome Outcome) (map[string]any, error)
	Release(ctx context.Context, outcome Outcome) error
}

type Claim struct {
	SubjectID    uuid.UUID
	Reason       string
	ClaimantSide string
	Proposal     map[string]int64
}

type Outcome struct {
	DisputeID    uuid.UUID
	Number       string
	SubjectID    uuid.UUID
	Reason       string
	ClaimantSide string
	Proposal     map[string]int64
	At           time.Time
}

type Description struct {
	Number  string
	Link    string
	Measure string
	Lines   []DescribedLine
}

type DescribedLine struct {
	Key      string
	Label    string
	Recorded int64
}

type Actor struct {
	UserID         uuid.UUID
	IsVerified     bool
	HasFreshStepUp bool
}

type Organization struct {
	ID   uuid.UUID
	Name string
}

type Parties struct {
	PartnershipID uuid.UUID
	StoreID       uuid.UUID
	ConsignorID   uuid.UUID
	StoreName     string
	ConsignorName string
	StoreZone     *time.Location
}

func (p Parties) OrgOf(side string) uuid.UUID {
	if side == SideStore {
		return p.StoreID
	}
	return p.ConsignorID
}

func (p Parties) NameOf(side string) string {
	if side == SideStore {
		return p.StoreName
	}
	return p.ConsignorName
}

func (p Parties) SideOf(orgID uuid.UUID) (string, bool) {
	switch orgID {
	case p.StoreID:
		return SideStore, true
	case p.ConsignorID:
		return SideConsignor, true
	default:
		return "", false
	}
}

type Record struct {
	ID             uuid.UUID
	Number         string
	SubjectType    string
	SubjectID      uuid.UUID
	SubjectNumber  string
	Parties        Parties
	ClaimantSide   string
	RespondentSide string
	Reason         string
	Note           string
	Proposal       map[string]int64
	ProposedBySide string
	State          domain.State
	RespondBy      *time.Time
	EscalatedAt    *time.Time
	OpenedBy       uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ResolvedAt     *time.Time
	SealID         *uuid.UUID
	SealCode       string
}

func (r Record) SideOf(role domain.Role) string {
	if role == domain.RoleClaimant {
		return r.ClaimantSide
	}
	return r.RespondentSide
}

func (r Record) RoleOf(side string) domain.Role {
	if side == r.ClaimantSide {
		return domain.RoleClaimant
	}
	return domain.RoleRespondent
}

type Round struct {
	ID              uuid.UUID
	DisputeID       uuid.UUID
	Seq             int
	Side            string
	Action          domain.Action
	Proposal        map[string]int64
	Note            string
	EvidenceFileIDs []uuid.UUID
	ByUser          *uuid.UUID
	At              time.Time
}

type CorrectionRecord struct {
	ID            uuid.UUID
	Number        string
	DisputeID     uuid.UUID
	PartnershipID uuid.UUID
	StoreID       uuid.UUID
	Content       map[string]any
	SealCode      string
	At            time.Time
}

type Filter struct {
	PartnershipID *uuid.UUID
	SubjectID     *uuid.UUID
}

type Notice struct {
	Type  string
	Title string
	Link  string
	At    time.Time
}
