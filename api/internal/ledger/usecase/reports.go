package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

var (
	ErrClosingBlocked = kernel.Rule("CLOSING_BLOCKED")
	beginningOfTime   = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
)

type ReportRepository interface {
	Entries(ctx context.Context, orgID uuid.UUID, period Period) ([]EntryRecord, error)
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

func (s *Service) Entries(ctx context.Context, actor Actor, period Period) ([]EntryRecord, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return nil, err
	}
	return repo.Entries(ctx, book.OrgID, period)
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
	for _, total := range totals {
		if total.Code == account {
			return signedForAccount(account, total.Net()), err
		}
	}
	return 0, err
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
	inPeriod, err := named(repo.AccountTotals(ctx, book.OrgID, period))
	if err != nil {
		return Statements{}, err
	}
	toDate, err := named(repo.AccountTotals(ctx, book.OrgID, Period{From: beginningOfTime, To: period.To}))
	if err != nil {
		return Statements{}, err
	}
	yearStart := time.Date(period.To.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
	thisYear, err := named(repo.AccountTotals(ctx, book.OrgID, Period{From: yearStart, To: period.To}))
	if err != nil {
		return Statements{}, err
	}
	confirmed, total, err := repo.RevenueSplit(ctx, book.OrgID, period)
	if err != nil {
		return Statements{}, err
	}
	entries, err := repo.Entries(ctx, book.OrgID, period)
	return Statements{
		Book: book, Period: period, Trial: domain.TrialBalanceOf(toDate), Income: domain.IncomeStatementOf(inPeriod),
		Position:       domain.FinancialPositionOf(toDate, domain.IncomeStatementOf(thisYear).NetProfit),
		ConfirmedRatio: domain.ConfirmedRatioPerMille(confirmed, total), EntryCount: len(entries),
	}, err
}

func named(balances []domain.AccountBalance, err error) ([]domain.AccountBalance, error) {
	for index := range balances {
		if account, found := domain.AccountByCode(balances[index].Code); found {
			balances[index].Name = account.Name
		}
	}
	return balances, err
}

func (s *Service) TrialBalance(ctx context.Context, actor Actor, period Period) (domain.TrialBalance, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return domain.TrialBalance{}, err
	}
	balances, err := named(repo.AccountTotals(ctx, book.OrgID, period))
	return domain.TrialBalanceOf(balances), err
}

type PartnerProfit struct {
	PartnershipID uuid.UUID
	Name          string
	Sales         int64
	Profit        int64
	MarginPermil  int64
}

var partnerProfitSigns = map[string]int64{
	domain.ConsignmentSales: -1, domain.StoreCommission: -1, domain.COGS: -1, domain.UnsoldExpense: -1,
	domain.ShrinkageExpense: -1, domain.CompensationIncome: -1, domain.DeliveryExpense: -1,
}

func (s *Service) PartnerProfits(ctx context.Context, actor Actor, period Period) ([]PartnerProfit, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return nil, err
	}
	totals, err := repo.PartnerTotals(ctx, book.OrgID, period)
	if err != nil {
		return nil, err
	}
	names, err := repo.PartnerNames(ctx, book.OrgID)
	profits := make([]PartnerProfit, 0, len(totals))
	for partnershipID, accounts := range totals {
		profit := PartnerProfit{PartnershipID: partnershipID, Name: names[partnershipID], Sales: -accounts[domain.ConsignmentSales]}
		for account, sign := range partnerProfitSigns {
			profit.Profit += sign * accounts[account]
		}
		profit.MarginPermil = domain.ConfirmedRatioPerMille(profit.Profit, profit.Sales)
		profits = append(profits, profit)
	}
	return profits, err
}

func (s *Service) ClosePeriod(ctx context.Context, actor Actor, month time.Time) error {
	month = firstOfMonth(month)
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownBook(ctx, repo, actor)
		if err != nil {
			return err
		}
		blockers, err := s.closingBlockers(ctx, repo, book, month)
		if err != nil {
			return err
		}
		if len(blockers) > 0 {
			return ErrClosingBlocked.With("daftar", strings.Join(blockers, ", "))
		}
		return repo.InsertPeriod(ctx, book.OrgID, month, actor.UserID, s.Clock.Now())
	})
}

func (s *Service) closingBlockers(ctx context.Context, repo Repository, book Book, month time.Time) ([]string, error) {
	blockers := []string{}
	if !month.Before(firstOfMonth(localDate(s.Clock.Now(), book.Zone))) {
		blockers = append(blockers, "bulan belum berakhir")
	}
	negative, err := repo.NegativeProducts(ctx, book.OrgID)
	if err != nil {
		return nil, err
	}
	for _, name := range negative {
		blockers = append(blockers, "stok "+name+" minus")
	}
	assets, err := repo.Assets(ctx, book.OrgID)
	if err != nil {
		return nil, err
	}
	posted, err := repo.DepreciationPosted(ctx, book.OrgID, monthEnd(month))
	if !posted && !depreciationJournal(assets, month).IsEmpty() {
		blockers = append(blockers, "penyusutan belum diposting")
	}
	return blockers, err
}
