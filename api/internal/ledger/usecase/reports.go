package usecase

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	entriesPageSize    = 20
	entriesExportLimit = 5000
)

var (
	ErrClosingBlocked = kernel.Rule("CLOSING_BLOCKED")
	beginningOfTime   = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	endOfTime         = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)
)

type ReportRepository interface {
	Entries(ctx context.Context, orgID uuid.UUID, query EntryQuery) ([]EntryRecord, error)
	Entry(ctx context.Context, orgID, entryID uuid.UUID) (EntryView, error)
	AccountTotals(ctx context.Context, orgID uuid.UUID, period Period) ([]domain.AccountBalance, error)
	RevenueSplit(ctx context.Context, orgID uuid.UUID, period Period) (confirmed, total int64, err error)
	AccountLedger(ctx context.Context, orgID uuid.UUID, account string, period Period) ([]LedgerRow, error)
	PartnerTotals(ctx context.Context, orgID uuid.UUID, period Period) (map[uuid.UUID]map[string]int64, error)
	PartnerNames(ctx context.Context, orgID uuid.UUID) (map[uuid.UUID]string, error)
}

type Period struct {
	From time.Time
	To   time.Time
}

type EntryQuery struct {
	Period Period
	Text   string
	Limit  int
	Offset int
}

type EntryPageInput struct {
	Period Period
	Text   string
	Page   int
	Size   int
}

type EntryPage struct {
	Entries []EntryRecord
	Total   int
	Page    int
	Size    int
}

type EntryView struct {
	EntryRecord
	IsReversed bool
}

type LedgerRow struct {
	EntryID     uuid.UUID
	Number      string
	Date        time.Time
	Description string
	Debit       int64
	Credit      int64
	Balance     int64
}

func (s *Service) Entries(ctx context.Context, actor Actor, input EntryPageInput) (EntryPage, error) {
	page := EntryPage{Entries: []EntryRecord{}, Page: max(1, input.Page), Size: input.Size}
	if page.Size < 1 || page.Size > entriesExportLimit {
		page.Size = entriesPageSize
	}
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return page, err
	}
	query := EntryQuery{Period: input.Period, Text: strings.TrimSpace(input.Text), Limit: page.Size, Offset: (page.Page - 1) * page.Size}
	if page.Total, err = repo.CountEntries(ctx, book.OrgID, query); err != nil {
		return page, err
	}
	page.Entries, err = repo.Entries(ctx, book.OrgID, query)
	return page, err
}

func (s *Service) Entry(ctx context.Context, actor Actor, entryID uuid.UUID) (EntryView, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return EntryView{}, err
	}
	return repo.Entry(ctx, book.OrgID, entryID)
}

func (s *Service) Ledger(ctx context.Context, actor Actor, account string, period Period) (int64, []LedgerRow, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return 0, nil, err
	}
	opening, err := accountNet(ctx, repo, book.OrgID, account, Period{From: beginningOfTime, To: period.From.AddDate(0, 0, -1)})
	if err != nil {
		return 0, nil, err
	}
	rows, err := repo.AccountLedger(ctx, book.OrgID, account, period)
	balance := opening
	for index := range rows {
		balance += signedForAccount(account, rows[index].Debit-rows[index].Credit)
		rows[index].Balance = balance
	}
	return opening, rows, err
}

func accountNet(ctx context.Context, repo Repository, orgID uuid.UUID, account string, period Period) (int64, error) {
	totals, err := repo.AccountTotals(ctx, orgID, period)
	var net int64
	for _, total := range totals {
		if domain.BelongsTo(total.Code, account) {
			net += total.Net()
		}
	}
	return signedForAccount(account, net), err
}

func signedForAccount(account string, net int64) int64 {
	if domain.IsDebitNormal(account) {
		return net
	}
	return -net
}

type Statements struct {
	Book           Book
	Period         Period
	Trial          domain.TrialBalance
	Income         domain.IncomeStatement
	Position       domain.FinancialPosition
	ConfirmedRatio int64
	EntryCount     int
}

func (s *Service) Statements(ctx context.Context, actor Actor, period Period) (Statements, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return Statements{}, err
	}
	return s.statementsOf(ctx, repo, book, period)
}

