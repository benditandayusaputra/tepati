package store

import (
	"context"
	"fmt"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/report/adapter/store/reportdb"
	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
)

func (r Repository) SalesFacts(ctx context.Context, scope usecase.Scope) ([]domain.SalesFact, error) {
	from, to := scope.Period.Bounds(scope.Zone)
	rows, err := r.queries.SalesFacts(ctx, reportdb.SalesFactsParams{
		Timezone: scope.Zone.String(), OrgID: scope.OrgID, FromAt: from, ToAt: to,
	})
	facts := make([]domain.SalesFact, 0, len(rows))
	for _, row := range rows {
		facts = append(facts, salesFactOf(row))
	}
	return facts, wrap(err, "sales facts")
}

func salesFactOf(row reportdb.SalesFactsRow) domain.SalesFact {
	fact := domain.SalesFact{
		PartnerID: row.PartnerOrgID.String(), PartnerName: row.PartnerName, Day: row.Day,
		Figures: domain.Figures{
			UnitsReceived: row.UnitsReceived, UnitsSold: row.UnitsSold, UnitsReturned: row.UnitsReturned,
			Gross: row.GrossAmount, StoreShare: row.StoreShareAmount, ConsignorShare: row.ConsignorShareAmount,
			StoreFaultUnits: row.StoreFaultUnits, StoreFaultGross: row.StoreFaultAmount,
		},
	}
	if row.ProductID != nil {
		fact.ProductID = row.ProductID.String()
	}
	if row.ProductName != nil {
		fact.ProductName = *row.ProductName
	}
	return fact
}

func (r Repository) PaidByPartner(ctx context.Context, scope usecase.Scope) ([]domain.PartnerPaid, error) {
	rows, err := r.queries.PaidByPartner(ctx, reportdb.PaidByPartnerParams{
		OrgID: scope.OrgID, FromDate: scope.Period.From, ToDate: scope.Period.To,
	})
	paid := make([]domain.PartnerPaid, 0, len(rows))
	for _, row := range rows {
		paid = append(paid, domain.PartnerPaid{PartnerID: row.PartnerOrgID.String(), PartnerName: row.PartnerName, Amount: row.PaidAmount})
	}
	return paid, wrap(err, "paid by partner")
}

func (r Repository) IssuedSettlements(ctx context.Context, scope usecase.Scope) ([]usecase.IssuedSettlementRow, error) {
	from, to := scope.Period.Bounds(scope.Zone)
	rows, err := r.queries.IssuedSettlements(ctx, reportdb.IssuedSettlementsParams{OrgID: scope.OrgID, FromAt: from, ToAt: to})
	if err != nil {
		return nil, fmt.Errorf("issued settlements: %w", err)
	}
	settlements := make([]usecase.IssuedSettlementRow, 0, len(rows))
	for _, row := range rows {
		zone, err := time.LoadLocation(row.StoreTimezone)
		if err != nil {
			return nil, fmt.Errorf("load store zone: %w", err)
		}
		settlements = append(settlements, usecase.IssuedSettlementRow{
			PartnerID: row.PartnerOrgID, PartnerName: row.PartnerName, Status: row.Status, DueDate: row.DueDate,
			AmountDue: row.AmountDue, Paid: row.PaidTotal, Compensation: row.ChargesTotal, StoreZone: zone,
		})
	}
	return settlements, nil
}

func (r Repository) DisputeOutcomes(ctx context.Context, scope usecase.Scope) ([]domain.DisputeCount, error) {
	from, to := scope.Period.Bounds(scope.Zone)
	rows, err := r.queries.DisputeOutcomes(ctx, reportdb.DisputeOutcomesParams{OrgID: scope.OrgID, FromAt: from, ToAt: to})
	counts := make([]domain.DisputeCount, 0, len(rows))
	for _, row := range rows {
		counts = append(counts, domain.DisputeCount{
			Status: row.Status, Count: row.Disputes, Resolved: row.Resolved, ResolvedSeconds: row.ResolvedSeconds,
		})
	}
	return counts, wrap(err, "dispute outcomes")
}
