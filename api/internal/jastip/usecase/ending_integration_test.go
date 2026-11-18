//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func isValidation(err error, code string) bool {
	var validation kernel.ValidationError
	if !errors.As(err, &validation) {
		return false
	}
	for _, field := range validation.Fields {
		if field.Code == code {
			return true
		}
	}
	return false
}

func (h *harness) cancelOrder(actor usecase.Actor, orderID uuid.UUID) error {
	return h.jastip.CancelOrder(h.ctx, signer(actor.UserID), usecase.CancelInput{OrderID: orderID, Reason: "Salah pilih jastiper"})
}

func (h *harness) enableBooks() {
	h.t.Helper()
	h.must(h.ledger.Enable(h.ctx, ledgerusecase.Actor(h.jastiper), ledgerusecase.EnableInput{StartedOn: jastipNow, TaxpayerForm: "INDIVIDUAL", Method: "STRAIGHT_LINE", Capitalization: 500_000}))
}

func (h *harness) ledgerNets() map[string]int64 {
	h.t.Helper()
	trial, err := h.ledger.TrialBalance(h.ctx, ledgerusecase.Actor(h.jastiper), ledgerusecase.Period{From: jastipNow.AddDate(0, 0, -1), To: jastipNow.AddDate(0, 1, 0)})
	h.must(err)
	nets := map[string]int64{}
	for _, row := range trial.Rows {
		nets[row.Code] = row.Debit - row.Credit
	}
	return nets
}

func (h *harness) approvedJ1(buyer usecase.Actor) uuid.UUID {
	h.t.Helper()
	orderID := h.paidOrder(buyer.UserID)
	h.shop(h.view(h.jastiper, orderID), 0, true, 3, 78_000)
	h.shop(h.view(h.jastiper, orderID), 1, true, 2, 72_000)
	view := h.view(buyer, orderID)
	h.must(h.jastip.Approve(h.ctx, buyer, view.Order.Lines[1].ID))
	h.shop(view, 2, false, 0, 0)
	h.must(h.jastip.IssueBill(h.ctx, h.jastiper, orderID, 48_000))
	h.must(h.jastip.ApproveBill(h.ctx, buyer, orderID))
	return orderID
}

func Test17_13_BuyerCancelsBeforeShoppingWithFullRefund(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	if kind := h.view(buyer, orderID).Actions.CancelKind; kind != domain.CancelByBuyer {
		t.Fatalf("cancel kind = %q", kind)
	}
	h.must(h.cancelOrder(buyer, orderID))
	view := h.view(buyer, orderID)
	if view.Order.Status != domain.OrderCancelled || view.Order.CancelCode != domain.CancelByBuyer || view.Order.CancelNote != "Salah pilih jastiper" {
		t.Fatalf("order = %s %s %q", view.Order.Status, view.Order.CancelCode, view.Order.CancelNote)
	}
	if view.RefundOwed != 127_000 || view.Order.RefundDueAt == nil || !view.Order.RefundDueAt.Equal(jastipNow.Add(domain.RefundWindow)) {
		t.Fatalf("refund %d due %v", view.RefundOwed, view.Order.RefundDueAt)
	}
}

func Test17_13_BuyerCannotCancelAfterItemBought(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	h.shop(h.view(h.jastiper, orderID), 0, true, 3, 78_000)
	if err := h.cancelOrder(buyer, orderID); !isRule(err, "CANNOT_CANCEL_BOUGHT") {
		t.Fatalf("cancel err = %v", err)
	}
	if err := h.jastip.CancelLine(h.ctx, buyer, h.view(buyer, orderID).Order.Lines[0].ID); !isRule(err, "CANNOT_CANCEL_BOUGHT") {
		t.Fatalf("cancel bought line err = %v", err)
	}
}

