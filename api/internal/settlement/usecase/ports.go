package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

const (
	DeadlinePaymentDeemed = "PAYMENT_DEEMED_CONFIRM"
	DeadlinePeriodic      = "SETTLEMENT_PERIODIC"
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
	LockPartnership(ctx context.Context, partnershipID uuid.UUID) (Partnership, error)
	PeriodicPartnerships(ctx context.Context, zone string) ([]uuid.UUID, error)
	UnsettledAllocations(ctx context.Context, partnershipID uuid.UUID, period domain.Period) ([]Allocation, error)
	CreditBalance(ctx context.Context, partnershipID uuid.UUID) (int64, error)
	NextNumber(ctx context.Context, partnership Partnership, at time.Time) (string, error)
	InsertSettlement(ctx context.Context, settlement SettlementRecord, allocationIDs []uuid.UUID) error
	AddCredit(ctx context.Context, credit Credit) error
	LockSettlement(ctx context.Context, settlementID uuid.UUID) (SettlementRecord, error)
	UpdatePaid(ctx context.Context, settlement SettlementRecord, at time.Time) error
	Rebuilder
	PaymentWriter
	Reader
	Effects
}

type Rebuilder interface {
	LockFreeAllocations(ctx context.Context, ids []uuid.UUID) ([]Allocation, error)
	LinkedAllocations(ctx context.Context, settlementID uuid.UUID) ([]Allocation, error)
	UnlinkHeld(ctx context.Context, settlementID uuid.UUID) error
	SettlementCovering(ctx context.Context, partnershipID uuid.UUID, at time.Time) (*uuid.UUID, error)
	HasConfirmedPayment(ctx context.Context, settlementID uuid.UUID) (bool, error)
	UpdateState(ctx context.Context, settlement SettlementRecord, at time.Time) error
	MovePendingPayments(ctx context.Context, from, to uuid.UUID) error
	InsertValueAdjustment(ctx context.Context, adjustment ValueAdjustment) (uuid.UUID, error)
	LockUnsettledCharges(ctx context.Context, partnershipID uuid.UUID) ([]ChargeLine, error)
	LinkCharges(ctx context.Context, settlementID uuid.UUID, chargeIDs []uuid.UUID) error
}

type ChargeLine struct {
	ID       uuid.UUID
	Kind     string
	SourceID uuid.UUID
	Amount   int64
	At       time.Time
}

type ValueAdjustment struct {
	PartnershipID uuid.UUID
	DisputeID     uuid.UUID
	Consignor     int64
	At            time.Time
}

type PaymentWriter interface {
	PaymentByIdempotency(ctx context.Context, settlementID uuid.UUID, key string) (*uuid.UUID, error)
	InsertPayment(ctx context.Context, payment PaymentRecord) error
	LockPayment(ctx context.Context, paymentID uuid.UUID) (PaymentRecord, error)
	PaymentSettlement(ctx context.Context, paymentID uuid.UUID) (uuid.UUID, error)
	SettlementPartnership(ctx context.Context, settlementID uuid.UUID) (uuid.UUID, error)
	ReviewPayment(ctx context.Context, payment PaymentRecord) error
	WriteOff(ctx context.Context, writeOff WriteOffRecord) error
	IsPaymentProof(ctx context.Context, fileID, userID uuid.UUID) (bool, error)
	PaymentMethods(ctx context.Context, consignorID uuid.UUID) ([]PaymentMethod, error)
}

type Reader interface {
	Settlement(ctx context.Context, settlementID, orgID uuid.UUID) (SettlementRecord, error)
	Lines(ctx context.Context, settlementID uuid.UUID) ([]Line, error)
	Counts(ctx context.Context, settlementID uuid.UUID) ([]CountRef, error)
	Payments(ctx context.Context, settlementID uuid.UUID) ([]PaymentRecord, error)
	Settlements(ctx context.Context, query SettlementQuery) ([]SettlementRecord, error)
	Adjustments(ctx context.Context, settlementID uuid.UUID) ([]Adjustment, error)
	Charges(ctx context.Context, settlementID uuid.UUID) ([]ChargeLine, error)
	Related(ctx context.Context, settlementID uuid.UUID) ([]Related, error)
}

type Adjustment struct {
	DisputeNumber string
	Amount        int64
}

type Related struct {
	ID        uuid.UUID
	Number    string
	Kind      string
	Status    string
	AmountDue int64
	IsParent  bool
}

type Effects interface {
	SchedulePaymentDeemed(ctx context.Context, paymentID uuid.UUID, due time.Time) error
	CancelPaymentDeemed(ctx context.Context, paymentID uuid.UUID, at time.Time) error
	SchedulePeriodic(ctx context.Context, zone string, due time.Time) error
	Notify(ctx context.Context, orgID uuid.UUID, notice Notice) error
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
	ID              uuid.UUID
	ConsignorID     uuid.UUID
	StoreID         uuid.UUID
	ConsignorName   string
	StoreName       string
	StoreZone       *time.Location
	Schedule        string
	CutoffMinute    int
	PaymentTermDays int
}

type Allocation struct {
	ID         uuid.UUID
	Totals     domain.Totals
	OccurredAt time.Time
}

type SettlementRecord struct {
	ID            uuid.UUID
	Number        string
	PartnershipID uuid.UUID
	ConsignorID   uuid.UUID
	StoreID       uuid.UUID
	ConsignorName string
	StoreName     string
	StoreZone     *time.Location
	Schedule      string
	Kind          string
	ParentID      *uuid.UUID
	Period        domain.Period
	Status        string
	DisputedSince *time.Time
	ExtendedDays  int
	Bill          domain.Bill
	PaidTotal     int64
	DueDate       time.Time
	IssuedAt      time.Time
	PaidAt        *time.Time
}

func (s SettlementRecord) Remaining() int64 {
	return max(s.Bill.AmountDue-s.PaidTotal, 0)
}

type Credit struct {
	PartnershipID uuid.UUID
	Kind          string
	Amount        int64
	SourceID      uuid.UUID
	At            time.Time
}

type PaymentRecord struct {
	ID             uuid.UUID
	SettlementID   uuid.UUID
	PartnershipID  uuid.UUID
	Amount         int64
	Method         string
	PaidOn         time.Time
	ProofFileID    *uuid.UUID
	Status         string
	ConfirmMethod  string
	RejectReason   string
	RejectNote     string
	RecordedBy     uuid.UUID
	RecorderSide   string
	ReviewedBy     *uuid.UUID
	ReviewedAt     *time.Time
	IdempotencyKey string
	CreatedAt      time.Time
}

type PaymentMethod struct {
	Method        string
	BankName      string
	AccountHolder string
	CoolingUntil  *time.Time
}

type Line struct {
	ProductID     uuid.UUID
	ProductName   string
	PricingModel  string
	RetailPrice   int64
	DepositPrice  *int64
	CommissionBPS *int
	Qty           int
	Totals        domain.Totals
}

type CountRef struct {
	ID           uuid.UUID
	Number       string
	OccurredAt   time.Time
	Status       string
	ReceivedAt   time.Time
	RecorderSide string
	CanReject    bool
}

type Notice struct {
	Type  string
	Title string
	Link  string
	At    time.Time
}

type WriteOffRecord struct {
	SettlementID uuid.UUID
	Amount       int64
	ByUser       uuid.UUID
	At           time.Time
}
