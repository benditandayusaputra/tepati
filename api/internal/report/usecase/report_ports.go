package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

type SalesReportReader interface {
	SalesFacts(ctx context.Context, scope Scope) ([]domain.SalesFact, error)
	PaidByPartner(ctx context.Context, scope Scope) ([]domain.PartnerPaid, error)
}

type SettlementReportReader interface {
	IssuedSettlements(ctx context.Context, scope Scope) ([]IssuedSettlementRow, error)
}

type DisputeReportReader interface {
	DisputeOutcomes(ctx context.Context, scope Scope) ([]domain.DisputeCount, error)
}

type IssuedSettlementRow struct {
	PartnerID                     uuid.UUID
	PartnerName, Status           string
	DueDate                       time.Time
	AmountDue, Paid, Compensation int64
	StoreZone                     *time.Location
}
