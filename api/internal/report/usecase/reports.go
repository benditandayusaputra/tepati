package usecase

import (
	"context"
	"fmt"
	"time"

	partnershipdomain "github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
	settlementdomain "github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

type SalesReport struct {
	Side   string
	Zone   *time.Location
	Period domain.Period
	domain.SalesBreakdown
}

type SettlementReport struct {
	Zone   *time.Location
	Period domain.Period
	AsOf   time.Time
	domain.SettlementSummary
	Aging []domain.AgingBucket
}

type DisputeReport struct {
	Zone   *time.Location
	Period domain.Period
	domain.DisputeSummary
}

func (s *Service) SalesReport(ctx context.Context, actor Actor, request domain.RangeRequest) (SalesReport, error) {
	org, scope, err := s.rangeScope(ctx, actor, request)
	if err != nil {
		return SalesReport{}, err
	}
	facts, err := s.Repository.SalesFacts(ctx, scope)
	if err != nil {
		return SalesReport{}, fmt.Errorf("sales report facts: %w", err)
	}
	paid, err := s.Repository.PaidByPartner(ctx, scope)
	if err != nil {
		return SalesReport{}, fmt.Errorf("sales report paid: %w", err)
	}
	return SalesReport{
		Side: org.Type, Zone: org.Zone, Period: scope.Period,
		SalesBreakdown: domain.BreakDownSales(scope.Period, facts, paid),
	}, nil
}

func (s *Service) SettlementReport(ctx context.Context, actor Actor, request domain.RangeRequest) (SettlementReport, error) {
	org, scope, err := s.rangeScope(ctx, actor, request)
	if err != nil {
		return SettlementReport{}, err
	}
	now := s.Clock.Now()
	rows, err := s.Repository.IssuedSettlements(ctx, scope)
	if err != nil {
		return SettlementReport{}, fmt.Errorf("settlement report issued: %w", err)
	}
	open, err := s.openSettlements(ctx, scope.OrgID, now)
	if err != nil {
		return SettlementReport{}, fmt.Errorf("settlement report open: %w", err)
	}
	return SettlementReport{
		Zone: org.Zone, Period: scope.Period, AsOf: partnershipdomain.LocalDate(now, org.Zone),
		SettlementSummary: domain.SummarizeSettlements(issuedOf(rows, now)), Aging: domain.AgeBuckets(open),
	}, nil
}

func (s *Service) DisputeReport(ctx context.Context, actor Actor, request domain.RangeRequest) (DisputeReport, error) {
	org, scope, err := s.rangeScope(ctx, actor, request)
	if err != nil {
		return DisputeReport{}, err
	}
	counts, err := s.Repository.DisputeOutcomes(ctx, scope)
	if err != nil {
		return DisputeReport{}, fmt.Errorf("dispute report outcomes: %w", err)
	}
	return DisputeReport{Zone: org.Zone, Period: scope.Period, DisputeSummary: domain.SummarizeDisputes(counts)}, nil
}

func (s *Service) rangeScope(ctx context.Context, actor Actor, request domain.RangeRequest) (Organization, Scope, error) {
	org, err := s.business(ctx, actor)
	if err != nil {
		return Organization{}, Scope{}, err
	}
	period, err := request.PeriodOn(partnershipdomain.LocalDate(s.Clock.Now(), org.Zone))
	if err != nil {
		return Organization{}, Scope{}, err
	}
	return org, Scope{OrgID: org.ID, Zone: org.Zone, Period: period}, nil
}

func issuedOf(rows []IssuedSettlementRow, now time.Time) []domain.IssuedSettlement {
	settlements := make([]domain.IssuedSettlement, 0, len(rows))
	for _, row := range rows {
		settlements = append(settlements, domain.IssuedSettlement{
			PartnerID: row.PartnerID.String(), PartnerName: row.PartnerName, Status: row.Status,
			AmountDue: row.AmountDue, Paid: row.Paid, Compensation: row.Compensation,
			IsOverdue:  settlementdomain.IsOverdue(row.Status, row.DueDate, now, row.StoreZone),
			IsDisputed: row.Status == settlementdomain.StatusDisputed,
		})
	}
	return settlements
}
