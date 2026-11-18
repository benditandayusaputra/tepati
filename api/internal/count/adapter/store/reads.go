package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/adapter/store/countdb"
	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func countOf(row countdb.Count) usecase.CountRecord {
	count := usecase.CountRecord{
		ID: row.ID, Number: row.Number, PartnershipID: row.PartnershipID, AgreementID: row.AgreementID, StoreID: row.StoreOrgID,
		RecorderSide: row.RecorderSide, RecorderOrgID: row.RecorderOrgID, Status: row.Status, NoteKind: row.NoteKind,
		OccurredAt: row.OccurredAt, ReceivedAt: row.ReceivedAt, RecordedBy: row.RecordedBy, IdempotencyKey: row.IdempotencyKey,
	}
	if row.ConfirmMethod != nil {
		count.ConfirmMethod = *row.ConfirmMethod
	}
	return count
}

func (r repository) CountOwners(ctx context.Context, countID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	row, err := r.queries.GetCountOwners(ctx, countID)
	if err != nil {
		return uuid.Nil, uuid.Nil, notFoundOr(err, "get count owners")
	}
	return row.PartnershipID, row.StoreOrgID, nil
}

func (r repository) LockCount(ctx context.Context, countID uuid.UUID) (usecase.CountRecord, error) {
	row, err := r.queries.LockCount(ctx, countID)
	if err != nil {
		return usecase.CountRecord{}, notFoundOr(err, "lock count")
	}
	return countOf(row), nil
}

func (r repository) UpdateStatus(ctx context.Context, change usecase.StatusChange) error {
	params := countdb.UpdateCountStatusParams{Status: change.Status, ConfirmedBy: change.ConfirmedBy, UpdatedAt: change.At, ID: change.CountID}
	if change.ConfirmMethod != "" {
		params.ConfirmedAt, params.ConfirmMethod = &change.At, &change.ConfirmMethod
	}
	if err := r.queries.UpdateCountStatus(ctx, params); err != nil {
		return fmt.Errorf("update count status: %w", err)
	}
	return nil
}

func (r repository) Count(ctx context.Context, countID, orgID uuid.UUID) (usecase.CountRecord, error) {
	row, err := r.queries.GetCount(ctx, countdb.GetCountParams{ID: countID, OrgID: orgID})
	if err != nil {
		return usecase.CountRecord{}, notFoundOr(err, "get count")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.CountRecord{}, fmt.Errorf("load store zone: %w", err)
	}
	count := countOf(countdb.Count{
		ID: row.ID, Number: row.Number, PartnershipID: row.PartnershipID, AgreementID: row.AgreementID, StoreOrgID: row.StoreOrgID,
		RecorderSide: row.RecorderSide, RecorderOrgID: row.RecorderOrgID, Status: row.Status, NoteKind: row.NoteKind,
		OccurredAt: row.OccurredAt, ReceivedAt: row.ReceivedAt, RecordedBy: row.RecordedBy, ConfirmMethod: row.ConfirmMethod,
		IdempotencyKey: row.IdempotencyKey,
	})
	count.ConsignorID, count.ConsignorName, count.StoreName, count.StoreZone = row.ConsignorOrgID, row.ConsignorName, row.StoreName, zone
	return count, nil
}

func (r repository) Lines(ctx context.Context, countID uuid.UUID) ([]usecase.LineView, error) {
	rows, err := r.queries.ListCountLines(ctx, countID)
	if err != nil {
		return nil, fmt.Errorf("list count lines: %w", err)
	}
	lines := make([]usecase.LineView, 0, len(rows))
	for _, row := range rows {
		line := usecase.LineView{
			LineID: row.ID, ProductID: row.ProductID, ProductName: row.ProductName, SKU: row.Sku, Unit: row.Unit, Recorded: int(row.RecordedQty),
			Remaining: int(row.RemainingQty), Returned: int(row.ReturnedQty), Sold: int(row.SoldQty),
			Money: domain.Money{Gross: row.GrossAmount, Store: row.StoreAmount, Consignor: row.ConsignorAmount},
		}
		if row.ReturnReason != nil {
			line.Reason = *row.ReturnReason
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func (r repository) SettlementOf(ctx context.Context, countID uuid.UUID) (*usecase.SettlementRef, error) {
	row, err := r.queries.CountSettlement(ctx, countID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get count settlement: %w", err)
	}
	return &usecase.SettlementRef{ID: row.ID, Number: row.Number, HasConfirmedPayment: row.HasConfirmedPayment}, nil
}

func (r repository) Counts(ctx context.Context, query usecase.CountQuery) ([]usecase.CountRecord, error) {
	afterAt, afterID := database.AfterOf(query.After)
	rows, err := r.queries.ListCounts(ctx, countdb.ListCountsParams{
		OrgID: query.OrgID, PartnershipID: query.PartnershipID, Status: query.Status, Query: query.Text,
		FromDate: query.FromDate, ToDate: query.ToDate, AfterAt: afterAt, AfterID: afterID, RowLimit: kernel.ListFetchLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("list counts: %w", err)
	}
	counts := make([]usecase.CountRecord, 0, len(rows))
	for _, row := range rows {
		zone, err := time.LoadLocation(row.StoreTimezone)
		if err != nil {
			return nil, fmt.Errorf("load store zone: %w", err)
		}
		counts = append(counts, usecase.CountRecord{
			ID: row.ID, Number: row.Number, Status: row.Status, RecorderSide: row.RecorderSide, OccurredAt: row.OccurredAt,
			PartnershipID: row.PartnershipID, ConsignorName: row.ConsignorName, StoreName: row.StoreName,
			ConsignorID: row.ConsignorOrgID, SoldQty: int(row.SoldQty), StoreZone: zone,
		})
	}
	return counts, nil
}

func (r repository) StoreFaultClosures(ctx context.Context, partnershipID uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := r.queries.StoreFaultClosures(ctx, partnershipID)
	if err != nil {
		return nil, fmt.Errorf("list store fault closures: %w", err)
	}
	faults := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		faults[row.ProductID] = row.Number
	}
	return faults, nil
}
