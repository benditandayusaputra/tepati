package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	ledgerdomain "github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/adapter/store/reportdb"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
)

func (r Repository) OpenSettlements(ctx context.Context, orgID uuid.UUID) ([]usecase.SettlementRow, error) {
	rows, err := r.queries.OpenSettlements(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("open settlements: %w", err)
	}
	settlements := make([]usecase.SettlementRow, 0, len(rows))
	for _, row := range rows {
		zone, err := time.LoadLocation(row.StoreTimezone)
		if err != nil {
			return nil, fmt.Errorf("load store zone: %w", err)
		}
		settlements = append(settlements, usecase.SettlementRow{
			ID: row.ID, PartnershipID: row.PartnershipID, Number: row.Number, Status: row.Status, PartnerName: row.PartnerName,
			Unpaid: row.UnpaidAmount, DueDate: row.DueDate, StoreZone: zone,
		})
	}
	return settlements, nil
}

func (r Repository) HasBook(ctx context.Context, orgID uuid.UUID) (bool, error) {
	hasBook, err := r.queries.HasBook(ctx, orgID)
	return hasBook, wrap(err, "has book")
}

func (r Repository) AccountTotals(ctx context.Context, scope usecase.Scope) ([]ledgerdomain.AccountBalance, error) {
	rows, err := r.queries.AccountTotals(ctx, reportdb.AccountTotalsParams{OrgID: scope.OrgID, FromDate: scope.Period.From, ToDate: scope.Period.To})
	balances := make([]ledgerdomain.AccountBalance, 0, len(rows))
	for _, row := range rows {
		balances = append(balances, ledgerdomain.AccountBalance{Code: row.AccountCode, Debit: row.Debit, Credit: row.Credit})
	}
	return balances, wrap(err, "account totals")
}

func (r Repository) PartnerStock(ctx context.Context, orgID uuid.UUID) (usecase.PartnerStock, error) {
	row, err := r.queries.PartnerStock(ctx, orgID)
	return usecase.PartnerStock{ActivePartners: row.ActivePartners, UnitsOnHand: row.UnitsOnHand}, wrap(err, "partner stock")
}

func (r Repository) ExpiringBatches(ctx context.Context, orgID uuid.UUID, now time.Time) ([]usecase.BatchRow, error) {
	rows, err := r.queries.ExpiringBatches(ctx, reportdb.ExpiringBatchesParams{OrgID: orgID, NowAt: now})
	if err != nil {
		return nil, fmt.Errorf("expiring batches: %w", err)
	}
	batches := make([]usecase.BatchRow, 0, len(rows))
	for _, row := range rows {
		batch, err := batchRowOf(row)
		if err != nil {
			return nil, err
		}
		batches = append(batches, batch)
	}
	return batches, nil
}

func batchRowOf(row reportdb.ExpiringBatchesRow) (usecase.BatchRow, error) {
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.BatchRow{}, fmt.Errorf("load store zone: %w", err)
	}
	batch := usecase.BatchRow{
		ID: row.ID, ProductID: row.ProductID, PartnershipID: row.PartnershipID, ProductName: row.ProductName,
		PartnerName: row.PartnerName, IsPerishable: row.IsPerishable, ExpiryDate: row.ExpiryDate, Remaining: row.Remaining,
		StoreZone: zone, StoreClosesAt: row.StoreClosesAt, StoreReopensAt: row.StoreReopensAt,
	}
	if row.ShelfLifeDays != nil {
		shelfLifeDays := int(*row.ShelfLifeDays)
		batch.ShelfLifeDays = &shelfLifeDays
	}
	return batch, nil
}

func (r Repository) Runways(ctx context.Context, orgID uuid.UUID, sinceAt time.Time) ([]usecase.RunwayRow, error) {
	rows, err := r.queries.ProductRunways(ctx, reportdb.ProductRunwaysParams{OrgID: orgID, SinceAt: sinceAt})
	runways := make([]usecase.RunwayRow, 0, len(rows))
	for _, row := range rows {
		runways = append(runways, usecase.RunwayRow(row))
	}
	return runways, wrap(err, "product runways")
}
