package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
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
	BookRepository
	FactRepository
	JastipRepository
	CostRepository
	InventoryRepository
	AssetRepository
	ReportRepository
	AccountRepository
	PeriodRepository
	AnalysisRepository
	TaxRepository
	MovementRepository
}

type BookRepository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	Book(ctx context.Context, orgID uuid.UUID) (Book, bool, error)
	InsertBook(ctx context.Context, book Book, at time.Time) error
	HasAutoEntry(ctx context.Context, orgID uuid.UUID, sourceType string, sourceID uuid.UUID) (bool, error)
	LockedMonths(ctx context.Context, orgID uuid.UUID) ([]time.Time, error)
	NextEntryNumber(ctx context.Context, book Book, date time.Time) (string, error)
	InsertEntry(ctx context.Context, entry EntryRecord) error
	ConfirmSource(ctx context.Context, sourceType string, sourceID uuid.UUID) error
}

type FactRepository interface {
	Drop(ctx context.Context, dropID uuid.UUID) (DropFacts, error)
	Count(ctx context.Context, countID uuid.UUID) (CountFacts, error)
	Correction(ctx context.Context, disputeID uuid.UUID) (CountFacts, error)
	Payment(ctx context.Context, paymentID uuid.UUID) (PaymentFacts, error)
	FailedCharge(ctx context.Context, failedID uuid.UUID) (ChargeFacts, error)
}

type CostRepository interface {
	LockBatchPools(ctx context.Context, batchIDs []uuid.UUID) (map[uuid.UUID]domain.Pools, error)
	SaveBatchPools(ctx context.Context, orgID uuid.UUID, pools map[uuid.UUID]domain.Pools) error
	BatchProducts(ctx context.Context, batchIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error)
	LockProductStock(ctx context.Context, productID uuid.UUID) (domain.ProductStock, error)
	SaveProductStock(ctx context.Context, orgID, productID uuid.UUID, stock domain.ProductStock) error
}

type Organization struct {
	ID   uuid.UUID
	Role domain.Role
	Name string
	Zone *time.Location
}

type Book struct {
	OrgID          uuid.UUID
	Role           domain.Role
	Name           string
	Address        string
	Zone           *time.Location
	StartedOn      time.Time
	TaxpayerForm   string
	Method         string
	Capitalization int64
	TargetBPS      int
	Today          time.Time
}

type EntryRecord struct {
	ID           uuid.UUID
	OrgID        uuid.UUID
	Number       string
	Date         time.Time
	Kind         string
	SourceType   string
	SourceID     *uuid.UUID
	SourceNumber string
	Confirmation string
	Description  string
	ReversesID   *uuid.UUID
	CreatedBy    *uuid.UUID
	CreatedAt    time.Time
	Lines        []domain.Line
}

type Parties struct {
	PartnershipID uuid.UUID
	StoreID       uuid.UUID
	ConsignorID   uuid.UUID
}

type DropFacts struct {
	Parties
	ID        uuid.UUID
	Number    string
	IsWaybill bool
	At        time.Time
	Items     []DropItem
}

type DropItem struct {
	BatchID   uuid.UUID
	ProductID uuid.UUID
	Declared  int64
	Received  int64
}

type CountFacts struct {
	Parties
	ID      uuid.UUID
	Number  string
	At      time.Time
	Sales   []domain.Sale
	Returns []domain.UnitMove
}

type PaymentFacts struct {
	Parties
	ID              uuid.UUID
	Number          string
	Amount          int64
	Method          string
	IsFromConsignor bool
	IsConfirmed     bool
	PaidOn          time.Time
}

type ChargeFacts struct {
	Parties
	ID        uuid.UUID
	Amount    int64
	IsCharged bool
	At        time.Time
}
