package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

func (r repository) OrdersOfJastiper(ctx context.Context, orgID uuid.UUID) ([]usecase.JastiperOrder, error) {
	rows, err := r.queries.OrdersOfJastiper(ctx, orgID)
	orders := make([]usecase.JastiperOrder, 0, len(rows))
	for _, row := range rows {
		orders = append(orders, usecase.JastiperOrder{
			ID: row.ID, SessionID: row.SessionID, Number: row.Number, Status: row.Status, SessionTitle: row.SessionTitle,
			BuyerName: row.BuyerName, EstimateTotal: row.EstimateTotal, BillTotal: row.BillTotal, AgreedAt: row.AgreedAt,
			RefundDueAt: row.RefundDueAt, IsRefundOverdue: row.IsRefundOverdue, PendingPayments: int(row.PendingPayments), Held: row.Held,
		})
	}
	return orders, wrap(err, "orders of jastiper")
}

func (r repository) ShoppingLines(ctx context.Context, sessionID uuid.UUID) ([]usecase.ShoppingLine, error) {
	rows, err := r.queries.ShoppingLines(ctx, sessionID)
	lines := make([]usecase.ShoppingLine, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, usecase.ShoppingLine{
			ID: row.ID, OrderID: row.OrderID, OrderNumber: row.OrderNumber, OrderStatus: row.OrderStatus, BuyerName: row.BuyerName,
			Place: row.Place, Name: row.Name, Status: row.Status, Qty: int64(row.Qty), BoughtQty: int64(row.BoughtQty), Cap: row.Cap,
			LineTotal: row.LineTotal, ApprovalTotal: row.ApprovalTotal, ApprovalDueAt: row.ApprovalDueAt, Note: row.Note,
		})
	}
	return lines, wrap(err, "shopping lines")
}

func (r repository) JastiperPayments(ctx context.Context, orgID uuid.UUID) ([]usecase.PaymentRow, error) {
	rows, err := r.queries.JastiperPayments(ctx, orgID)
	payments := make([]usecase.PaymentRow, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, usecase.PaymentRow{
			Payment: usecase.Payment{
				ID: row.ID, OrderID: row.OrderID, Kind: row.Kind, Amount: row.Amount, Method: row.Method, ProofFileID: row.ProofFileID,
				Status: row.Status, RejectReason: row.RejectReason, CreatedAt: row.CreatedAt, ReviewedAt: row.ReviewedAt,
			},
			OrderNumber: row.OrderNumber, BuyerName: row.BuyerName, SessionTitle: row.SessionTitle,
		})
	}
	return payments, wrap(err, "jastiper payments")
}

func (r repository) JastiperReviews(ctx context.Context, orgID uuid.UUID) ([]usecase.PublicReview, error) {
	rows, err := r.queries.JastiperReviews(ctx, orgID)
	reviews := make([]usecase.PublicReview, 0, len(rows))
	for _, row := range rows {
		reviews = append(reviews, usecase.PublicReview{
			Rating: int(row.Rating), Comment: row.Comment, Reply: row.Reply, CreatedAt: row.CreatedAt, RepliedAt: row.RepliedAt,
		})
	}
	return reviews, wrap(err, "jastiper reviews")
}

func (r repository) JastiperRating(ctx context.Context, orgID uuid.UUID) (int, int, error) {
	row, err := r.queries.JastiperRating(ctx, orgID)
	return int(row.Stars), int(row.Reviews), wrap(err, "jastiper rating")
}
