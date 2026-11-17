package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
)

const DeadlineDeemed = "COUNT_DEEMED_CONFIRM"

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type SettlementIssuer interface {
	IssueOnCount(ctx context.Context, partnershipID uuid.UUID, at time.Time) error
	FollowUp(ctx context.Context, partnershipID uuid.UUID, allocationIDs []uuid.UUID) error
	Rebuild(ctx context.Context, settlementID uuid.UUID) error
}

type DisputeOpener interface {
	Open(ctx context.Context, request DisputeRequest) (uuid.UUID, error)
	SupersedeRemaining(ctx context.Context, partnershipID uuid.UUID) error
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

type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, repo Repository) error) error
	Reader() Repository
}

type Repository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	LockPartnership(ctx context.Context, partnershipID, orgID uuid.UUID) (Partnership, error)
	PendingWaybills(ctx context.Context, partnershipID uuid.UUID) (int, error)
	LockBatches(ctx context.Context, partnershipID uuid.UUID) ([]Batch, error)
	Batches(ctx context.Context, partnershipID uuid.UUID) ([]Batch, error)
	StoreFaultClosures(ctx context.Context, partnershipID uuid.UUID) (map[uuid.UUID]string, error)
	LastDocumentAt(ctx context.Context, partnershipID uuid.UUID) (*time.Time, error)
	CountByIdempotency(ctx context.Context, recorderOrgID uuid.UUID, key string) (*uuid.UUID, error)
	NextCountNumber(ctx context.Context, partnership Partnership, at time.Time) (string, error)
	InsertCount(ctx context.Context, count CountRecord) error
	InsertLine(ctx context.Context, line LineRecord) error
	RecordSale(ctx context.Context, sale SaleRecord) error
	RecordReturn(ctx context.Context, returned ReturnRecord) error
	CountOwners(ctx context.Context, countID uuid.UUID) (partnershipID, storeID uuid.UUID, err error)
	LockCount(ctx context.Context, countID uuid.UUID) (CountRecord, error)
	UpdateStatus(ctx context.Context, change StatusChange) error
	HoldAllocations(ctx context.Context, countID, disputeID uuid.UUID) ([]uuid.UUID, error)
	CorrectionWriter
	ScheduleDeemed(ctx context.Context, countID uuid.UUID, due time.Time) error
	CancelDeadlines(ctx context.Context, countID uuid.UUID, at time.Time) error
	Notify(ctx context.Context, orgID uuid.UUID, notice Notice) error
	Count(ctx context.Context, countID, orgID uuid.UUID) (CountRecord, error)
	Lines(ctx context.Context, countID uuid.UUID) ([]LineView, error)
	SettlementOf(ctx context.Context, countID uuid.UUID) (*SettlementRef, error)
	Counts(ctx context.Context, orgID uuid.UUID, partnershipID *uuid.UUID) ([]CountRecord, error)
}

type CorrectionWriter interface {
	LineReturns(ctx context.Context, lineID uuid.UUID) ([]Portion, error)
	LineSales(ctx context.Context, lineID uuid.UUID) ([]Portion, error)
	InsertCorrection(ctx context.Context, correction CorrectionSale) (uuid.UUID, error)
	InsertReturnCorrection(ctx context.Context, correction ReturnCorrection) error
	MoveCorrectionStock(ctx context.Context, move CorrectionMove) error
	ReleaseHeld(ctx context.Context, disputeID uuid.UUID) ([]uuid.UUID, error)
}

type Portion struct {
	BatchID   uuid.UUID
	ProductID uuid.UUID
	Qty       int
	Terms     domain.Terms
}

type CorrectionSale struct {
	PartnershipID uuid.UUID
	LineID        uuid.UUID
	BatchID       uuid.UUID
	DisputeID     uuid.UUID
	Qty           int
	Money         domain.Money
	StoreFault    bool
	At            time.Time
}

type ReturnCorrection struct {
	LineID    uuid.UUID
	BatchID   uuid.UUID
	DisputeID uuid.UUID
	Qty       int
	Reason    string
}

type CorrectionMove struct {
	PartnershipID uuid.UUID
	ProductID     uuid.UUID
	BatchID       uuid.UUID
	Kind          string
	Qty           int
	DisputeID     uuid.UUID
	DisputeNumber string
	At            time.Time
}

type Actor struct {
	UserID uuid.UUID
}

type Organization struct {
	ID   uuid.UUID
	Type string
	Name string
}

type Partnership struct {
	ID            uuid.UUID
	Status        string
	ConsignorID   uuid.UUID
	StoreID       uuid.UUID
	ConsignorName string
	StoreName     string
	StoreZone     *time.Location
	AgreementID   uuid.UUID
	Schedule      string
}

type Batch struct {
	ID          uuid.UUID
	ProductID   uuid.UUID
	ProductName string
	SKU         string
	Unit        string
	ExpiresOn   *time.Time
	StockedAt   time.Time
	Remaining   int
	Terms       domain.Terms
}

type CountRecord struct {
	ID             uuid.UUID
	Number         string
	PartnershipID  uuid.UUID
	AgreementID    uuid.UUID
	StoreID        uuid.UUID
	ConsignorID    uuid.UUID
	ConsignorName  string
	StoreName      string
	StoreZone      *time.Location
	RecorderSide   string
	RecorderOrgID  uuid.UUID
	Status         string
	NoteKind       string
	OccurredAt     time.Time
	ReceivedAt     time.Time
	RecordedBy     uuid.UUID
	ConfirmMethod  string
	IdempotencyKey string
	SoldQty        int
}

type LineRecord struct {
	ID        uuid.UUID
	CountID   uuid.UUID
	ProductID uuid.UUID
	Recorded  int
	Sold      int
	Line      domain.Line
}

type SaleRecord struct {
	PartnershipID uuid.UUID
	LineID        uuid.UUID
	BatchID       uuid.UUID
	ProductID     uuid.UUID
	Allocation    domain.SaleAllocation
	CountID       uuid.UUID
	CountNumber   string
	At            time.Time
}

type ReturnRecord struct {
	PartnershipID uuid.UUID
	LineID        uuid.UUID
	BatchID       uuid.UUID
	ProductID     uuid.UUID
	Qty           int
	Reason        string
	CountID       uuid.UUID
	CountNumber   string
	At            time.Time
}

type StatusChange struct {
	CountID       uuid.UUID
	Status        string
	ConfirmedBy   *uuid.UUID
	ConfirmMethod string
	At            time.Time
}

type LineView struct {
	LineID      uuid.UUID
	ProductID   uuid.UUID
	ProductName string
	SKU         string
	Unit        string
	Recorded    int
	Remaining   int
	Returned    int
	Sold        int
	Reason      string
	Money       domain.Money
}

type SettlementRef struct {
	ID                  uuid.UUID
	Number              string
	HasConfirmedPayment bool
}

type Notice struct {
	Type  string
	Title string
	Link  string
	At    time.Time
}
