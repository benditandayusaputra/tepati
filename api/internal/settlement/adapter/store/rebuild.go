package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/adapter/store/settlementdb"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

type allocationRow struct {
	id                      uuid.UUID
	gross, store, consignor int64
	occurredAt              time.Time
}

func allocationOf(row allocationRow) usecase.Allocation {
	return usecase.Allocation{
		ID: row.id, OccurredAt: row.occurredAt, Totals: domain.Totals{Gross: row.gross, Store: row.store, Consignor: row.consignor},
	}
}

func (r repository) LockFreeAllocations(ctx context.Context, ids []uuid.UUID) ([]usecase.Allocation, error) {
	rows, err := r.queries.LockFreeAllocations(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("lock free allocations: %w", err)
	}
	allocations := make([]usecase.Allocation, 0, len(rows))
	for _, row := range rows {
		allocations = append(allocations, allocationOf(allocationRow{
			id: row.ID, gross: row.GrossAmount, store: row.StoreShareAmount, consignor: row.ConsignorShareAmount, occurredAt: row.OccurredAt,
		}))
	}
	return allocations, nil
}

func (r repository) LinkedAllocations(ctx context.Context, settlementID uuid.UUID) ([]usecase.Allocation, error) {
	rows, err := r.queries.LinkedAllocations(ctx, &settlementID)
	if err != nil {
		return nil, fmt.Errorf("list linked allocations: %w", err)
	}
	allocations := make([]usecase.Allocation, 0, len(rows))
	for _, row := range rows {
		allocations = append(allocations, allocationOf(allocationRow{
			id: row.ID, gross: row.GrossAmount, store: row.StoreShareAmount, consignor: row.ConsignorShareAmount, occurredAt: row.OccurredAt,
		}))
	}
	return allocations, nil
}

func (r repository) UnlinkHeld(ctx context.Context, settlementID uuid.UUID) error {
	if err := r.queries.UnlinkHeldAllocations(ctx, &settlementID); err != nil {
		return fmt.Errorf("unlink held allocations: %w", err)
	}
	return nil
}

func (r repository) SettlementCovering(ctx context.Context, partnershipID uuid.UUID, at time.Time) (*uuid.UUID, error) {
	id, err := r.queries.SettlementCoveringPeriod(ctx, settlementdb.SettlementCoveringPeriodParams{PartnershipID: partnershipID, At: at})
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find covering settlement: %w", err)
	}
	return &id, nil
}

func (r repository) HasConfirmedPayment(ctx context.Context, settlementID uuid.UUID) (bool, error) {
	exists, err := r.queries.HasConfirmedPayment(ctx, settlementID)
	if err != nil {
		return false, fmt.Errorf("check confirmed payment: %w", err)
	}
	return exists, nil
}

func (r repository) UpdateState(ctx context.Context, settlement usecase.SettlementRecord, at time.Time) error {
	extended, err := database.Int32(settlement.ExtendedDays)
	if err != nil {
		return err
	}
	err = r.queries.UpdateSettlementState(ctx, settlementdb.UpdateSettlementStateParams{
		ID: settlement.ID, Status: settlement.Status, DisputedSince: settlement.DisputedSince, DueDate: settlement.DueDate,
		ExtendedDays: extended, UpdatedAt: at,
	})
	if err != nil {
		return fmt.Errorf("update settlement state: %w", err)
	}
	return nil
}

func (r repository) MovePendingPayments(ctx context.Context, from, to uuid.UUID) error {
	err := r.queries.MovePendingPayments(ctx, settlementdb.MovePendingPaymentsParams{FromSettlementID: from, ToSettlementID: to})
	if err != nil {
		return fmt.Errorf("move pending payments: %w", err)
	}
	return nil
}

func (r repository) InsertValueAdjustment(ctx context.Context, adjustment usecase.ValueAdjustment) (uuid.UUID, error) {
	id := r.ids.NewID()
	err := r.queries.InsertValueAdjustment(ctx, settlementdb.InsertValueAdjustmentParams{
		ID: id, PartnershipID: adjustment.PartnershipID, StoreShareAmount: -adjustment.Consignor, ConsignorShareAmount: adjustment.Consignor,
		OccurredAt: adjustment.At, DisputeID: &adjustment.DisputeID,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert value adjustment: %w", err)
	}
	return id, nil
}

func (r repository) Adjustments(ctx context.Context, settlementID uuid.UUID) ([]usecase.Adjustment, error) {
	rows, err := r.queries.SettlementAdjustments(ctx, &settlementID)
	if err != nil {
		return nil, fmt.Errorf("list settlement adjustments: %w", err)
	}
	adjustments := make([]usecase.Adjustment, 0, len(rows))
	for _, row := range rows {
		adjustments = append(adjustments, usecase.Adjustment{DisputeNumber: row.Number, Amount: row.ConsignorShareAmount})
	}
	return adjustments, nil
}

func (r repository) Related(ctx context.Context, settlementID uuid.UUID) ([]usecase.Related, error) {
	rows, err := r.queries.RelatedSettlements(ctx, settlementID)
	if err != nil {
		return nil, fmt.Errorf("list related settlements: %w", err)
	}
	related := make([]usecase.Related, 0, len(rows))
	for _, row := range rows {
		related = append(related, usecase.Related{
			ID: row.ID, Number: row.Number, Kind: row.Kind, Status: row.Status, AmountDue: row.AmountDue,
			IsParent: row.ParentID == nil || *row.ParentID != settlementID,
		})
	}
	return related, nil
}

func (r repository) LockUnsettledCharges(ctx context.Context, partnershipID uuid.UUID) ([]usecase.ChargeLine, error) {
	rows, err := r.queries.LockUnsettledCharges(ctx, partnershipID)
	if err != nil {
		return nil, fmt.Errorf("lock unsettled charges: %w", err)
	}
	charges := make([]usecase.ChargeLine, 0, len(rows))
	for _, row := range rows {
		charges = append(charges, usecase.ChargeLine{ID: row.ID, SourceID: row.SourceID, Amount: row.Amount, At: row.CreatedAt})
	}
	return charges, nil
}

func (r repository) LinkCharges(ctx context.Context, settlementID uuid.UUID, chargeIDs []uuid.UUID) error {
	if len(chargeIDs) == 0 {
		return nil
	}
	if err := r.queries.LinkCharges(ctx, settlementdb.LinkChargesParams{SettlementID: &settlementID, Ids: chargeIDs}); err != nil {
		return fmt.Errorf("link charges: %w", err)
	}
	return nil
}

func (r repository) Charges(ctx context.Context, settlementID uuid.UUID) ([]usecase.ChargeLine, error) {
	rows, err := r.queries.SettlementChargeLines(ctx, &settlementID)
	if err != nil {
		return nil, fmt.Errorf("list settlement charges: %w", err)
	}
	charges := make([]usecase.ChargeLine, 0, len(rows))
	for _, row := range rows {
		charges = append(charges, usecase.ChargeLine{ID: row.ID, Kind: row.Kind, SourceID: row.SourceID, Amount: row.Amount, At: row.CreatedAt})
	}
	return charges, nil
}