func (s *Service) statementsOf(ctx context.Context, repo Repository, book Book, period Period) (Statements, error) {
	chart, err := chartOf(ctx, repo, book)
	if err != nil {
		return Statements{}, err
	}
	yearStart := time.Date(period.To.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
	ranges := []Period{period, {From: beginningOfTime, To: period.To}, {From: yearStart, To: period.To}}
	balances, err := namedTotals(ctx, repo, book, chart, ranges)
	if err != nil {
		return Statements{}, err
	}
	confirmed, total, err := repo.RevenueSplit(ctx, book.OrgID, period)
	if err != nil {
		return Statements{}, err
	}
	count, err := repo.CountEntries(ctx, book.OrgID, EntryQuery{Period: period})
	inPeriod, toDate, thisYear := balances[0], balances[1], balances[2]
	return Statements{
		Book: book, Period: period, Trial: domain.TrialBalanceOf(toDate), Income: domain.IncomeStatementOf(inPeriod),
		Position:       domain.FinancialPositionOf(toDate, domain.IncomeStatementOf(thisYear).NetProfit),
		ConfirmedRatio: domain.ConfirmedRatioPerMille(confirmed, total), EntryCount: count,
	}, err
}

func namedTotals(ctx context.Context, repo Repository, book Book, chart domain.Chart, periods []Period) ([][]domain.AccountBalance, error) {
	results := make([][]domain.AccountBalance, 0, len(periods))
	for _, period := range periods {
		balances, err := repo.AccountTotals(ctx, book.OrgID, period)
		if err != nil {
			return nil, err
		}
		results = append(results, chart.Named(balances))
	}
	return results, nil
}

func (s *Service) TrialBalance(ctx context.Context, actor Actor, period Period) (domain.TrialBalance, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return domain.TrialBalance{}, err
	}
	chart, err := chartOf(ctx, repo, book)
	if err != nil {
		return domain.TrialBalance{}, err
	}
	balances, err := repo.AccountTotals(ctx, book.OrgID, period)
	return domain.TrialBalanceOf(chart.Named(balances)), err
}

type PartnerProfit struct {
	PartnershipID uuid.UUID
	Name          string
	Sales         int64
	Commission    int64
	COGS          int64
	Unsold        int64
	Shrinkage     int64
	Compensation  int64
	Delivery      int64
	Profit        int64
	MarginPermil  int64
}

type PartnerReport struct {
	Partners []PartnerProfit
	Total    PartnerProfit
}

func (s *Service) PartnerProfits(ctx context.Context, actor Actor, period Period) (PartnerReport, error) {
	report := PartnerReport{Partners: []PartnerProfit{}}
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return report, err
	}
	totals, err := repo.PartnerTotals(ctx, book.OrgID, period)
	if err != nil {
		return report, err
	}
	names, err := repo.PartnerNames(ctx, book.OrgID)
	for partnershipID, accounts := range totals {
		profit := profitOf(rolledUp(accounts))
		profit.PartnershipID, profit.Name = partnershipID, names[partnershipID]
		report.Partners = append(report.Partners, profit)
		report.Total = report.Total.plus(profit)
	}
	sort.Slice(report.Partners, func(i, j int) bool {
		left, right := report.Partners[i], report.Partners[j]
		if left.Sales != right.Sales {
			return left.Sales > right.Sales
		}
		return left.Name < right.Name
	})
	report.Total.MarginPermil = domain.ConfirmedRatioPerMille(report.Total.Profit, report.Total.Sales)
	return report, err
}

func rolledUp(accounts map[string]int64) map[string]int64 {
	parents := make(map[string]int64, len(accounts))
	for code, net := range accounts {
		parents[domain.ParentCode(code)] += net
	}
	return parents
}

func profitOf(accounts map[string]int64) PartnerProfit {
	profit := PartnerProfit{
		Sales: -accounts[domain.ConsignmentSales], Commission: accounts[domain.StoreCommission], COGS: accounts[domain.COGS],
		Unsold: accounts[domain.UnsoldExpense], Shrinkage: accounts[domain.ShrinkageExpense],
		Compensation: -accounts[domain.CompensationIncome], Delivery: accounts[domain.DeliveryExpense],
	}
	profit.Profit = profit.Sales - profit.Commission - profit.COGS - profit.Unsold - profit.Shrinkage - profit.Delivery + profit.Compensation
	profit.MarginPermil = domain.ConfirmedRatioPerMille(profit.Profit, profit.Sales)
	return profit
}

func (p PartnerProfit) plus(other PartnerProfit) PartnerProfit {
	return PartnerProfit{
		Sales: p.Sales + other.Sales, Commission: p.Commission + other.Commission, COGS: p.COGS + other.COGS,
		Unsold: p.Unsold + other.Unsold, Shrinkage: p.Shrinkage + other.Shrinkage,
		Compensation: p.Compensation + other.Compensation, Delivery: p.Delivery + other.Delivery, Profit: p.Profit + other.Profit,
	}
}
