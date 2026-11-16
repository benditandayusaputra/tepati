package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/adapter/store/countdb"
	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
)

func (r repository) RecordSale(ctx context.Context, sale usecase.SaleRecord) error {
	qty, err := database.Int32(sale.Allocation.Qty)
	if err != nil {
		return err
	}
	money := sale.Allocation.Money
	err = r.queries.InsertSaleAllocation(ctx, countdb.InsertSaleAllocationParams{
		ID: r.ids.NewID(), PartnershipID: sale.PartnershipID, CountLineID: sale.LineID, DropItemID: sale.BatchID, Qty: qty,
		GrossAmount: money.Gross, StoreShareAmount: money.Store, ConsignorShareAmount: money.Consignor, OccurredAt: sale.At,
		StoreFault: sale.Allocation.StoreFault,
	})
	if err != nil {
		return fmt.Errorf("insert sale allocation: %w", err)
	}
	if sale.Allocation.StoreFault {
		return nil
	}
	return r.moveStock(ctx, movement{kind: movementSale, sale: sale.PartnershipID, product: sale.ProductID, batch: sale.BatchID, qty: qty, count: sale.CountID, number: sale.CountNumber, at: sale.At})
}

func (r repository) RecordReturn(ctx context.Context, returned usecase.ReturnRecord) error {
	qty, err := database.Int32(returned.Qty)
	if err != nil {
		return err
	}
	err = r.queries.InsertReturnAllocation(ctx, countdb.InsertReturnAllocationParams{
		ID: r.ids.NewID(), CountLineID: returned.LineID, DropItemID: returned.BatchID, Qty: qty, Reason: returned.Reason,
	})
	if err != nil {
		return fmt.Errorf("insert return allocation: %w", err)
	}
	return r.moveStock(ctx, movement{kind: movementReturn, sale: returned.PartnershipID, product: returned.ProductID, batch: returned.BatchID, qty: qty, count: returned.CountID, number: returned.CountNumber, at: returned.At})
}

type movement struct {
	kind    string
	sale    uuid.UUID
	product uuid.UUID
	batch   uuid.UUID
	qty     int32
	count   uuid.UUID
	number  string
	at      time.Time
}

func (r repository) moveStock(ctx context.Context, move movement) error {
	err := r.queries.InsertStockMovement(ctx, countdb.InsertStockMovementParams{
		ID: r.ids.NewID(), PartnershipID: move.sale, ProductID: move.product, DropItemID: move.batch, Type: move.kind, Qty: -move.qty,
		OccurredAt: move.at, SourceID: move.count, SourceNumber: move.number, CreatedAt: move.at,
	})
	if err != nil {
		return fmt.Errorf("insert %s movement: %w", move.kind, err)
	}
	return nil
}

func (r repository) OpenDispute(ctx context.Context, dispute usecase.Dispute) (uuid.UUID, error) {
	number, err := numbering.Next(ctx, r.db, numbering.Request{ScopeID: numbering.GlobalScope, Prefix: disputePrefix, At: dispute.At, Zone: r.zone, Digits: disputeDigits})
	if err != nil {
		return uuid.Nil, err
	}
	proposal, err := json.Marshal(dispute.Proposal)
	if err != nil {
		return uuid.Nil, fmt.Errorf("encode proposal: %w", err)
	}
	id, err := r.queries.InsertDispute(ctx, countdb.InsertDisputeParams{
		ID: r.ids.NewID(), Number: number, SubjectID: dispute.SubjectID, PartnershipID: dispute.PartnershipID,
		ClaimantSide: dispute.ClaimantSide, RespondentSide: dispute.RespondentSide, Reason: dispute.Reason, Note: dispute.Note,
		Proposal: proposal, OpenedBy: &dispute.OpenedBy, CreatedAt: dispute.At,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert dispute: %w", err)
	}
	return id, nil
}

func (r repository) HoldAllocations(ctx context.Context, countID, disputeID uuid.UUID) error {
	if err := r.queries.HoldCountAllocations(ctx, countdb.HoldCountAllocationsParams{DisputeID: &disputeID, CountID: countID}); err != nil {
		return fmt.Errorf("hold allocations: %w", err)
	}
	return nil
}

func (r repository) ScheduleDeemed(ctx context.Context, countID uuid.UUID, due time.Time) error {
	return deadline.Schedule(ctx, r.db, deadline.Deadline{
		ID: r.ids.NewID(), SubjectType: SubjectCount, SubjectID: countID, Kind: usecase.DeadlineDeemed, DueAt: due, CreatedAt: due,
	})
}

func (r repository) CancelDeadlines(ctx context.Context, countID uuid.UUID, at time.Time) error {
	return deadline.CancelAll(ctx, r.db, deadline.Subject{Type: SubjectCount, ID: countID}, at)
}

func (r repository) Notify(ctx context.Context, orgID uuid.UUID, notice usecase.Notice) error {
	return notify.SendToOrganization(ctx, r.db, orgID, notify.Notification{
		ID: r.ids.NewID(), Type: notice.Type, Title: notice.Title, Link: notice.Link, CreatedAt: notice.At,
	})
}
