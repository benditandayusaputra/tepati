//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func expectNotFound(t *testing.T, name string, err error) {
	t.Helper()
	if !errors.Is(err, kernel.ErrNotFound) {
		t.Errorf("%s err = %v, want not found", name, err)
	}
}

func TestBR_AKT_13_K51EndpointsHideOtherOrganizations(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.enable(h.store, bookStart)
	h.produceRoti()
	code := h.subaccount(domain.Bank, "BCA usaha")
	h.clock.Set(january.Add(26 * time.Hour))
	assetID, err := h.addOven(time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	h.closeMonth(december)
	_, err = h.ledger.AssetSchedule(h.ctx, h.store, assetID)
	expectNotFound(t, "asset schedule", err)
	_, _, err = h.ledger.MaterialMovements(h.ctx, h.store, h.material("Tepung terigu"))
	expectNotFound(t, "material movements", err)
	expectNotFound(t, "rename", h.ledger.RenameAccount(h.ctx, h.store, domain.CustomAccount{Code: code, Name: "Diambil"}))
	expectNotFound(t, "deactivate", h.ledger.DeactivateAccount(h.ctx, h.store, code))
	expectNotFound(t, "activate", h.ledger.ActivateAccount(h.ctx, h.store, code))
	if err := h.ledger.ReopenPeriod(h.ctx, stepUpSigner(h.store), usecase.ReopenInput{Month: december, Reason: "Coba buka"}); !isRule(err, "PERIOD_NOT_REOPENABLE") {
		t.Fatalf("store reopen err = %v", err)
	}
	view, err := h.ledger.Periods(h.ctx, h.consignor, december)
	if err != nil || !view.IsClosed {
		t.Fatalf("consignor period = %+v %v", view, err)
	}
	if account := h.account(h.consignor, code); account.Name != "BCA usaha" {
		t.Fatalf("consignor subaccount changed: %+v", account)
	}
}

func TestEC_112_UserWithoutOrganizationGetsNotFound(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	guest := usecase.Actor{UserID: h.seed.User("Tamu Tanpa Usaha")}
	_, err := h.ledger.Summary(h.ctx, guest)
	expectNotFound(t, "summary", err)
	_, err = h.ledger.CashFlow(h.ctx, guest, decemberPeriod)
	expectNotFound(t, "cash flow", err)
	_, err = h.ledger.Aging(h.ctx, guest, bookStart)
	expectNotFound(t, "aging", err)
	_, err = h.ledger.Notes(h.ctx, guest, decemberPeriod)
	expectNotFound(t, "notes", err)
	_, err = h.ledger.TaxYear(h.ctx, guest, 2026)
	expectNotFound(t, "tax", err)
	_, err = h.ledger.Periods(h.ctx, guest, december)
	expectNotFound(t, "periods", err)
	_, err = h.ledger.Accounts(h.ctx, guest)
	expectNotFound(t, "accounts", err)
	_, err = h.ledger.AddSubaccount(h.ctx, guest, usecase.SubaccountInput{ParentCode: domain.Bank, Name: "BCA usaha"})
	expectNotFound(t, "add subaccount", err)
	_, err = h.ledger.RecordTaxPayment(h.ctx, guest, usecase.TaxPaymentInput{Month: december, PaidOn: january, Amount: 1, NTPN: testNTPN, CashAccount: domain.Cash})
	expectNotFound(t, "tax payment", err)
}