func TestBR_JST_55_JastiperCancelAfterPaymentNeedsStepUp(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	stale := signer(h.jastiper.UserID)
	stale.HasFreshStepUp = false
	input := usecase.CancelInput{OrderID: orderID, Reason: "Stok habis di toko"}
	if err := h.jastip.CancelOrder(h.ctx, stale, input); !isRule(err, "STEP_UP_REQUIRED") {
		t.Fatalf("cancel without step-up err = %v", err)
	}
	h.must(h.jastip.CancelOrder(h.ctx, signer(h.jastiper.UserID), input))
	if view := h.view(buyer, orderID); view.Order.CancelCode != domain.CancelByJastiper || view.RefundOwed != 127_000 {
		t.Fatalf("code %s owed %d", view.Order.CancelCode, view.RefundOwed)
	}
}

func TestFR_JST_39_BuyerCancelsPendingLineAndBillExcludesIt(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	before, err := h.jastip.Public(h.ctx, h.code)
	h.must(err)
	h.must(h.jastip.CancelLine(h.ctx, buyer, h.view(buyer, orderID).Order.Lines[2].ID))
	after, err := h.jastip.Public(h.ctx, h.code)
	h.must(err)
	if after.UnitsLeft != before.UnitsLeft+1 {
		t.Fatalf("units left %d then %d", before.UnitsLeft, after.UnitsLeft)
	}
	h.shop(h.view(h.jastiper, orderID), 0, true, 3, 78_000)
	h.shop(h.view(h.jastiper, orderID), 1, true, 2, 60_000)
	h.must(h.jastip.IssueBill(h.ctx, h.jastiper, orderID, 48_000))
	if view := h.view(buyer, orderID); view.Order.Bill.Goods != 138_000 || view.Order.Lines[2].Status != domain.LineCancelled {
		t.Fatalf("bill %+v line %s", view.Order.Bill, view.Order.Lines[2].Status)
	}
}

func (h *harness) lateFrom(orderID uuid.UUID) time.Time {
	h.t.Helper()
	session := h.view(h.jastiper, orderID).Order.Session
	return domain.LateFrom(session.ArriveTo, session.Zone)
}

func TestEC_51_LateCancelRefundsEverythingPaidAndKeepsGoods(t *testing.T) {
	h := newHarness(t)
	h.enableBooks()
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.approvedJ1(buyer)
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, h.pay(buyer.UserID, orderID)))
	lateFrom := h.lateFrom(orderID)
	h.clock.Set(lateFrom.Add(-time.Minute))
	if kind := h.view(buyer, orderID).Actions.CancelKind; kind != "" {
		t.Fatalf("late cancel offered before grace ends: %q", kind)
	}
	h.clock.Set(lateFrom)
	h.must(h.cancelOrder(buyer, orderID))
	view := h.view(buyer, orderID)
	if view.Order.CancelCode != domain.CancelLate || view.RefundOwed != 213_000 {
		t.Fatalf("code %s owed %d", view.Order.CancelCode, view.RefundOwed)
	}
	if nets := h.ledgerNets(); nets["1306"] != 150_000 || nets["1202"] != 48_000 {
		t.Fatalf("ledger after late cancel = %v", nets)
	}
}

func TestBR_JST_32_LateCancelGetsFortyEightHoursFromCancel(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	h.shop(h.view(h.jastiper, orderID), 0, true, 3, 78_000)
	h.shop(h.view(h.jastiper, orderID), 1, false, 0, 0)
	h.shop(h.view(h.jastiper, orderID), 2, false, 0, 0)
	h.must(h.jastip.IssueBill(h.ctx, h.jastiper, orderID, 0))
	h.must(h.jastip.ApproveBill(h.ctx, buyer, orderID))
	if view := h.view(buyer, orderID); view.Order.RefundDueAt == nil || view.RefundOwed == 0 {
		t.Fatalf("overpaid bill has no refund due: %+v", view.Order.RefundDueAt)
	}
	h.clock.Set(h.lateFrom(orderID).Add(48 * time.Hour))
	h.must(h.cancelOrder(buyer, orderID))
	view := h.view(buyer, orderID)
	if want := h.clock.Now().Add(domain.RefundWindow); view.Order.RefundDueAt == nil || !view.Order.RefundDueAt.Equal(want) || view.RefundOwed != 127_000 {
		t.Fatalf("due %v want %v owed %d", view.Order.RefundDueAt, want, view.RefundOwed)
	}
}
