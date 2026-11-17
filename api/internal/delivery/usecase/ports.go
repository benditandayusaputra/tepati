package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	scheduledomain "github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
)

const (
	DeadlineAnswer         = "PLAN_ANSWER"
	DeadlineProposal       = "PLAN_PROPOSAL"
	DeadlineStanding       = "PLAN_STANDING"
	DeadlineFailedCharge   = "FAILED_DELIVERY_CHARGE"
	DeadlineChargeFallback = "SETTLEMENT_CHARGE_FALLBACK"
	SubjectPlan            = "DELIVERY_PLAN"
	SubjectFailed          = "FAILED_DELIVERY"
	SubjectCharges         = "PARTNERSHIP_CHARGES"

	SideStore     = "STORE"
	SideConsignor = "CONSIGNOR"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type StoreCalendar interface {
	StoreDays(ctx context.Context, storeID uuid.UUID, from time.Time) ([]scheduledomain.CalendarDay, error)
}

type DisputeOpener interface {
	Open(ctx context.Context, request DisputeRequest) (uuid.UUID, error)
}

type DisputeRequest struct {
	SubjectID       uuid.UUID
	SubjectNumber   string
	PartnershipID   uuid.UUID
	Reason          string
	Note            string
	EvidenceFileIDs []uuid.UUID
	OpenedBy        uuid.UUID
}

type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, repo Repository) error) error
	Reader() Repository
}

type Repository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	LockPartnership(ctx context.Context, partnershipID uuid.UUID) (Partnership, error)
	NextNumber(ctx context.Context, partnership Partnership, at time.Time) (string, error)
	InsertPlan(ctx context.Context, plan Plan) error
	PlanPartnership(ctx context.Context, planID uuid.UUID) (uuid.UUID, error)
	LockPlan(ctx context.Context, planID uuid.UUID) (Plan, error)
	UpdatePlan(ctx context.Context, plan Plan, at time.Time) error
	PlansDuring(ctx context.Context, storeID uuid.UUID, window domain.Window) ([]uuid.UUID, error)
	PlanForArrival(ctx context.Context, partnershipID uuid.UUID, day domain.Window) (*uuid.UUID, error)
	HasArrivalIn(ctx context.Context, partnershipID uuid.UUID, window domain.Window) (bool, error)
	StandingPartnerships(ctx context.Context, zone string) ([]uuid.UUID, error)
	ActiveConsignors(ctx context.Context, storeID uuid.UUID) ([]uuid.UUID, error)
	Effects
	FailedRepository
	Reader
}

type Effects interface {
	Seal(ctx context.Context, entry SealEntry) (uuid.UUID, error)
	ScheduleDeadline(ctx context.Context, deadline Deadline) error
	CancelDeadlines(ctx context.Context, subjectType string, subjectID uuid.UUID, at time.Time) error
	Notify(ctx context.Context, orgID uuid.UUID, notice Notice) error
}

type FailedRepository interface {
	IsCameraEvidence(ctx context.Context, fileID, userID uuid.UUID) (bool, error)
	ClosureAt(ctx context.Context, partnership Partnership, at time.Time) (*domain.ClosureState, error)
	InTransitSince(ctx context.Context, partnershipID uuid.UUID) (*time.Time, error)
	ChargedInMonth(ctx context.Context, partnershipID uuid.UUID, month domain.Window) (int, error)
	InsertFailed(ctx context.Context, failed FailedRecord) error
	FailedPartnership(ctx context.Context, failedID uuid.UUID) (uuid.UUID, error)
	LockFailed(ctx context.Context, failedID uuid.UUID) (FailedRecord, error)
	UpdateFailedStatus(ctx context.Context, failedID uuid.UUID, status string) error
	InsertCharge(ctx context.Context, charge Charge) error
}

type Reader interface {
	Failed(ctx context.Context, failedID, orgID uuid.UUID) (FailedView, error)
	Plan(ctx context.Context, planID, orgID uuid.UUID) (Plan, error)
	Plans(ctx context.Context, orgID uuid.UUID, window domain.Window) ([]Plan, error)
}

type Actor struct {
	UserID uuid.UUID
}

type Organization struct {
	ID   uuid.UUID
	Type string
	Name string
}

type Standing struct {
	Weekdays    []int
	StartMinute *int
	EndMinute   *int
}

type Partnership struct {
	ID            uuid.UUID
	Status        string
	ConsignorID   uuid.UUID
	StoreID       uuid.UUID
	ConsignorName string
	StoreName     string
	Zone          *time.Location
	Cutoff        domain.Cutoff
	FailedFee     int64
	Standing      Standing
	StoreLocation *kernel.Point
}

func (p Partnership) SideOf(orgID uuid.UUID) (string, bool) {
	switch orgID {
	case p.StoreID:
		return SideStore, true
	case p.ConsignorID:
		return SideConsignor, true
	default:
		return "", false
	}
}

type Plan struct {
	ID            uuid.UUID
	Number        string
	PartnershipID uuid.UUID
	ConsignorID   uuid.UUID
	StoreID       uuid.UUID
	ConsignorName string
	StoreName     string
	Zone          *time.Location
	Source        string
	Status        string
	Window        domain.Window
	Proposed      *domain.Window
	ExpectedItems string
	Note          string
	AnswerBy      *time.Time
	DeclineReason string
	CancelReason  string
	IsShortNotice bool
	IsLate        bool
	ClosureID     *uuid.UUID
	DropID        *uuid.UUID
	CreatedBy     *uuid.UUID
	CreatedAt     time.Time
}

type FailedRecord struct {
	ID             uuid.UUID
	PlanID         *uuid.UUID
	PartnershipID  uuid.UUID
	Reason         string
	PhotoFileID    uuid.UUID
	DistanceBucket string
	Status         string
	Fee            int64
	RecordedBy     uuid.UUID
	RecordedAt     time.Time
	SealID         uuid.UUID
}

type FailedView struct {
	FailedRecord
	StoreID       uuid.UUID
	ConsignorID   uuid.UUID
	StoreName     string
	ConsignorName string
	Zone          *time.Location
	MySide        string
	CanObject     bool
}

type Charge struct {
	ID            uuid.UUID
	PartnershipID uuid.UUID
	SourceID      uuid.UUID
	Amount        int64
	At            time.Time
}

type SealEntry struct {
	PartnershipID uuid.UUID
	EventType     string
	EntityType    string
	EntityID      uuid.UUID
	EntityNumber  string
	Content       map[string]any
	ActorUserID   *uuid.UUID
	At            time.Time
}

type Deadline struct {
	Kind        string
	SubjectType string
	SubjectID   uuid.UUID
	DueAt       time.Time
}

type Notice struct {
	Type     string
	Title    string
	Link     string
	IsUrgent bool
	At       time.Time
}
