package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/store/jastipdb"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

func (r repository) SummarySessions(ctx context.Context, orgID uuid.UUID) ([]reportdomain.SessionProgress, error) {
	rows, err := r.queries.SummarySessions(ctx, orgID)
	sessions := make([]reportdomain.SessionProgress, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, reportdomain.SessionProgress{
			ID: row.ID.String(), Code: row.Code, Title: row.Title, Status: row.Status, OrderDeadline: row.OrderDeadline,
			OrderQuota: int64(row.OrderQuota), Orders: row.Orders, UnitsOrdered: row.UnitsOrdered, UnitsBought: row.UnitsBought,
		})
	}
	return sessions, wrap(err, "summary sessions")
}

func (r repository) RefundObligationOrders(ctx context.Context, orgID uuid.UUID) ([]uuid.UUID, error) {
	orderIDs, err := r.queries.RefundObligationOrders(ctx, orgID)
	return orderIDs, wrap(err, "refund obligation orders")
}

func (r repository) JastiperMoney(ctx context.Context, window usecase.Window) (int64, int64, error) {
	from, to := window.Period.Bounds(window.Zone)
	row, err := r.queries.JastiperMoney(ctx, jastipdb.JastiperMoneyParams{JastiperOrgID: window.OrgID, FromAt: from, ToAt: to})
	return row.MoneyReceived, row.FeeEarned, wrap(err, "jastiper money")
}

func (r repository) DailyOrders(ctx context.Context, window usecase.Window) ([]usecase.OrderDay, error) {
	from, to := window.Period.Bounds(window.Zone)
	rows, err := r.queries.DailyOrders(ctx, jastipdb.DailyOrdersParams{
		Timezone: window.Zone.String(), JastiperOrgID: window.OrgID, FromAt: from, ToAt: to,
	})
	days := make([]usecase.OrderDay, 0, len(rows))
	for _, row := range rows {
		days = append(days, usecase.OrderDay{Date: row.Day, Orders: row.Orders, Amount: row.Amount})
	}
	return days, wrap(err, "daily orders")
}

func (r repository) BuyerHeldFunds(ctx context.Context, buyerID uuid.UUID) ([]usecase.HeldByJastiper, error) {
	rows, err := r.queries.BuyerHeldFunds(ctx, buyerID)
	held := make([]usecase.HeldByJastiper, 0, len(rows))
	for _, row := range rows {
		held = append(held, usecase.HeldByJastiper{JastiperID: row.JastiperOrgID, JastiperName: row.JastiperName, Amount: row.Held})
	}
	return held, wrap(err, "buyer held funds")
}

func (r repository) BuyerRunningOrders(ctx context.Context, buyerID uuid.UUID) ([]usecase.RunningOrder, error) {
	return r.buyerOrders(ctx, buyerID, []string{domain.OrderAgreed, domain.OrderActive, domain.OrderBilled, domain.OrderFulfilling})
}

func (r repository) BuyerOrderHistory(ctx context.Context, buyerID uuid.UUID) ([]usecase.RunningOrder, error) {
	return r.buyerOrders(ctx, buyerID, []string{
		domain.OrderAgreed, domain.OrderActive, domain.OrderBilled, domain.OrderFulfilling,
		domain.OrderCompleted, domain.OrderExpired, domain.OrderCancelled, domain.OrderDefaulted,
	})
}

func (r repository) buyerOrders(ctx context.Context, buyerID uuid.UUID, statuses []string) ([]usecase.RunningOrder, error) {
	rows, err := r.queries.BuyerOrdersWithStatus(ctx, jastipdb.BuyerOrdersWithStatusParams{BuyerUserID: buyerID, Statuses: statuses})
	orders := make([]usecase.RunningOrder, 0, len(rows))
	for _, row := range rows {
		orders = append(orders, usecase.RunningOrder{
			ID: row.ID, Number: row.Number, Status: row.Status, SessionTitle: row.SessionTitle, JastiperName: row.JastiperName,
			EstimateTotal: row.EstimateTotal, BillTotal: row.BillTotal, AgreedAt: row.AgreedAt,
			BillIssuedAt: row.BillIssuedAt, ShippedAt: row.ShippedAt, ReceivedAt: row.ReceivedAt,
		})
	}
	return orders, wrap(err, "buyer orders")
}

func (r repository) BuyerSpent(ctx context.Context, buyerID uuid.UUID, window usecase.Window) (int64, error) {
	from, to := window.Period.Bounds(window.Zone)
	spent, err := r.queries.BuyerSpent(ctx, jastipdb.BuyerSpentParams{BuyerUserID: buyerID, FromAt: from, ToAt: to})
	return spent, wrap(err, "buyer spent")
}
