package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

const (
	jastipRefund     = "REFUND"
	jastipConfirmed  = "CONFIRMED"
	jastipBought     = "BOUGHT"
	jastipFixedPrice = "FIXED_PRICE"
)

func (r repository) JastipPayment(ctx context.Context, paymentID uuid.UUID) (usecase.JastipPaymentFacts, error) {
	row, err := r.queries.JastipPaymentForLedger(ctx, paymentID)
	if err != nil {
		return usecase.JastipPaymentFacts{}, notFoundOr(err, "get jastip payment")
	}
	return usecase.JastipPaymentFacts{
		JastiperID: row.JastiperOrgID, Number: row.Number, Amount: row.Amount, Method: row.Method,
		IsRefund: row.Kind == jastipRefund, IsConfirmed: row.Status == jastipConfirmed,
	}, nil
}

func (r repository) JastipLine(ctx context.Context, lineID uuid.UUID) (usecase.JastipLineFacts, error) {
	row, err := r.queries.JastipLineForLedger(ctx, lineID)
	if err != nil {
		return usecase.JastipLineFacts{}, notFoundOr(err, "get jastip line")
	}
	return usecase.JastipLineFacts{
		JastiperID: row.JastiperOrgID, Number: row.Number, Total: row.LineTotal, IsBought: row.Status == jastipBought,
		IsFixedPrice: row.FeeModel == jastipFixedPrice,
	}, nil
}

func (r repository) JastipOrder(ctx context.Context, orderID uuid.UUID) (usecase.JastipOrderFacts, error) {
	row, err := r.queries.JastipOrderForLedger(ctx, orderID)
	if err != nil {
		return usecase.JastipOrderFacts{}, notFoundOr(err, "get jastip order")
	}
	return usecase.JastipOrderFacts{
		JastiperID: row.JastiperOrgID, Number: row.Number, Goods: row.Goods, Fee: row.Fee, Shipping: row.Shipping, ShippingModel: row.ShippingModel,
	}, nil
}

func (r repository) JastipEnding(ctx context.Context, orderID uuid.UUID) (usecase.JastipEndingFacts, error) {
	row, err := r.queries.JastipEndingForLedger(ctx, orderID)
	if err != nil {
		return usecase.JastipEndingFacts{}, notFoundOr(err, "get jastip ending")
	}
	return usecase.JastipEndingFacts{
		JastiperID: row.JastiperOrgID, Number: row.Number, GoodsBought: row.GoodsBought, Fee: row.DefaultFee,
		Compensation: row.DefaultCompensation, IsFixedPrice: row.FeeModel == jastipFixedPrice,
	}, nil
}
