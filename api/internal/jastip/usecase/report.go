package usecase

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	partnershipdomain "github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

type JastipFigures struct {
	Orders, Running, Completed, Cancelled, Expired, Defaulted int64
	Goods, Fee, Shipping, Refunds, Compensation               int64
}

func (f JastipFigures) Plus(other JastipFigures) JastipFigures {
	return JastipFigures{
		Orders: f.Orders + other.Orders, Running: f.Running + other.Running, Completed: f.Completed + other.Completed,
		Cancelled: f.Cancelled + other.Cancelled, Expired: f.Expired + other.Expired, Defaulted: f.Defaulted + other.Defaulted,
		Goods: f.Goods + other.Goods, Fee: f.Fee + other.Fee, Shipping: f.Shipping + other.Shipping, Refunds: f.Refunds + other.Refunds,
		Compensation: f.Compensation + other.Compensation,
	}
}

type SessionReportRow struct {
	ID                  uuid.UUID
	Code, Title, Status string
	JastipFigures
}

type JastiperReport struct {
	Zone     *time.Location
	Period   reportdomain.Period
	Totals   JastipFigures
	Sessions []SessionReportRow
}

type SpendingFigures struct{ Paid, Refunded int64 }

func (f SpendingFigures) Spent() int64 {
	return f.Paid - f.Refunded
}

func (f SpendingFigures) plus(other SpendingFigures) SpendingFigures {
	return SpendingFigures{Paid: f.Paid + other.Paid, Refunded: f.Refunded + other.Refunded}
}

type JastiperSpending struct {
	JastiperID   uuid.UUID
	JastiperName string
	SpendingFigures
	Held int64
}

type MonthSpending struct {
	Month string
	SpendingFigures
}

type BuyerReport struct {
	Zone      *time.Location
	Period    reportdomain.Period
	Totals    SpendingFigures
	Held      int64
	Jastipers []JastiperSpending
	Months    []MonthSpending
}

type JastipReportRepository interface {
	SessionReport(ctx context.Context, window Window) ([]SessionReportRow, error)
	BuyerSpendingByJastiper(ctx context.Context, buyerID uuid.UUID, window Window) ([]JastiperSpending, error)
	BuyerSpendingByMonth(ctx context.Context, buyerID uuid.UUID, window Window) ([]MonthSpending, error)
}

func (s *Service) JastiperReport(ctx context.Context, actor Actor, request reportdomain.RangeRequest) (JastiperReport, error) {
	repo := s.Store.Reader()
	org, err := s.ownJastiper(ctx, repo, actor)
	if err != nil {
		return JastiperReport{}, err
	}
	period, err := request.PeriodOn(partnershipdomain.LocalDate(s.Clock.Now(), org.Zone))
	if err != nil {
		return JastiperReport{}, err
	}
	sessions, err := repo.SessionReport(ctx, Window{OrgID: org.ID, Zone: org.Zone, Period: period})
	if err != nil {
		return JastiperReport{}, fmt.Errorf("jastiper report sessions: %w", err)
	}
	report := JastiperReport{Zone: org.Zone, Period: period, Sessions: sessions}
	for _, session := range sessions {
		report.Totals = report.Totals.Plus(session.JastipFigures)
	}
	return report, nil
}

func (s *Service) BuyerReport(ctx context.Context, actor Actor, request reportdomain.RangeRequest) (BuyerReport, error) {
	zone, err := time.LoadLocation(buyerTimezone)
	if err != nil {
		return BuyerReport{}, fmt.Errorf("load buyer zone: %w", err)
	}
	period, err := request.PeriodOn(partnershipdomain.LocalDate(s.Clock.Now(), zone))
	if err != nil {
		return BuyerReport{}, err
	}
	report := BuyerReport{Zone: zone, Period: period}
	if err := s.fillBuyerReport(ctx, actor.UserID, Window{Zone: zone, Period: period}, &report); err != nil {
		return BuyerReport{}, fmt.Errorf("buyer report: %w", err)
	}
	for _, jastiper := range report.Jastipers {
		report.Totals = report.Totals.plus(jastiper.SpendingFigures)
		report.Held += jastiper.Held
	}
	return report, nil
}

func (s *Service) fillBuyerReport(ctx context.Context, buyerID uuid.UUID, window Window, report *BuyerReport) error {
	repo := s.Store.Reader()
	spending, err := repo.BuyerSpendingByJastiper(ctx, buyerID, window)
	if err != nil {
		return err
	}
	held, err := repo.BuyerHeldFunds(ctx, buyerID)
	if err != nil {
		return err
	}
	report.Jastipers = withHeld(spending, held)
	report.Months, err = repo.BuyerSpendingByMonth(ctx, buyerID, window)
	return err
}

func withHeld(spending []JastiperSpending, held []HeldByJastiper) []JastiperSpending {
	byID := make(map[uuid.UUID]JastiperSpending, len(spending)+len(held))
	for _, row := range spending {
		byID[row.JastiperID] = row
	}
	for _, row := range held {
		merged := byID[row.JastiperID]
		merged.JastiperID, merged.JastiperName, merged.Held = row.JastiperID, row.JastiperName, merged.Held+row.Amount
		byID[row.JastiperID] = merged
	}
	jastipers := make([]JastiperSpending, 0, len(byID))
	for _, row := range byID {
		jastipers = append(jastipers, row)
	}
	slices.SortFunc(jastipers, func(a, b JastiperSpending) int {
		return cmp.Or(cmp.Compare(a.JastiperName, b.JastiperName), cmp.Compare(a.JastiperID.String(), b.JastiperID.String()))
	})
	return jastipers
}
