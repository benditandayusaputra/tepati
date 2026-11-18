package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/store/jastipdb"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

func (r repository) SessionReport(ctx context.Context, window usecase.Window) ([]usecase.SessionReportRow, error) {
	from, to := window.Period.Bounds(window.Zone)
	rows, err := r.queries.SessionReport(ctx, jastipdb.SessionReportParams{JastiperOrgID: window.OrgID, FromAt: from, ToAt: to})
	sessions := make([]usecase.SessionReportRow, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, usecase.SessionReportRow{
			ID: row.ID, Code: row.Code, Title: row.Title, Status: row.Status,
			JastipFigures: usecase.JastipFigures{
				Orders: row.Orders, Running: row.RunningOrders, Completed: row.CompletedOrders,
				Cancelled: row.CancelledOrders, Expired: row.ExpiredOrders, Defaulted: row.DefaultedOrders,
				Goods: row.GoodsAmount, Fee: row.FeeAmount, Shipping: row.ShippingAmount, Refunds: row.RefundAmount,
				Compensation: row.CompensationAmount,
			},
		})
	}
	return sessions, wrap(err, "session report")
}

func (r repository) BuyerSpendingByJastiper(ctx context.Context, buyerID uuid.UUID, window usecase.Window) ([]usecase.JastiperSpending, error) {
	from, to := window.Period.Bounds(window.Zone)
	rows, err := r.queries.BuyerSpendingByJastiper(ctx, jastipdb.BuyerSpendingByJastiperParams{BuyerUserID: buyerID, FromAt: from, ToAt: to})
	spending := make([]usecase.JastiperSpending, 0, len(rows))
	for _, row := range rows {
		spending = append(spending, usecase.JastiperSpending{
			JastiperID: row.JastiperOrgID, JastiperName: row.JastiperName,
			SpendingFigures: usecase.SpendingFigures{Paid: row.PaidAmount, Refunded: row.RefundedAmount},
		})
	}
	return spending, wrap(err, "buyer spending by jastiper")
}

func (r repository) BuyerSpendingByMonth(ctx context.Context, buyerID uuid.UUID, window usecase.Window) ([]usecase.MonthSpending, error) {
	from, to := window.Period.Bounds(window.Zone)
	rows, err := r.queries.BuyerSpendingByMonth(ctx, jastipdb.BuyerSpendingByMonthParams{
		Timezone: window.Zone.String(), BuyerUserID: buyerID, FromAt: from, ToAt: to,
	})
	months := make([]usecase.MonthSpending, 0, len(rows))
	for _, row := range rows {
		months = append(months, usecase.MonthSpending{
			Month: row.Month, SpendingFigures: usecase.SpendingFigures{Paid: row.PaidAmount, Refunded: row.RefundedAmount},
		})
	}
	return months, wrap(err, "buyer spending by month")
}
