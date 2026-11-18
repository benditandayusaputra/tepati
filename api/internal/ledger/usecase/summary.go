package usecase

import (
	"context"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

type BookSummary struct {
	Period                             Period
	Balances                           domain.BalanceSummary
	Revenue, NetProfit, ConfirmedRatio int64
	TrialDebit, TrialCredit            int64
	EntryCount                         int
	Months                             []MonthRevenue
	TaxDue                             *domain.TaxMonth
}

func (s *Service) Summary(ctx context.Context, actor Actor) (BookSummary, error) {
	summary := BookSummary{Months: []MonthRevenue{}}
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return summary, err
	}
	today := localDate(s.Clock.Now(), book.Zone)
	summary.Period = Period{From: firstOfMonth(today), To: today}
	if err := balancesToDate(ctx, repo, book, &summary); err != nil {
		return summary, err
	}
	if err := incomeThisMonth(ctx, repo, book, &summary); err != nil {
		return summary, err
	}
	history := Period{From: summary.Period.From.AddDate(0, 1-summaryMonths, 0), To: today}
	if summary.Months, err = monthlyIncome(ctx, repo, book, history); err != nil {
		return summary, err
	}
	summary.TaxDue, err = s.taxDue(ctx, repo, book)
	return summary, err
}

func balancesToDate(ctx context.Context, repo Repository, book Book, summary *BookSummary) error {
	totals, err := repo.AccountTotals(ctx, book.OrgID, Period{From: beginningOfTime, To: summary.Period.To})
	if err != nil {
		return err
	}
	trial := domain.TrialBalanceOf(totals)
	summary.Balances = domain.BalanceSummaryOf(totals)
	summary.TrialDebit, summary.TrialCredit = trial.TotalDebit, trial.TotalCredit
	return nil
}

func incomeThisMonth(ctx context.Context, repo Repository, book Book, summary *BookSummary) error {
	totals, err := repo.AccountTotals(ctx, book.OrgID, summary.Period)
	if err != nil {
		return err
	}
	income := domain.IncomeStatementOf(totals)
	summary.Revenue, summary.NetProfit = income.TotalRevenue, income.NetProfit
	confirmed, total, err := repo.RevenueSplit(ctx, book.OrgID, summary.Period)
	if err != nil {
		return err
	}
	summary.ConfirmedRatio = domain.ConfirmedRatioPerMille(confirmed, total)
	summary.EntryCount, err = repo.CountEntries(ctx, book.OrgID, EntryQuery{Period: summary.Period})
	return err
}

func (s *Service) taxDue(ctx context.Context, repo Repository, book Book) (*domain.TaxMonth, error) {
	if !domain.IsTaxEligible(book.TaxpayerForm) {
		return nil, nil
	}
	lastMonth := s.lastMonth(book)
	year, err := s.taxYearOf(ctx, repo, book, lastMonth.Year())
	if err != nil {
		return nil, err
	}
	return domain.TaxDueOf(year, lastMonth), nil
}
