//go:build integration

package usecase_test

import (
	"errors"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func isInvalid(err error, code string) bool {
	var invalid kernel.ValidationError
	return errors.As(err, &invalid) && len(invalid.Fields) > 0 && invalid.Fields[0].Code == code
}

func (h *ledgerHarness) subaccount(parent, name string) string {
	h.t.Helper()
	code, err := h.ledger.AddSubaccount(h.ctx, h.consignor, usecase.SubaccountInput{ParentCode: parent, Name: name})
	if err != nil {
		h.t.Fatalf("add subaccount: %v", err)
	}
	return code
}

func (h *ledgerHarness) account(actor usecase.Actor, code string) usecase.AccountView {
	h.t.Helper()
	accounts, err := h.ledger.Accounts(h.ctx, actor)
	if err != nil {
		h.t.Fatalf("accounts: %v", err)
	}
	for _, account := range accounts {
		if account.Code == code {
			return account
		}
	}
	h.t.Fatalf("account %s missing", code)
	return usecase.AccountView{}
}

func TestFR_AKT_03_SubaccountInQuickTransactionAndReports(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	if code := h.subaccount(domain.Bank, "BCA usaha"); code != "1102.01" {
		t.Fatalf("first code = %s", code)
	}
	if code := h.subaccount(domain.Bank, "GoPay"); code != "1102.02" {
		t.Fatalf("second code = %s", code)
	}
	h.capital(h.consignor, "1102.01", 800_000)
	trial, err := h.ledger.TrialBalance(h.ctx, h.consignor, usecase.Period{From: bookStart, To: bookStart})
	if err != nil || len(trial.Rows) != 2 || trial.Rows[0].Code != "1102.01" || trial.Rows[0].Name != "BCA usaha" {
		t.Fatalf("trial = %+v %v", trial, err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"1102.01": 800_000, "3101": -800_000})
	bca := h.account(h.consignor, "1102.01")
	if bca.Balance != 800_000 || !bca.IsCash || bca.CanDeactivate || bca.Group != domain.GroupCurrentAsset {
		t.Fatalf("bca = %+v", bca)
	}
	opening, rows, err := h.ledger.Ledger(h.ctx, h.consignor, domain.Bank, usecase.Period{From: bookStart, To: bookStart})
	if err != nil || opening != 0 || len(rows) != 1 || rows[0].Balance != 800_000 {
		t.Fatalf("parent ledger = %d %+v %v", opening, rows, err)
	}
	if _, err := h.ledger.AddSubaccount(h.ctx, h.consignor, usecase.SubaccountInput{ParentCode: "1102.01", Name: "Anak subakun"}); !isInvalid(err, "ACCOUNT_UNKNOWN") {
		t.Fatalf("nested subaccount err = %v", err)
	}
}

func TestBR_AKT_02_DeactivateNeedsZeroBalanceAndBlocksNewJournals(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	code := h.subaccount(domain.Bank, "BCA usaha")
	h.capital(h.consignor, code, 100_000)
	if err := h.ledger.DeactivateAccount(h.ctx, h.consignor, code); !isRule(err, "ACCOUNT_HAS_BALANCE") {
		t.Fatalf("deactivate with balance err = %v", err)
	}
	transfer := usecase.QuickInput{Type: usecase.QuickTransfer, Amount: 100_000, Date: bookStart, Description: "Pindah ke kas", CashAccount: code, TargetAccount: domain.Cash}
	if _, err := h.ledger.PostQuick(h.ctx, h.consignor, transfer); err != nil {
		t.Fatal(err)
	}
	if err := h.ledger.DeactivateAccount(h.ctx, h.consignor, code); err != nil {
		t.Fatalf("deactivate = %v", err)
	}
	if _, err := h.ledger.PostQuick(h.ctx, h.consignor, usecase.QuickInput{Type: usecase.QuickCapital, Amount: 1, Date: bookStart, Description: "Modal", CashAccount: code}); !isInvalid(err, "ACCOUNT_INACTIVE") {
		t.Fatalf("post to inactive err = %v", err)
	}
	if account := h.account(h.consignor, code); account.IsActive || account.Balance != 0 {
		t.Fatalf("inactive = %+v", account)
	}
	if err := h.ledger.ActivateAccount(h.ctx, h.consignor, code); err != nil {
		t.Fatalf("activate = %v", err)
	}
	h.capital(h.consignor, code, 1)
}

func TestBR_AKT_01_SystemAccountRenameOnly(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	if err := h.ledger.RenameAccount(h.ctx, h.consignor, domain.CustomAccount{Code: domain.Bank, Name: "Rekening usaha"}); err != nil {
		t.Fatalf("rename = %v", err)
	}
	bank := h.account(h.consignor, domain.Bank)
	if bank.Name != "Rekening usaha" || bank.DefaultName != "Bank dan dompet digital" || !bank.IsSystem || !bank.IsActive {
		t.Fatalf("bank = %+v", bank)
	}
	if err := h.ledger.DeactivateAccount(h.ctx, h.consignor, domain.Bank); !isRule(err, "ACCOUNT_SYSTEM") {
		t.Fatalf("deactivate system err = %v", err)
	}
	if err := h.ledger.RenameAccount(h.ctx, h.consignor, domain.CustomAccount{Code: domain.PayableToConsignor, Name: "Tidak ada"}); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("rename outside chart err = %v", err)
	}
	if err := h.ledger.RenameAccount(h.ctx, h.consignor, domain.CustomAccount{Code: domain.Bank, Name: "B"}); !isInvalid(err, "ACCOUNT_NAME_LENGTH") {
		t.Fatalf("short name err = %v", err)
	}
}
