package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

type AccountRepository interface {
	CustomAccounts(ctx context.Context, orgID uuid.UUID) ([]domain.CustomAccount, error)
	LastSubaccountSuffix(ctx context.Context, orgID uuid.UUID, parent string) (int, error)
	InsertSubaccount(ctx context.Context, orgID uuid.UUID, account domain.CustomAccount, at time.Time) error
	SaveAccountName(ctx context.Context, orgID uuid.UUID, account domain.CustomAccount, at time.Time) error
	DeactivateSubaccount(ctx context.Context, orgID uuid.UUID, code string, at time.Time) (bool, error)
	ActivateSubaccount(ctx context.Context, orgID uuid.UUID, code string, at time.Time) (bool, error)
}

type AccountView struct {
	domain.ChartAccount
	Balance       int64
	IsCash        bool
	CanDeactivate bool
}

type SubaccountInput struct {
	ParentCode string
	Name       string
}

func chartOf(ctx context.Context, repo Repository, book Book) (domain.Chart, error) {
	custom, err := repo.CustomAccounts(ctx, book.OrgID)
	return domain.ChartOf(book.Role, custom), err
}

func (s *Service) Accounts(ctx context.Context, actor Actor) ([]AccountView, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return []AccountView{}, err
	}
	chart, err := chartOf(ctx, repo, book)
	if err != nil {
		return []AccountView{}, err
	}
	balances, err := allTimeBalances(ctx, repo, book)
	views := make([]AccountView, 0, len(chart.Accounts()))
	for _, account := range chart.Accounts() {
		balance := signedForAccount(account.Code, balances[account.Code])
		views = append(views, AccountView{
			ChartAccount: account, Balance: balance, IsCash: domain.IsCashAccount(account.Code),
			CanDeactivate: !account.IsSystem && account.IsActive && balance == 0,
		})
	}
	return views, err
}

func allTimeBalances(ctx context.Context, repo Repository, book Book) (map[string]int64, error) {
	totals, err := repo.AccountTotals(ctx, book.OrgID, Period{From: beginningOfTime, To: endOfTime})
	nets := make(map[string]int64, len(totals))
	for _, total := range totals {
		nets[total.Code] = total.Net()
	}
	return nets, err
}

func (s *Service) AddSubaccount(ctx context.Context, actor Actor, input SubaccountInput) (string, error) {
	name, err := domain.AccountName(input.Name)
	if err != nil {
		return "", err
	}
	var code string
	err = s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, chart, err := s.ownChart(ctx, repo, actor)
		if err != nil {
			return err
		}
		if parent, found := chart.Find(input.ParentCode); !found || !parent.IsSystem {
			return domain.ErrUnknownAccount
		}
		last, err := repo.LastSubaccountSuffix(ctx, book.OrgID, input.ParentCode)
		if err != nil {
			return err
		}
		if code, err = domain.SubaccountCode(input.ParentCode, last+1); err != nil {
			return err
		}
		account := domain.CustomAccount{Code: code, ParentCode: input.ParentCode, Name: name, IsActive: true}
		return repo.InsertSubaccount(ctx, book.OrgID, account, s.Clock.Now())
	})
	return code, err
}

func (s *Service) ownChart(ctx context.Context, repo Repository, actor Actor) (Book, domain.Chart, error) {
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return Book{}, domain.Chart{}, err
	}
	chart, err := chartOf(ctx, repo, book)
	return book, chart, err
}

func (s *Service) RenameAccount(ctx context.Context, actor Actor, account domain.CustomAccount) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, chart, err := s.ownChart(ctx, repo, actor)
		if err != nil {
			return err
		}
		if _, found := chart.Find(account.Code); !found {
			return kernel.ErrNotFound
		}
		name, err := domain.AccountName(account.Name)
		if err != nil {
			return err
		}
		return repo.SaveAccountName(ctx, book.OrgID, domain.CustomAccount{Code: account.Code, Name: name}, s.Clock.Now())
	})
}

func (s *Service) DeactivateAccount(ctx context.Context, actor Actor, code string) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownSubaccount(ctx, repo, actor, code)
		if err != nil {
			return err
		}
		balances, err := allTimeBalances(ctx, repo, book)
		if err != nil {
			return err
		}
		if balance := signedForAccount(code, balances[code]); balance != 0 {
			return domain.ErrAccountHasBalance.With("saldo", kernel.FormatRupiah(balance))
		}
		return foundOr(repo.DeactivateSubaccount(ctx, book.OrgID, code, s.Clock.Now()))
	})
}

func (s *Service) ActivateAccount(ctx context.Context, actor Actor, code string) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownSubaccount(ctx, repo, actor, code)
		if err != nil {
			return err
		}
		return foundOr(repo.ActivateSubaccount(ctx, book.OrgID, code, s.Clock.Now()))
	})
}

func (s *Service) ownSubaccount(ctx context.Context, repo Repository, actor Actor, code string) (Book, error) {
	book, chart, err := s.ownChart(ctx, repo, actor)
	if err != nil {
		return Book{}, err
	}
	account, found := chart.Find(code)
	if !found {
		return Book{}, kernel.ErrNotFound
	}
	if account.IsSystem {
		return Book{}, domain.ErrSystemAccount
	}
	return book, nil
}

func foundOr(isUpdated bool, err error) error {
	if err == nil && !isUpdated {
		return kernel.ErrNotFound
	}
	return err
}
