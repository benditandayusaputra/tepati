package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	partnershipdomain "github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

func (s *Service) Summary(ctx context.Context, actor Actor) (Summary, error) {
	repo := s.Store.Reader()
	org, err := s.ownJastiper(ctx, repo, actor)
	if err != nil {
		return Summary{}, err
	}
	now := s.Clock.Now()
	window := Window{OrgID: org.ID, Zone: org.Zone, Period: reportdomain.Window(partnershipdomain.LocalDate(now, org.Zone))}
	summary := Summary{Zone: org.Zone, Period: window.Period}
	if err := fillTrust(ctx, repo, org.ID, &summary); err != nil {
		return Summary{}, fmt.Errorf("jastip summary trust: %w", err)
	}
	if err := fillActivity(ctx, repo, window, &summary); err != nil {
		return Summary{}, fmt.Errorf("jastip summary activity: %w", err)
	}
	owed, err := s.refundsOwed(ctx, repo, org.ID)
	if err != nil {
		return Summary{}, fmt.Errorf("jastip summary refunds: %w", err)
	}
	summary.Refunds = refundSummaryOf(owed)
	summary.Insights = reportdomain.Rank(reportdomain.JastiperInsights(summary.Sessions, refundDuesOf(owed), now))
	return summary, nil
}

func fillTrust(ctx context.Context, repo Repository, orgID uuid.UUID, summary *Summary) error {
	standing, err := repo.Standing(ctx, orgID)
	if err != nil {
		return err
	}
	held, err := repo.HeldFunds(ctx, orgID)
	summary.Tier, summary.Limit, summary.Held = standing.Tier, domain.TrustLimit(standing.Tier), held
	summary.IsFrozen = standing.FrozenAt != nil
	return err
}

func fillActivity(ctx context.Context, repo Repository, window Window, summary *Summary) error {
	days, err := repo.DailyOrders(ctx, window)
	if err != nil {
		return err
	}
	summary.Daily = reportdomain.FillDays(window.Period, days, func(day OrderDay) time.Time { return day.Date })
	for _, day := range days {
		summary.OrdersCount += day.Orders
	}
	if summary.MoneyReceived, summary.FeeEarned, err = repo.JastiperMoney(ctx, window); err != nil {
		return err
	}
	sessions, err := repo.SummarySessions(ctx, window.OrgID)
	if !summary.IsFrozen {
		markOpen(sessions)
	}
	summary.Sessions = sessions
	return err
}

func markOpen(sessions []reportdomain.SessionProgress) {
	for index := range sessions {
		sessions[index].IsOpen = sessions[index].Status == domain.SessionOpen
	}
}

func (s *Service) refundsOwed(ctx context.Context, repo Repository, orgID uuid.UUID) ([]OrderView, error) {
	orderIDs, err := repo.RefundObligationOrders(ctx, orgID)
	if err != nil {
		return nil, err
	}
	owed := []OrderView{}
	for _, orderID := range orderIDs {
		order, err := repo.Order(ctx, orderID)
		if err != nil {
			return nil, err
		}
		view, err := s.viewOf(ctx, repo, order)
		if err != nil {
			return nil, err
		}
		if view.RefundOwed > 0 {
			owed = append(owed, view)
		}
	}
	return owed, nil
}

func refundSummaryOf(owed []OrderView) RefundSummary {
	summary := RefundSummary{}
	for _, view := range owed {
		summary.Count++
		summary.Amount += view.RefundOwed
		if view.Order.RefundOverdue != nil {
			summary.OverdueCount++
		}
		if dueAt := view.Order.RefundDueAt; dueAt != nil && (summary.NextDueAt == nil || dueAt.Before(*summary.NextDueAt)) {
			summary.NextDueAt = dueAt
		}
	}
	return summary
}

func refundDuesOf(owed []OrderView) []reportdomain.RefundDue {
	dues := []reportdomain.RefundDue{}
	for _, view := range owed {
		order := view.Order
		if order.RefundDueAt == nil {
			continue
		}
		dues = append(dues, reportdomain.RefundDue{
			OrderID: order.ID.String(), Number: order.Number, BuyerName: order.BuyerName,
			Amount: view.RefundOwed, DueAt: *order.RefundDueAt,
		})
	}
	return dues
}

func (s *Service) BuyerSummary(ctx context.Context, actor Actor) (BuyerSummary, error) {
	zone, err := time.LoadLocation(buyerTimezone)
	if err != nil {
		return BuyerSummary{}, fmt.Errorf("load buyer zone: %w", err)
	}
	repo := s.Store.Reader()
	window := Window{Zone: zone, Period: reportdomain.Window(partnershipdomain.LocalDate(s.Clock.Now(), zone))}
	summary := BuyerSummary{Period: window.Period}
	if summary.Spent, err = repo.BuyerSpent(ctx, actor.UserID, window); err != nil {
		return BuyerSummary{}, fmt.Errorf("buyer summary spent: %w", err)
	}
	if summary.Held, err = repo.BuyerHeldFunds(ctx, actor.UserID); err != nil {
		return BuyerSummary{}, fmt.Errorf("buyer summary held: %w", err)
	}
	if summary.Orders, err = repo.BuyerRunningOrders(ctx, actor.UserID); err != nil {
		return BuyerSummary{}, fmt.Errorf("buyer summary orders: %w", err)
	}
	return summary, nil
}
