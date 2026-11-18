package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/store/jastipdb"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) EndOrder(ctx context.Context, ending usecase.OrderEnding) error {
	var cancelCode *string
	if ending.CancelCode != "" {
		cancelCode = &ending.CancelCode
	}
	endedAt := ending.At
	err := r.queries.EndOrder(ctx, jastipdb.EndOrderParams{
		ID: ending.OrderID, Status: ending.Status, CancelCode: cancelCode, CancelNote: ending.Note, EndedAt: &endedAt,
		DefaultFee: ending.Withheld.Fee, DefaultCompensation: ending.Withheld.Compensation, RefundDueAt: ending.RefundDueAt,
	})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("reason", "REASON_LENGTH")
	}
	return wrap(err, "end order")
}

func (r repository) RejectPayment(ctx context.Context, paymentID uuid.UUID, reason string, at time.Time) error {
	err := r.queries.RejectPayment(ctx, jastipdb.RejectPaymentParams{ID: paymentID, RejectReason: reason, ReviewedAt: &at})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("reason", "REASON_LENGTH")
	}
	return wrap(err, "reject payment")
}

func (r repository) UpdateReview(ctx context.Context, orderID uuid.UUID, review usecase.Review) error {
	return wrap(r.queries.UpdateReview(ctx, jastipdb.UpdateReviewParams{
		OrderID: orderID, Rating: int32OrZero(int64(review.Rating)), Comment: review.Comment,
	}), "update review")
}

func (r repository) ReplyReview(ctx context.Context, orderID uuid.UUID, reply string, at time.Time) error {
	return wrap(r.queries.ReplyReview(ctx, jastipdb.ReplyReviewParams{OrderID: orderID, Reply: reply, RepliedAt: &at}), "reply review")
}
