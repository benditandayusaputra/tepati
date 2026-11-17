package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	scheduledomain "github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
)

const (
	DeadlineDeemed  = "DROP_DEEMED_CONFIRM"
	DeadlineTransit = "WAYBILL_TRANSIT_CANCEL"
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

type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, repo Repository) error) error
	Reader() Repository
}

type Repository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	LockPartnership(ctx context.Context, partnershipID, orgID uuid.UUID) (Partnership, error)
	AgreementTerms(ctx context.Context, agreementID uuid.UUID) ([]Term, error)
	LastCountAt(ctx context.Context, partnershipID uuid.UUID) (*time.Time, error)
	DropByIdempotency(ctx context.Context, recorderOrgID uuid.UUID, key string) (*uuid.UUID, error)
	Files(ctx context.Context, ids []uuid.UUID) ([]FileRef, error)
	NextDropNumber(ctx context.Context, partnership Partnership, at time.Time) (string, error)
	Writer
	Reader
}

type Writer interface {
	InsertDrop(ctx context.Context, drop DropRecord) error
	InsertItem(ctx context.Context, item ItemRecord) error
	StockIn(ctx context.Context, movement Movement) error
	AppendEvent(ctx context.Context, event Event) error
	AddEvidence(ctx context.Context, evidence Evidence) error
	LockDrop(ctx context.Context, dropID uuid.UUID) (DropRecord, error)
	DropOwners(ctx context.Context, dropID uuid.UUID) (partnershipID, storeID uuid.UUID, err error)
	UpdateStatus(ctx context.Context, change StatusChange) error
	MarkArrived(ctx context.Context, arrival Arrival) error
	SetReceived(ctx context.Context, receipt ItemRecord) error
	HasStockMovedOut(ctx context.Context, dropID uuid.UUID) (bool, error)
	ScheduleDeadline(ctx context.Context, kind string, dropID uuid.UUID, due time.Time) error
	CancelDeadlines(ctx context.Context, dropID uuid.UUID, at time.Time) error
	Notify(ctx context.Context, orgID uuid.UUID, notice Notice) error
}

type Reader interface {
	Drop(ctx context.Context, dropID, orgID uuid.UUID) (DropRecord, error)
	Items(ctx context.Context, dropID uuid.UUID) ([]ItemRecord, error)
	Events(ctx context.Context, dropID uuid.UUID) ([]EventView, error)
	EvidenceOf(ctx context.Context, dropID uuid.UUID) ([]Evidence, error)
	Drops(ctx context.Context, orgID uuid.UUID, filter Filter) ([]DropRecord, error)
}

type Organization struct {
	ID   uuid.UUID
	Type string
	Name string
}

type Point struct {
	Latitude  float64
	Longitude float64
}

type Partnership struct {
	ID               uuid.UUID
	Status           string
	ConsignorID      uuid.UUID
	StoreID          uuid.UUID
	ConsignorName    string
	StoreName        string
	StoreZone        *time.Location
	StoreLocation    *Point
	AgreementID      uuid.UUID
	AgreementVersion int
}

type Term struct {
	AgreementItemID uuid.UUID
	ProductID       uuid.UUID
	ProductName     string
	ShelfLifeDays   *int
	PricingModel    string
	RetailPrice     int64
	DepositPrice    *int64
	CommissionBPS   *int
	IsDiscontinued  bool
}

type FileRef struct {
	ID          uuid.UUID
	Source      string
	OwnerUserID uuid.UUID
	Purpose     string
}

type DropRecord struct {
	ID              uuid.UUID
	Number          string
	PartnershipID   uuid.UUID
	AgreementID     uuid.UUID
	StoreID         uuid.UUID
	ConsignorID     uuid.UUID
	ConsignorName   string
	StoreName       string
	StoreZone       *time.Location
	RecorderSide    string
	RecorderOrgID   uuid.UUID
	Status          string
	DeliveryMethod  string
	Courier         Courier
	DispatchedAt    *time.Time
	ArrivedAt       *time.Time
	ArrivalMethod   string
	DistanceBucket  string
	OccurredAt      time.Time
	ReceivedAt      time.Time
	RecordedBy      uuid.UUID
	ConfirmedAt     *time.Time
	ConfirmedByName string
	ConfirmMethod   string
	IdempotencyKey  string
	QtyDeclared     int
}

type Courier struct {
	Name    string
	Service string
	Ref     string
}

type ItemRecord struct {
	ID          uuid.UUID
	DropID      uuid.UUID
	ProductID   uuid.UUID
	ProductName string
	SKU         string
	Unit        string
	ExpiresOn   *time.Time
	QtyDeclared int
	QtyReceived *int
	Condition   string
	Term        Term
	StockedAt   *time.Time
}

type Movement struct {
	PartnershipID uuid.UUID
	ProductID     uuid.UUID
	DropItemID    uuid.UUID
	Qty           int
	At            time.Time
	DropID        uuid.UUID
	DropNumber    string
}

type Event struct {
	DropID        uuid.UUID
	DropNumber    string
	PartnershipID uuid.UUID
	Kind          string
	At            time.Time
	ByUser        *uuid.UUID
	ByOrg         uuid.UUID
	Payload       map[string]any
}

type EventView struct {
	Kind     string
	At       time.Time
	Payload  map[string]any
	SealCode string
}

type Evidence struct {
	DropID         uuid.UUID
	Stage          string
	FileID         uuid.UUID
	At             time.Time
	DistanceBucket string
	ByUser         uuid.UUID
}

type StatusChange struct {
	DropID        uuid.UUID
	Status        string
	ConfirmedBy   *uuid.UUID
	ConfirmMethod string
	CancelReason  string
	At            time.Time
}

type Arrival struct {
	DropID         uuid.UUID
	At             time.Time
	Method         string
	DistanceBucket string
}

type ArrivalRecorder interface {
	RecordArrival(ctx context.Context, arrival Arrived) error
}

type Arrived struct {
	PartnershipID uuid.UUID
	DropID        uuid.UUID
	At            time.Time
}

type InPersonVerifier interface {
	ApproverOf(ctx context.Context, check InPersonCheck) (*uuid.UUID, error)
}

type InPersonCheck struct {
	OrgID      uuid.UUID
	Payload    map[string]any
	Code       string
	RecordedAt time.Time
}

type DisputeOpener interface {
	Open(ctx context.Context, request DisputeRequest) (uuid.UUID, error)
}

type DisputeRequest struct {
	SubjectID       uuid.UUID
	SubjectNumber   string
	PartnershipID   uuid.UUID
	ClaimantSide    string
	Reason          string
	Note            string
	Proposal        map[string]int64
	IsBounded       bool
	EvidenceFileIDs []uuid.UUID
	OpenedBy        uuid.UUID
}

type Filter struct {
	PartnershipID *uuid.UUID
	Status        string
}

type Notice struct {
	Type    string
	Urgency string
	Title   string
	Link    string
	At      time.Time
}

type Actor struct {
	UserID uuid.UUID
}
