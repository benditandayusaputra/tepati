package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

const buyerTimezone = "Asia/Jakarta"

type Window struct {
	OrgID  uuid.UUID
	Zone   *time.Location
	Period reportdomain.Period
}

type OrderDay struct {
	Date           time.Time
	Orders, Amount int64
}

type RefundSummary struct {
	Count, OverdueCount int
	Amount              int64
	NextDueAt           *time.Time
}

type Summary struct {
	Zone                     *time.Location
	Period                   reportdomain.Period
	Tier                     int
	Limit, Held              int64
	IsFrozen                 bool
	OrdersCount              int64
	MoneyReceived, FeeEarned int64
	Refunds                  RefundSummary
	Daily                    []reportdomain.Day[OrderDay]
	Sessions                 []reportdomain.SessionProgress
	Insights                 []reportdomain.Insight
}

type HeldByJastiper struct {
	JastiperID   uuid.UUID
	JastiperName string
	Amount       int64
}

type RunningOrder struct {
	ID                                         uuid.UUID
	Number, Status, SessionTitle, JastiperName string
	EstimateTotal                              int64
	BillTotal                                  *int64
	AgreedAt                                   time.Time
	BillIssuedAt, ShippedAt, ReceivedAt        *time.Time
}

type BuyerSummary struct {
	Period reportdomain.Period
	Spent  int64
	Held   []HeldByJastiper
	Orders []RunningOrder
}

type JastiperSummaryRepository interface {
	SummarySessions(ctx context.Context, orgID uuid.UUID) ([]reportdomain.SessionProgress, error)
	RefundObligationOrders(ctx context.Context, orgID uuid.UUID) ([]uuid.UUID, error)
	JastiperMoney(ctx context.Context, window Window) (received, fee int64, err error)
	DailyOrders(ctx context.Context, window Window) ([]OrderDay, error)
}

type BuyerSummaryRepository interface {
	BuyerHeldFunds(ctx context.Context, buyerID uuid.UUID) ([]HeldByJastiper, error)
	BuyerRunningOrders(ctx context.Context, buyerID uuid.UUID) ([]RunningOrder, error)
	BuyerSpent(ctx context.Context, buyerID uuid.UUID, window Window) (int64, error)
}
