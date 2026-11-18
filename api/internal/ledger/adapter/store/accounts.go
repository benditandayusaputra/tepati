package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) CustomAccounts(ctx context.Context, orgID uuid.UUID) ([]domain.CustomAccount, error) {
	rows, err := r.queries.CustomAccounts(ctx, orgID)
	accounts := make([]domain.CustomAccount, 0, len(rows))
	for _, row := range rows {
		account := domain.CustomAccount{Code: row.Code, Name: row.Name, IsActive: row.IsActive}
		if row.ParentCode != nil {
			account.ParentCode = *row.ParentCode
		}
		accounts = append(accounts, account)
	}
	return accounts, wrap(err, "list custom accounts")
}

func (r repository) LastSubaccountSuffix(ctx context.Context, orgID uuid.UUID, parent string) (int, error) {
	suffix, err := r.queries.LastSubaccountSuffix(ctx, ledgerdb.LastSubaccountSuffixParams{OrganizationID: orgID, ParentCode: parent})
	return int(suffix), wrap(err, "last subaccount suffix")
}

func (r repository) InsertSubaccount(ctx context.Context, orgID uuid.UUID, account domain.CustomAccount, at time.Time) error {
	err := r.queries.InsertSubaccount(ctx, ledgerdb.InsertSubaccountParams{
		OrganizationID: orgID, Code: account.Code, ParentCode: account.ParentCode, Name: account.Name, CreatedAt: at,
	})
	if database.IsUniqueViolation(err, "ledger_accounts_pkey") {
		return kernel.Rule("ACCOUNT_CODE_TAKEN")
	}
	return wrap(err, "insert subaccount")
}

func (r repository) SaveAccountName(ctx context.Context, orgID uuid.UUID, account domain.CustomAccount, at time.Time) error {
	err := r.queries.SaveAccountName(ctx, ledgerdb.SaveAccountNameParams{OrganizationID: orgID, Code: account.Code, Name: account.Name, UpdatedAt: at})
	return wrap(err, "save account name")
}

func (r repository) DeactivateSubaccount(ctx context.Context, orgID uuid.UUID, code string, at time.Time) (bool, error) {
	count, err := r.queries.DeactivateSubaccount(ctx, ledgerdb.DeactivateSubaccountParams{OrganizationID: orgID, Code: code, UpdatedAt: at})
	return count > 0, wrap(err, "deactivate subaccount")
}

func (r repository) ActivateSubaccount(ctx context.Context, orgID uuid.UUID, code string, at time.Time) (bool, error) {
	count, err := r.queries.ActivateSubaccount(ctx, ledgerdb.ActivateSubaccountParams{OrganizationID: orgID, Code: code, UpdatedAt: at})
	return count > 0, wrap(err, "activate subaccount")
}
