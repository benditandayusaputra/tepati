//go:build integration

package usecase_test

import (
	"testing"
	"time"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

var (
	december = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	january  = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
)

func (h *ledgerHarness) capitalOn(date time.Time) error {
	_, err := h.ledger.PostQuick(h.ctx, h.consignor, usecase.QuickInput{Type: usecase.QuickCapital, Amount: 10_000, Date: date, Description: "Setor modal", CashAccount: domain.Cash})
	return err
}

func (h *ledgerHarness) closeMonth(month time.Time) {
	h.t.Helper()
	if err := h.ledger.ClosePeriod(h.ctx, h.consignor, month); err != nil {
		h.t.Fatalf("close %s: %v", month.Format("2006-01"), err)
	}
}

func TestBR_AKT_37_ChecklistWarnsInTransitAndOpenDisputes(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.produceRoti()
	transit := h.drop(10)
	h.drop(10)
	countID := h.count(2, 2)
	reject := countusecase.RejectInput{Reason: "RETURNED_QTY_WRONG", Note: "Retur yang saya terima hanya satu roti.", Proposal: map[string]int64{h.rotiID.String(): 1}}
	if err := h.counts.Reject(h.ctx, countusecase.Actor(h.consignor), countID, reject); err != nil {
		t.Fatal(err)
	}
	if _, err := h.pool.Exec(h.ctx, "UPDATE drops SET status = 'IN_TRANSIT' WHERE id = $1", transit); err != nil {
		t.Fatal(err)
	}
	h.clock.Set(january.Add(26 * time.Hour))
	view, err := h.ledger.Periods(h.ctx, h.consignor, time.Time{})
	if err != nil || !view.Month.Equal(december) || !view.CanClose || view.IsClosed || view.LastClosed != nil {
		t.Fatalf("view = %+v %v", view, err)
	}
	transitCheck, disputeCheck := view.Checklist[4], view.Checklist[5]
	if transitCheck.IsPassed || transitCheck.Count != 1 || disputeCheck.IsPassed || disputeCheck.Count != 1 {
		t.Fatalf("warnings = %+v %+v", transitCheck, disputeCheck)
	}
	h.closeMonth(december)
}

func TestBR_AKT_38_ReopenLastClosedWritesAuditAndUnlocksPosting(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.clock.Set(january.Add(26 * time.Hour))
	h.closeMonth(december)
	backdated := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	if err := h.capitalOn(backdated); !isRule(err, "PERIOD_LOCKED") {
		t.Fatalf("locked err = %v", err)
	}
	if err := h.ledger.ReopenPeriod(h.ctx, stepUpSigner(h.consignor), usecase.ReopenInput{Month: december, Reason: "Salah catat tanggal pembelian"}); err != nil {
		t.Fatalf("reopen = %v", err)
	}
	if err := h.capitalOn(backdated); err != nil {
		t.Fatalf("post after reopen = %v", err)
	}
	var month, reason string
	err := h.pool.QueryRow(h.ctx, "SELECT metadata->>'month', metadata->>'reason' FROM audit_logs WHERE action = 'LEDGER_PERIOD_REOPENED' AND actor_id = $1", h.consignor.UserID).Scan(&month, &reason)
	if err != nil || month != "2026-12" || reason != "Salah catat tanggal pembelian" {
		t.Fatalf("audit = %s %s %v", month, reason, err)
	}
	view, err := h.ledger.Periods(h.ctx, h.consignor, december)
	if err != nil || view.IsClosed || view.LastClosed != nil || len(view.Periods) != 1 || view.Periods[0].ReopenReason != reason {
		t.Fatalf("view = %+v %v", view, err)
	}
}

func TestBR_AKT_38_OnlyLastClosedReopens(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.clock.Set(time.Date(2027, 2, 2, 3, 0, 0, 0, time.UTC))
	h.closeMonth(december)
	h.closeMonth(january)
	signer := stepUpSigner(h.consignor)
	if err := h.ledger.ReopenPeriod(h.ctx, signer, usecase.ReopenInput{Month: december, Reason: "Salah catat"}); !isRule(err, "PERIOD_NOT_REOPENABLE") {
		t.Fatalf("reopen older err = %v", err)
	}
	if err := h.ledger.ReopenPeriod(h.ctx, signer, usecase.ReopenInput{Month: january, Reason: "Salah catat"}); err != nil {
		t.Fatalf("reopen last = %v", err)
	}
	view, err := h.ledger.Periods(h.ctx, h.consignor, january)
	if err != nil || view.LastClosed == nil || !view.LastClosed.Equal(december) {
		t.Fatalf("last closed = %+v %v", view.LastClosed, err)
	}
	if err := h.ledger.ReopenPeriod(h.ctx, signer, usecase.ReopenInput{Month: december, Reason: "Salah catat"}); err != nil {
		t.Fatalf("reopen december next = %v", err)
	}
}

func TestBR_AKT_38_ReopenNeedsStepUp(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.clock.Set(january.Add(26 * time.Hour))
	h.closeMonth(december)
	if err := h.ledger.ReopenPeriod(h.ctx, usecase.Signer{UserID: h.consignor.UserID, IsVerified: true}, usecase.ReopenInput{Month: december, Reason: "Salah catat"}); !isRule(err, "STEP_UP_REQUIRED") {
		t.Fatalf("no step-up err = %v", err)
	}
	if err := h.ledger.ReopenPeriod(h.ctx, stepUpSigner(h.consignor), usecase.ReopenInput{Month: december, Reason: "ab"}); !isInvalid(err, "REASON_LENGTH") {
		t.Fatalf("short reason err = %v", err)
	}
}

func TestBR_AKT_37_CloseAfterReopenLocksAgain(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	if err := h.ledger.ClosePeriod(h.ctx, h.consignor, december); !isRule(err, "CLOSING_BLOCKED") {
		t.Fatalf("running month err = %v", err)
	}
	h.clock.Set(january.Add(26 * time.Hour))
	h.closeMonth(december)
	if err := h.ledger.ClosePeriod(h.ctx, h.consignor, december); !isRule(err, "PERIOD_ALREADY_CLOSED") {
		t.Fatalf("double close err = %v", err)
	}
	if err := h.ledger.ReopenPeriod(h.ctx, stepUpSigner(h.consignor), usecase.ReopenInput{Month: december, Reason: "Salah catat"}); err != nil {
		t.Fatal(err)
	}
	h.closeMonth(december)
	if err := h.capitalOn(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)); !isRule(err, "PERIOD_LOCKED") {
		t.Fatalf("locked again err = %v", err)
	}
	view, err := h.ledger.Periods(h.ctx, h.consignor, december)
	if err != nil || !view.IsClosed || view.Periods[0].ReopenedAt != nil {
		t.Fatalf("view = %+v %v", view, err)
	}
}
