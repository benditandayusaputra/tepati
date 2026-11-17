package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

const (
	recorderStore    = "STORE"
	paymentConfirmed = "CONFIRMED"
	fromConsignor    = "CONSIGNOR_TO_STORE"
	failedCharged    = "CHARGED"
)

func (r repository) Drop(ctx context.Context, dropID uuid.UUID) (usecase.DropFacts, error) {
	row, err := r.queries.DropForLedger(ctx, dropID)
	if err != nil {
		return usecase.DropFacts{}, notFoundOr(err, "get drop")
	}
	items, err := r.queries.DropItemsForLedger(ctx, dropID)
	if err != nil {
		return usecase.DropFacts{}, notFoundOr(err, "list drop items")
	}
	facts := usecase.DropFacts{
		Parties: usecase.Parties{PartnershipID: row.PartnershipID, StoreID: row.StoreOrgID, ConsignorID: row.ConsignorOrgID},
		ID:      row.ID, Number: row.Number, IsWaybill: row.RecorderSide != recorderStore, At: row.OccurredAt,
		Items: make([]usecase.DropItem, 0, len(items)),
	}
	for _, item := range items {
		facts.Items = append(facts.Items, usecase.DropItem{BatchID: item.ID, ProductID: item.ProductID, Declared: int64(item.QtyDeclared), Received: int64(item.QtyReceived)})
	}
	return facts, nil
}

func (r repository) Count(ctx context.Context, countID uuid.UUID) (usecase.CountFacts, error) {
	row, err := r.queries.CountForLedger(ctx, countID)
	if err != nil {
		return usecase.CountFacts{}, notFoundOr(err, "get count")
	}
	sales, err := r.queries.CountSales(ctx, countID)
	if err != nil {
		return usecase.CountFacts{}, notFoundOr(err, "list count sales")
	}
	returns, err := r.queries.CountReturns(ctx, countID)
	if err != nil {
		return usecase.CountFacts{}, notFoundOr(err, "list count returns")
	}
	facts := usecase.CountFacts{
		Parties: usecase.Parties{PartnershipID: row.PartnershipID, StoreID: row.StoreOrgID, ConsignorID: row.ConsignorOrgID},
		ID:      row.ID, Number: row.Number, At: row.OccurredAt, Sales: salesOf(sales),
		Returns: returnsOf(returns),
	}
	return facts, nil
}

func (r repository) Correction(ctx context.Context, disputeID uuid.UUID) (usecase.CountFacts, error) {
	row, err := r.queries.DisputeForLedger(ctx, disputeID)
	if err != nil {
		return usecase.CountFacts{}, notFoundOr(err, "get dispute")
	}
	sales, err := r.queries.CorrectionSales(ctx, &disputeID)
	if err != nil {
		return usecase.CountFacts{}, notFoundOr(err, "list correction sales")
	}
	returns, err := r.queries.CorrectionReturns(ctx, &disputeID)
	if err != nil {
		return usecase.CountFacts{}, notFoundOr(err, "list correction returns")
	}
	converted := make([]ledgerdb.CountSalesRow, 0, len(sales))
	for _, sale := range sales {
		converted = append(converted, ledgerdb.CountSalesRow(sale))
	}
	returned := make([]ledgerdb.CountReturnsRow, 0, len(returns))
	for _, item := range returns {
		returned = append(returned, ledgerdb.CountReturnsRow(item))
	}
	return usecase.CountFacts{
		Parties: usecase.Parties{PartnershipID: row.PartnershipID, StoreID: row.StoreOrgID, ConsignorID: row.ConsignorOrgID},
		ID:      row.ID, Number: row.Number, Sales: salesOf(converted), Returns: returnsOf(returned),
	}, nil
}

func salesOf(rows []ledgerdb.CountSalesRow) []domain.Sale {
	sales := make([]domain.Sale, 0, len(rows))
	for _, row := range rows {
		batch := ""
		if row.DropItemID != nil {
			batch = row.DropItemID.String()
		}
		sales = append(sales, domain.Sale{
			Batch: batch, Qty: int64(row.Qty), Gross: row.GrossAmount, StoreShare: row.StoreShareAmount,
			ConsignorShare: row.ConsignorShareAmount, IsStoreFault: row.StoreFault,
		})
	}
	return sales
}

func returnsOf(rows []ledgerdb.CountReturnsRow) []domain.UnitMove {
	moves := make([]domain.UnitMove, 0, len(rows))
	for _, row := range rows {
		pool := domain.ReturnPoolOf(row.Reason, row.IsPerishable)
		moves = append(moves, domain.UnitMove{Batch: row.DropItemID.String(), Deltas: map[domain.Pool]int64{pool: int64(row.Qty)}})
	}
	return moves
}

func (r repository) Payment(ctx context.Context, paymentID uuid.UUID) (usecase.PaymentFacts, error) {
	row, err := r.queries.PaymentForLedger(ctx, paymentID)
	if err != nil {
		return usecase.PaymentFacts{}, notFoundOr(err, "get payment")
	}
	return usecase.PaymentFacts{
		Parties: usecase.Parties{PartnershipID: row.PartnershipID, StoreID: row.StoreOrgID, ConsignorID: row.ConsignorOrgID},
		ID:      row.ID, Number: row.Number, Amount: row.Amount, Method: row.Method, IsFromConsignor: row.Direction == fromConsignor,
		IsConfirmed: row.Status == paymentConfirmed, PaidOn: row.PaidOn,
	}, nil
}

func (r repository) FailedCharge(ctx context.Context, failedID uuid.UUID) (usecase.ChargeFacts, error) {
	row, err := r.queries.FailedChargeForLedger(ctx, failedID)
	if err != nil {
		return usecase.ChargeFacts{}, notFoundOr(err, "get failed delivery")
	}
	return usecase.ChargeFacts{
		Parties: usecase.Parties{PartnershipID: row.PartnershipID, StoreID: row.StoreOrgID, ConsignorID: row.ConsignorOrgID},
		ID:      row.ID, Amount: row.FeeAmount, IsCharged: row.Status == failedCharged, At: row.RecordedAt,
	}, nil
}
