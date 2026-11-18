package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	ledgerdomain "github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

type Clock interface{ Now() time.Time }

type Organization struct {
	ID   uuid.UUID
	Type string
	Zone *time.Location
}

type Scope struct {
	OrgID  uuid.UUID
	Zone   *time.Location
	Period domain.Period
}

type OrganizationReader interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
}

type SalesReader interface {
	SalesTotals(ctx context.Context, scope Scope) (SalesTotals, error)
	DailySales(ctx context.Context, scope Scope) ([]DailySale, error)
	TopSales(ctx context.Context, scope Scope, limit int32) (TopSales, error)
}

type StockReader interface {
	PartnerStock(ctx context.Context, orgID uuid.UUID) (PartnerStock, error)
	ExpiringBatches(ctx context.Context, orgID uuid.UUID, now time.Time) ([]BatchRow, error)
	Runways(ctx context.Context, orgID uuid.UUID, sinceAt time.Time) ([]RunwayRow, error)
}

type MoneyReader interface {
	OpenSettlements(ctx context.Context, orgID uuid.UUID) ([]SettlementRow, error)
	HasBook(ctx context.Context, orgID uuid.UUID) (bool, error)
	AccountTotals(ctx context.Context, scope Scope) ([]ledgerdomain.AccountBalance, error)
}

type Repository interface {
	OrganizationReader
	SalesReader
	StockReader
	MoneyReader
	SalesReportReader
	SettlementReportReader
	DisputeReportReader
}

type SalesTotals struct {
	UnitsSold, Gross, StoreShare, ConsignorShare int64
}

type DailySale struct {
	Date                       time.Time
	UnitsSold, Gross, OwnShare int64
}

type TopSales struct {
	Products []ProductRank
	Partners []PartnerRank
}

type ProductRank struct {
	ProductID                  uuid.UUID
	ProductName                string
	UnitsSold, Gross, OwnShare int64
}

type PartnerRank struct {
	PartnerOrgID               uuid.UUID
	PartnerName                string
	UnitsSold, Gross, OwnShare int64
}

type PartnerStock struct {
	ActivePartners, UnitsOnHand int64
}

type BatchRow struct {
	ID, ProductID, PartnershipID  uuid.UUID
	ProductName, PartnerName      string
	ShelfLifeDays                 *int
	IsPerishable                  bool
	ExpiryDate                    time.Time
	Remaining                     int64
	StoreZone                     *time.Location
	StoreClosesAt, StoreReopensAt *time.Time
}

type RunwayRow struct {
	PartnershipID, ProductID uuid.UUID
	ProductName, PartnerName string
	Remaining, RecentlySold  int64
	PartnershipFirstMovedAt  time.Time
	IsEnding                 bool
}

type SettlementRow struct {
	ID, PartnershipID           uuid.UUID
	Number, Status, PartnerName string
	Unpaid                      int64
	DueDate                     time.Time
	StoreZone                   *time.Location
}
