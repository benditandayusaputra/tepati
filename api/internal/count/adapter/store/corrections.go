package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/adapter/store/countdb"
	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) HoldAllocations(ctx context.Context, countID, disputeID uuid.UUID) ([]uuid.UUID, error) {
	settlementIDs, err := r.queries.HoldCountAllocations(ctx, countdb.HoldCountAllocationsParams{DisputeID: &disputeID, CountID: countID})
	if err != nil {
		return nil, fmt.Errorf("hold allocations: %w", err)
	}
	unique := []uuid.UUID{}
	seen := map[uuid.UUID]bool{}
	for _, id := range settlementIDs {
		if id != nil && !seen[*id] {
			seen[*id] = true
			unique = append(unique, *id)
		}
	}
	return unique, nil
}

func (r repository) ReleaseHeld(ctx context.Context, disputeID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := r.queries.ReleaseHeldAllocations(ctx, &disputeID)
	if err != nil {
		return nil, fmt.Errorf("release held allocations: %w", err)
	}
	return ids, nil
}

func (r repository) LineReturns(ctx context.Context, lineID uuid.UUID) ([]usecase.Portion, error) {
	rows, err := r.queries.ListLineReturns(ctx, lineID)
	if err != nil {
		return nil, fmt.Errorf("list line returns: %w", err)
	}
	portions := make([]usecase.Portion, 0, len(rows))
	for _, row := range rows {
		portions = append(portions, portionOf(portionRow{batch: row.DropItemID, product: row.ProductID, qty: row.Qty, terms: termsRow{
			model: row.PricingModel, retail: row.RetailPrice, deposit: row.DepositPrice, commission: row.CommissionBps,
		}}))
	}
	return portions, nil
}

func (r repository) LineSales(ctx context.Context, lineID uuid.UUID) ([]usecase.Portion, error) {
	rows, err := r.queries.ListLineSales(ctx, &lineID)
	if err != nil {
		return nil, fmt.Errorf("list line sales: %w", err)
	}
	portions := make([]usecase.Portion, 0, len(rows))
	for _, row := range rows {
		if row.DropItemID == nil {
			continue
		}
		portions = append(portions, portionOf(portionRow{batch: *row.DropItemID, product: row.ProductID, qty: row.Qty, terms: termsRow{
			model: row.PricingModel, retail: row.RetailPrice, deposit: row.DepositPrice, commission: row.CommissionBps,
		}}))
	}
	return portions, nil
}

type termsRow struct {
	model      string
	retail     int64
	deposit    *int64
	commission *int32
}

type portionRow struct {
	batch, product uuid.UUID
	qty            int32
	terms          termsRow
}

func portionOf(row portionRow) usecase.Portion {
	terms := domain.Terms{PricingModel: row.terms.model, RetailPrice: row.terms.retail}
	if row.terms.deposit != nil {
		terms.DepositPrice = *row.terms.deposit
	}
	if row.terms.commission != nil {
		terms.CommissionBPS = int(*row.terms.commission)
	}
	return usecase.Portion{BatchID: row.batch, ProductID: row.product, Qty: int(row.qty), Terms: terms}
}

func (r repository) InsertCorrection(ctx context.Context, correction usecase.CorrectionSale) (uuid.UUID, error) {
	qty, err := database.Int32(correction.Qty)
	if err != nil {
		return uuid.Nil, err
	}
	id := r.ids.NewID()
	err = r.queries.InsertCorrectionAllocation(ctx, countdb.InsertCorrectionAllocationParams{
		ID: id, PartnershipID: correction.PartnershipID, CountLineID: &correction.LineID, DropItemID: &correction.BatchID, Qty: qty,
		GrossAmount: correction.Money.Gross, StoreShareAmount: correction.Money.Store, ConsignorShareAmount: correction.Money.Consignor,
		OccurredAt: correction.At, StoreFault: correction.StoreFault, DisputeID: &correction.DisputeID,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert correction allocation: %w", err)
	}
	return id, nil
}

func (r repository) InsertReturnCorrection(ctx context.Context, correction usecase.ReturnCorrection) error {
	qty, err := database.Int32(correction.Qty)
	if err != nil {
		return err
	}
	err = r.queries.InsertReturnCorrection(ctx, countdb.InsertReturnCorrectionParams{
		ID: r.ids.NewID(), CountLineID: correction.LineID, DropItemID: correction.BatchID, Qty: qty, Reason: correction.Reason,
		DisputeID: &correction.DisputeID,
	})
	if err != nil {
		return fmt.Errorf("insert return correction: %w", err)
	}
	return nil
}

func (r repository) MoveCorrectionStock(ctx context.Context, move usecase.CorrectionMove) error {
	qty, err := database.Int32(move.Qty)
	if err != nil {
		return err
	}
	err = r.queries.InsertCorrectionMovement(ctx, countdb.InsertCorrectionMovementParams{
		ID: r.ids.NewID(), PartnershipID: move.PartnershipID, ProductID: move.ProductID, DropItemID: move.BatchID, Type: move.Kind,
		Qty: qty, OccurredAt: move.At, SourceID: move.DisputeID, SourceNumber: move.DisputeNumber, CreatedAt: move.At,
	})
	if err != nil {
		return fmt.Errorf("insert correction movement: %w", err)
	}
	return nil
}
