package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	ledgerdomain "github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	partnershipdomain "github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
	settlementdomain "github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
	stockdomain "github.com/benditandayusaputra/tepati/api/internal/stock/domain"
)

func (s *Service) openSettlements(ctx context.Context, orgID uuid.UUID, now time.Time) ([]domain.OpenSettlement, error) {
	rows, err := s.Repository.OpenSettlements(ctx, orgID)
	if err != nil {
		return nil, err
	}
	open := make([]domain.OpenSettlement, 0, len(rows))
	for _, row := range rows {
		storeToday := partnershipdomain.LocalDate(now, row.StoreZone)
		open = append(open, domain.OpenSettlement{
			ID: row.ID.String(), Number: row.Number, PartnershipID: row.PartnershipID.String(), PartnerName: row.PartnerName,
			Unpaid: row.Unpaid, IsOverdue: settlementdomain.IsOverdue(row.Status, row.DueDate, now, row.StoreZone),
			IsDisputed: row.Status == settlementdomain.StatusDisputed, DaysToDue: domain.DaysBetween(storeToday, row.DueDate),
		})
	}
	return open, nil
}

func (s *Service) netProfit(ctx context.Context, scope Scope) (*int64, error) {
	hasBook, err := s.Repository.HasBook(ctx, scope.OrgID)
	if err != nil || !hasBook {
		return nil, err
	}
	balances, err := s.Repository.AccountTotals(ctx, scope)
	if err != nil {
		return nil, err
	}
	profit := ledgerdomain.IncomeStatementOf(balances).NetProfit
	return &profit, nil
}

func (s *Service) stockInsights(ctx context.Context, scope Scope, now time.Time) ([]domain.Insight, error) {
	today := scope.Period.To
	batchRows, err := s.Repository.ExpiringBatches(ctx, scope.OrgID, now)
	if err != nil {
		return nil, err
	}
	sinceAt, _ := domain.Period{From: today.AddDate(0, 0, 1-domain.RunwaySampleDays), To: today}.Bounds(scope.Zone)
	runwayRows, err := s.Repository.Runways(ctx, scope.OrgID, sinceAt)
	if err != nil {
		return nil, err
	}
	return domain.StockInsights(batchesOf(batchRows, today), runwaysOf(runwayRows, scope.Zone, today)), nil
}

func batchesOf(rows []BatchRow, today time.Time) []domain.Batch {
	batches := make([]domain.Batch, 0, len(rows))
	for _, row := range rows {
		status := stockdomain.BatchStatus(&row.ExpiryDate, row.ShelfLifeDays, today)
		batches = append(batches, domain.Batch{
			ID: row.ID.String(), PartnershipID: row.PartnershipID.String(), ProductID: row.ProductID.String(),
			ProductName: row.ProductName, PartnerName: row.PartnerName, Remaining: row.Remaining,
			IsExpired: status == stockdomain.StatusExpired, IsNearExpiry: status == stockdomain.StatusNearExpiry,
			ExpiresWhileClosed: expiresWhileClosed(row), DaysToExpiry: domain.DaysBetween(today, row.ExpiryDate),
		})
	}
	return batches
}

func expiresWhileClosed(row BatchRow) bool {
	if !row.IsPerishable || row.StoreClosesAt == nil || row.StoreReopensAt == nil {
		return false
	}
	closesOn := partnershipdomain.LocalDate(*row.StoreClosesAt, row.StoreZone)
	reopensOn := partnershipdomain.LocalDate(*row.StoreReopensAt, row.StoreZone)
	return domain.ExpiresWhileClosed(row.ExpiryDate, closesOn, reopensOn)
}

func runwaysOf(rows []RunwayRow, zone *time.Location, today time.Time) []domain.Runway {
	runways := make([]domain.Runway, 0, len(rows))
	for _, row := range rows {
		runways = append(runways, domain.Runway{
			PartnershipID: row.PartnershipID.String(), ProductID: row.ProductID.String(), ProductName: row.ProductName,
			PartnerName: row.PartnerName, Remaining: row.Remaining, RecentlySold: row.RecentlySold,
			AgeDays: int64(stockdomain.AgeDays(row.PartnershipFirstMovedAt.In(zone), today)), IsEnding: row.IsEnding,
		})
	}
	return runways
}
