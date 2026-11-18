//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	documentdomain "github.com/benditandayusaputra/tepati/api/internal/document/domain"
	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	ledgerdocuments "github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/documents"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func isRule(err error, code string) bool {
	var rule kernel.RuleError
	return errors.As(err, &rule) && rule.Code == code
}

func TestAK_2_CountJournalsForConsignorAndStore(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.enable(h.store, bookStart)
	h.produceRoti()
	h.drop(20)
	h.count(2, 2)
	expectNets(t, h.balances(h.consignor), map[string]int64{
		"1303": 25820, "1305": 0, "1201": 31500, "6101": 4500, "4101": -36000, "5101": 23238, "6102": 2582,
	})
	expectNets(t, h.balances(h.store), map[string]int64{"1101": 36000, "2102": -31500, "4103": -4500, "1305": 0, "1306": 0})
}

func TestAK_3_CorrectionPostsDifferenceJournals(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.enable(h.store, bookStart)
	h.produceRoti()
	h.drop(20)
	countID := h.count(2, 2)
	err := h.counts.Reject(h.ctx, countusecase.Actor(h.consignor), countID, countusecase.RejectInput{
		Reason: "RETURNED_QTY_WRONG", Note: "Retur yang saya terima hanya satu roti.", Proposal: map[string]int64{h.rotiID.String(): 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	signer := disputeusecase.Actor{UserID: h.store.UserID, IsVerified: true, HasFreshStepUp: true}
	page, _, err := h.disputes.List(h.ctx, signer, disputeusecase.Filter{SubjectID: &countID})
	records := page.Items
	if err != nil || len(records) != 1 {
		t.Fatalf("disputes = %d %v", len(records), err)
	}
	if err := h.disputes.Accept(h.ctx, signer, records[0].ID); err != nil {
		t.Fatal(err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"1201": 33250, "6101": 4750, "4101": -38000, "5101": 24529, "6102": 1291})
	expectNets(t, h.balances(h.store), map[string]int64{"1101": 38000, "2102": -33250, "4103": -4750})
}

func TestBR_AKT_14_NoBookMeansNoJournal(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.drop(20)
	h.count(2, 2)
	if _, err := h.ledger.Statements(h.ctx, h.store, usecase.Period{From: bookStart, To: bookStart}); !isRule(err, "LEDGER_NOT_ACTIVE") {
		t.Fatalf("store statements err = %v", err)
	}
	var storeEntries int
	if err := h.pool.QueryRow(h.ctx, "SELECT count(*) FROM journal_entries e JOIN partnerships p ON p.store_org_id = e.organization_id WHERE p.id = $1", h.partnershipID).Scan(&storeEntries); err != nil || storeEntries != 0 {
		t.Fatalf("store entries = %d %v", storeEntries, err)
	}
}

func TestEC_101_AND_EC_102_NegativeFinishedGoodsBlocksClosing(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.drop(20)
	h.clock.Set(bookStart.AddDate(0, 1, 0))
	err := h.ledger.ClosePeriod(h.ctx, h.consignor, bookStart)
	if !isRule(err, "CLOSING_BLOCKED") {
		t.Fatalf("close err = %v", err)
	}
	var rule kernel.RuleError
	errors.As(err, &rule)
	if rule.Params["daftar"] != "stok Roti Manis minus" {
		t.Fatalf("blockers = %q", rule.Params["daftar"])
	}
	h.produceRoti()
	if err := h.ledger.ClosePeriod(h.ctx, h.consignor, bookStart); err != nil {
		t.Fatalf("close after production = %v", err)
	}
}

func TestBR_AKT_06_AND_07_DatabaseGuardsJournals(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	entryID, err := h.ledger.PostQuick(h.ctx, h.consignor, usecase.QuickInput{Type: usecase.QuickCapital, Amount: 100_000, Date: bookStart, Description: "Setor modal", CashAccount: domain.Cash})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.pool.Exec(h.ctx, "UPDATE journal_lines SET debit = debit + 1 WHERE entry_id = $1", entryID); err == nil {
		t.Fatal("posted line changed")
	}
	if _, err := h.pool.Exec(h.ctx, "DELETE FROM journal_entries WHERE id = $1", entryID); err == nil {
		t.Fatal("posted entry deleted")
	}
	tx, err := h.pool.Begin(h.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(h.ctx) }()
	unbalanced := uuid.New()
	_, err = tx.Exec(h.ctx, "INSERT INTO journal_entries (id, organization_id, number, entry_date, kind, confirmation, description, created_at) SELECT $1, organization_id, 'JU-UJI', $2, 'MANUAL', 'SELF_RECORDED', 'Uji', now() FROM journal_entries WHERE id = $3", unbalanced, bookStart, entryID)
	if err == nil {
		_, err = tx.Exec(h.ctx, "INSERT INTO journal_lines (entry_id, line_no, account_code, debit) VALUES ($1, 1, '1101', 100), ($1, 2, '3101', 0)", unbalanced)
	}
	if err == nil {
		err = tx.Commit(h.ctx)
	}
	if err == nil {
		t.Fatal("unbalanced journal committed")
	}
}

func TestBR_AKT_07_ReversalCreatesMirrorOnce(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	entryID, err := h.ledger.PostQuick(h.ctx, h.consignor, usecase.QuickInput{Type: usecase.QuickMoneyOut, Amount: 25_000, Date: bookStart, Description: "Bensin antar", Account: domain.DeliveryExpense, CashAccount: domain.Cash, PartnershipID: &h.partnershipID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.ledger.Reverse(h.ctx, h.consignor, entryID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.ledger.Reverse(h.ctx, h.consignor, entryID); !isRule(err, "JOURNAL_ALREADY_REVERSED") {
		t.Fatalf("second reversal err = %v", err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"6104": 0, "1101": 0})
}

func TestBR_AKT_13_OtherOrganizationGetsNotFound(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.enable(h.store, bookStart)
	entryID, err := h.ledger.PostQuick(h.ctx, h.consignor, usecase.QuickInput{Type: usecase.QuickCapital, Amount: 50_000, Date: bookStart, Description: "Setor modal", CashAccount: domain.Cash})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.ledger.Entry(h.ctx, h.store, entryID); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("store reads consignor entry: %v", err)
	}
	if _, err := h.ledger.Reverse(h.ctx, h.store, entryID); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("store reverses consignor entry: %v", err)
	}
	if _, err := h.ledger.ProductCost(h.ctx, h.store, h.rotiID, 0); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("store reads consignor cost: %v", err)
	}
	notices, err := h.ledger.CheckPrices(h.ctx, h.store, []usecase.PriceItem{{ProductID: h.rotiID, Model: "FIXED_DEPOSIT", Price: 100}})
	if err != nil || len(notices) != 0 {
		t.Fatalf("store sees consignor price warnings: %v %v", notices, err)
	}
}

func TestAK_7_DepreciationPostedOnFirstOfMonth(t *testing.T) {
	start := time.Date(2026, 11, 3, 3, 0, 0, 0, time.UTC)
	h := newLedgerHarness(t, start)
	h.enable(h.consignor, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	_, err := h.ledger.AddAsset(h.ctx, h.consignor, usecase.AssetInput{Name: "Oven", PaidFrom: "CASH", Asset: domain.Asset{
		Account: "1503", Cost: 6_000_000, UsefulMonths: 48, Method: domain.MethodStraightLine, AcquiredOn: time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC),
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []time.Time{time.Date(2026, 11, 30, 17, 30, 0, 0, time.UTC), time.Date(2026, 12, 31, 17, 30, 0, 0, time.UTC)} {
		h.clock.Set(run)
		if err := h.ledger.RunDepreciation(h.ctx, "Asia/Jakarta"); err != nil {
			t.Fatal(err)
		}
	}
	assets, err := h.ledger.Assets(h.ctx, h.consignor)
	if err != nil || len(assets) != 1 || assets[0].BookValue != 5_750_000 {
		t.Fatalf("assets = %+v %v", assets, err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"6108": 250_000, "1509": -250_000})
}

func TestBR_AKT_35_StatementIssuedAsNumberedEffectiveDocument(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	docs := testkit.NewDocuments(t, h.pool, h.clock)
	h.ledger.Publisher = ledgerdocuments.Publisher{Service: docs}
	signer := usecase.Signer{UserID: h.consignor.UserID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: "PASSWORD"}
	period := usecase.Period{From: bookStart, To: bookStart.AddDate(0, 1, -1)}
	documentID, err := h.ledger.IssueStatement(h.ctx, signer, usecase.StatementInput{Period: period})
	if err != nil {
		t.Fatal(err)
	}
	view, err := docs.Get(h.ctx, documentusecase.Actor{UserID: h.consignor.UserID}, documentID)
	if err != nil || view.Record.Status != documentdomain.StatusEffective || view.Record.Number[:3] != "LK-" {
		t.Fatalf("statement = %+v %v", view.Record, err)
	}
	if _, err := docs.Get(h.ctx, documentusecase.Actor{UserID: h.store.UserID}, documentID); !errors.Is(err, documentdomain.ErrNotFound) && !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("store reads statement: %v", err)
	}
	if _, err := h.ledger.IssueStatement(h.ctx, usecase.Signer{UserID: h.consignor.UserID, IsVerified: true}, usecase.StatementInput{Period: period}); err == nil {
		t.Fatal("statement issued without step-up")
	}
}
