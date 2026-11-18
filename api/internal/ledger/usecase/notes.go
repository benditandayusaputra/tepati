package usecase

import (
	"context"
	"sort"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

type notesLoader func(ctx context.Context, repo Repository, book Book, period Period, input *domain.NotesInput) error

var roleNotesLoaders = map[domain.Role]notesLoader{
	domain.RoleConsignor: loadStoreInventory,
	domain.RoleStore:     loadConsignedGoods,
	domain.RoleJastiper:  loadDeposits,
}

func (s *Service) Notes(ctx context.Context, actor Actor, period Period) (domain.Notes, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return domain.Notes{}, err
	}
	return s.notesOf(ctx, repo, book, period)
}

func (s *Service) notesOf(ctx context.Context, repo Repository, book Book, period Period) (domain.Notes, error) {
	chart, err := chartOf(ctx, repo, book)
	if err != nil {
		return domain.Notes{}, err
	}
	ranges := []Period{{From: beginningOfTime, To: period.From.AddDate(0, 0, -1)}, period, {From: beginningOfTime, To: period.To}}
	balances, err := namedTotals(ctx, repo, book, chart, ranges)
	if err != nil {
		return domain.Notes{}, err
	}
	aging, err := agingOf(ctx, repo, book, chart, period.To)
	if err != nil {
		return domain.Notes{}, err
	}
	confirmed, total, err := repo.RevenueSplit(ctx, book.OrgID, period)
	if err != nil {
		return domain.Notes{}, err
	}
	input := domain.NotesInput{
		Book:  domain.NotesBook{Name: book.Name, Address: book.Address, TaxpayerForm: book.TaxpayerForm, Method: book.Method, Role: book.Role, StartedOn: book.StartedOn},
		Chart: chart, Before: balances[0], InPeriod: balances[1], ToDate: balances[2],
		Receivables: aging.Receivables, Payables: aging.Payables, ConfirmedRatio: domain.ConfirmedRatioPerMille(confirmed, total),
	}
	if loader, found := roleNotesLoaders[book.Role]; found {
		err = loader(ctx, repo, book, period, &input)
	}
	return domain.NotesOf(input), err
}

func loadStoreInventory(ctx context.Context, repo Repository, book Book, period Period, input *domain.NotesInput) error {
	totals, err := repo.PartnerTotals(ctx, book.OrgID, Period{From: beginningOfTime, To: period.To})
	if err != nil {
		return err
	}
	names, err := repo.PartnerNames(ctx, book.OrgID)
	for partnershipID, accounts := range totals {
		if amount := rolledUp(accounts)[domain.GoodsAtStores]; amount != 0 {
			input.StoreInventory = append(input.StoreInventory, domain.PartnerAmount{Name: names[partnershipID], Amount: amount})
		}
	}
	sort.Slice(input.StoreInventory, func(i, j int) bool { return input.StoreInventory[i].Name < input.StoreInventory[j].Name })
	return err
}

func loadConsignedGoods(ctx context.Context, repo Repository, book Book, period Period, input *domain.NotesInput) error {
	before := time.Date(period.To.Year(), period.To.Month(), period.To.Day()+1, 0, 0, 0, 0, book.Zone)
	goods, err := repo.ConsignedGoods(ctx, book.OrgID, before)
	input.Consigned = goods
	return err
}

func loadDeposits(ctx context.Context, repo Repository, book Book, period Period, input *domain.NotesInput) error {
	deposits, err := repo.DepositsBySession(ctx, book.OrgID, period.To)
	input.Deposits = deposits
	return err
}
