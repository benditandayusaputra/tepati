package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func (r repository) CountEntries(ctx context.Context, orgID uuid.UUID, query usecase.EntryQuery) (int, error) {
	count, err := r.queries.CountEntries(ctx, ledgerdb.CountEntriesParams{
		OrganizationID: orgID, FromDate: query.Period.From, ToDate: query.Period.To, Query: query.Text,
	})
	return int(count), wrap(err, "count entries")
}

func (r repository) CashEntryLines(ctx context.Context, orgID uuid.UUID, period usecase.Period) ([]domain.CashEntryLine, error) {
	rows, err := r.queries.CashEntryLines(ctx, ledgerdb.CashEntryLinesParams{
		OrganizationID: orgID, FromDate: period.From, ToDate: period.To, CashAccounts: domain.CashAccounts(),
	})
	lines := make([]domain.CashEntryLine, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, domain.CashEntryLine{EntryID: row.EntryID.String(), Kind: row.Kind, Account: row.AccountCode, Debit: row.Debit, Credit: row.Credit})
	}
	return lines, wrap(err, "cash entry lines")
}

func (r repository) OpenItemLines(ctx context.Context, orgID uuid.UUID, asOf time.Time, accounts []string) ([]domain.OpenItemLine, error) {
	rows, err := r.queries.OpenItemLines(ctx, ledgerdb.OpenItemLinesParams{OrganizationID: orgID, AsOf: asOf, Accounts: accounts})
	lines := make([]domain.OpenItemLine, 0, len(rows))
	for _, row := range rows {
		source := domain.PartySource{Account: row.AccountCode, SourceType: row.SourceType, SourceNumber: row.SourceNumber}
		if row.PartnershipID != nil {
			source.PartnershipID = row.PartnershipID.String()
		}
		key, kind := domain.PartyOf(source)
		lines = append(lines, domain.OpenItemLine{
			Account: row.AccountCode, PartyKey: key, PartyKind: kind, Date: row.EntryDate, Debit: row.Debit, Credit: row.Credit,
		})
	}
	return lines, wrap(err, "open item lines")
}

func (r repository) MonthlyTotals(ctx context.Context, orgID uuid.UUID, period usecase.Period) ([]usecase.MonthlyBalance, error) {
	rows, err := r.queries.MonthlyAccountTotals(ctx, ledgerdb.MonthlyAccountTotalsParams{OrganizationID: orgID, FromDate: period.From, ToDate: period.To})
	balances := make([]usecase.MonthlyBalance, 0, len(rows))
	for _, row := range rows {
		balances = append(balances, usecase.MonthlyBalance{
			Month: row.Month, Balance: domain.AccountBalance{Code: row.AccountCode, Debit: row.Debit, Credit: row.Credit},
		})
	}
	return balances, wrap(err, "monthly account totals")
}

func (r repository) DepositsBySession(ctx context.Context, orgID uuid.UUID, asOf time.Time) ([]domain.SessionAmount, error) {
	rows, err := r.queries.DepositsBySession(ctx, ledgerdb.DepositsBySessionParams{OrganizationID: orgID, AsOf: asOf})
	sessions := make([]domain.SessionAmount, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, domain.SessionAmount(row))
	}
	return sessions, wrap(err, "deposits by session")
}

func (r repository) ConsignedGoods(ctx context.Context, orgID uuid.UUID, before time.Time) ([]domain.ConsignedGoods, error) {
	rows, err := r.queries.ConsignedGoods(ctx, ledgerdb.ConsignedGoodsParams{OrganizationID: orgID, BeforeAt: before})
	goods := make([]domain.ConsignedGoods, 0, len(rows))
	for _, row := range rows {
		goods = append(goods, domain.ConsignedGoods(row))
	}
	return goods, wrap(err, "consigned goods")
}
