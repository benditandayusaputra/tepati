package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const summaryMonths = 6

type AnalysisRepository interface {
	CountEntries(ctx context.Context, orgID uuid.UUID, query EntryQuery) (int, error)
	CashEntryLines(ctx context.Context, orgID uuid.UUID, period Period) ([]domain.CashEntryLine, error)
	OpenItemLines(ctx context.Context, orgID uuid.UUID, asOf time.Time, accounts []string) ([]domain.OpenItemLine, error)
	MonthlyTotals(ctx context.Context, orgID uuid.UUID, period Period) ([]MonthlyBalance, error)
	DepositsBySession(ctx context.Context, orgID uuid.UUID, asOf time.Time) ([]domain.SessionAmount, error)
	ConsignedGoods(ctx context.Context, orgID uuid.UUID, before time.Time) ([]domain.ConsignedGoods, error)
}

type MonthlyBalance struct {
	Month   time.Time
	Balance domain.AccountBalance
}

type AgingReport struct {
	AsOf                  time.Time
	Receivables, Payables []domain.AgingAccount
	Totals                domain.AgingTotals
}

type MonthRevenue struct {
	Month   time.Time
	Revenue int64
}

func (s *Service) CashFlow(ctx context.Context, actor Actor, period Period) (domain.CashFlow, error) {
	repo := s.Store.Reader()
	book, chart, err := s.ownChart(ctx, repo, actor)
	if err != nil {
		return domain.CashFlow{}, err
	}
	before, err := repo.AccountTotals(ctx, book.OrgID, Period{From: beginningOfTime, To: period.From.AddDate(0, 0, -1)})
	if err != nil {
		return domain.CashFlow{}, err
	}
	lines, err := repo.CashEntryLines(ctx, book.OrgID, period)
	if err != nil {
		return domain.CashFlow{}, err
	}
	return domain.CashFlowOf(chart, domain.CashFlowInput{Beginning: domain.CashBalance(before), Lines: lines}), nil
}

func (s *Service) Aging(ctx context.Context, actor Actor, asOf time.Time) (AgingReport, error) {
	repo := s.Store.Reader()
	book, chart, err := s.ownChart(ctx, repo, actor)
	if err != nil {
		return AgingReport{AsOf: asOf, Receivables: []domain.AgingAccount{}, Payables: []domain.AgingAccount{}}, err
	}
	return agingOf(ctx, repo, book, chart, asOf)
}

func agingOf(ctx context.Context, repo Repository, book Book, chart domain.Chart, asOf time.Time) (AgingReport, error) {
	report := AgingReport{AsOf: asOf, Receivables: []domain.AgingAccount{}, Payables: []domain.AgingAccount{}}
	receivable := domain.ReceivableAccounts(book.Role)
	lines, err := repo.OpenItemLines(ctx, book.OrgID, asOf, append(append([]string{}, receivable...), domain.PayableAccounts(book.Role)...))
	if err != nil {
		return report, err
	}
	names, err := repo.PartnerNames(ctx, book.OrgID)
	if err != nil {
		return report, err
	}
	var receivableLines, payableLines []domain.OpenItemLine
	for _, line := range lines {
		if contains(receivable, line.Account) {
			receivableLines = append(receivableLines, line)
		} else {
			payableLines = append(payableLines, line)
		}
	}
	report.Receivables = namedAging(domain.AgeOpenItems(receivableLines, asOf), chart, names)
	report.Payables = namedAging(domain.AgeOpenItems(payableLines, asOf), chart, names)
	report.Totals = domain.AgingTotalsOf(report.Receivables, report.Payables)
	return report, nil
}

func contains(codes []string, code string) bool {
	for _, candidate := range codes {
		if candidate == code {
			return true
		}
	}
	return false
}

func namedAging(accounts []domain.AgingAccount, chart domain.Chart, partners map[uuid.UUID]string) []domain.AgingAccount {
	for index := range accounts {
		accounts[index].Name = chart.Name(accounts[index].Code)
		for partyIndex := range accounts[index].Parties {
			party := &accounts[index].Parties[partyIndex]
			party.Name = party.Key
			if id, err := uuid.Parse(party.Key); err == nil && party.Kind == domain.PartyPartner {
				party.Name = partners[id]
			}
		}
	}
	return accounts
}

func monthlyIncome(ctx context.Context, repo Repository, book Book, period Period) ([]MonthRevenue, error) {
	rows, err := repo.MonthlyTotals(ctx, book.OrgID, period)
	if err != nil {
		return []MonthRevenue{}, err
	}
	byMonth := map[time.Time][]domain.AccountBalance{}
	for _, row := range rows {
		month := firstOfMonth(row.Month)
		byMonth[month] = append(byMonth[month], row.Balance)
	}
	months := []MonthRevenue{}
	for month := firstOfMonth(period.From); !month.After(period.To); month = month.AddDate(0, 1, 0) {
		months = append(months, MonthRevenue{Month: month, Revenue: domain.IncomeStatementOf(byMonth[month]).TotalRevenue})
	}
	return months, nil
}
