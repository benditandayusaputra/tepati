//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func (h *harness) j1Order(buyer uuid.UUID) uuid.UUID {
	h.t.Helper()
	orderID, err := h.order(buyer, []usecase.OrderLineInput{
		{ItemID: h.items[0], Qty: 3, Cap: 28_000}, {ItemID: h.items[1], Qty: 2, Cap: 35_000}, {ItemID: h.items[2], Qty: 1, Cap: 60_000},
	}, domain.SchemeDeposit)
	if err != nil {
		h.t.Fatalf("order: %v", err)
	}
	return orderID
}

func (h *harness) shop(view usecase.OrderView, position int, bought bool, qty, total int64) {
	h.t.Helper()
	receipt := h.seed.EvidenceFile(h.jastiper.UserID, filesdomain.SourceCamera)
	input := usecase.ShoppingInput{LineID: view.Order.Lines[position].ID, IsBought: bought, Qty: qty, Total: total, ReceiptFileID: &receipt}
	if err := h.jastip.RecordShopping(h.ctx, h.jastiper, input); err != nil {
		h.t.Fatalf("shopping line %d: %v", position, err)
	}
}

func (h *harness) must(err error) {
	h.t.Helper()
	if err != nil {
		h.t.Fatal(err)
	}
}

func TestJ1_AND_AK_5_AlurF_FullOrderLeavesOnlyFeeAsRevenue(t *testing.T) {
	h := newHarness(t)
	h.must(h.ledger.Enable(h.ctx, ledgerusecase.Actor(h.jastiper), ledgerusecase.EnableInput{StartedOn: jastipNow, TaxpayerForm: "INDIVIDUAL", Method: "STRAIGHT_LINE", Capitalization: 500_000}))
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.j1Order(buyer.UserID)
	view := h.view(buyer, orderID)
	if view.Order.Estimate.Total != 254_000 || view.Order.Estimate.Max != 290_400 || view.Obligation != 127_000 {
		t.Fatalf("estimate = %+v obligation %d", view.Order.Estimate, view.Obligation)
	}
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, h.pay(buyer.UserID, orderID)))
	h.shop(h.view(h.jastiper, orderID), 0, true, 3, 78_000)
	h.shop(h.view(h.jastiper, orderID), 1, true, 2, 72_000)
	view = h.view(buyer, orderID)
	if view.Order.Lines[1].Status != domain.LineAwaitingApproval {
		t.Fatalf("apel status = %s", view.Order.Lines[1].Status)
	}
	h.must(h.jastip.Approve(h.ctx, buyer, view.Order.Lines[1].ID))
	h.shop(view, 2, false, 0, 0)
	h.must(h.jastip.IssueBill(h.ctx, h.jastiper, orderID, 48_000))
	h.must(h.jastip.ApproveBill(h.ctx, buyer, orderID))
	view = h.view(buyer, orderID)
	if view.Order.Bill.Total != 213_000 || view.Obligation != 86_000 {
		t.Fatalf("bill %+v obligation %d", view.Order.Bill, view.Obligation)
	}
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, h.pay(buyer.UserID, orderID)))
	h.must(h.jastip.Ship(h.ctx, h.jastiper, orderID, "JNE", "JNE123456"))
	h.must(h.jastip.Receive(h.ctx, buyer, orderID))
	h.must(h.jastip.ReviewOrder(h.ctx, buyer, orderID, usecase.Review{Rating: 5, Comment: "Rapi dan cepat."}))
	if view = h.view(buyer, orderID); view.Order.Status != domain.OrderCompleted || view.Review == nil {
		t.Fatalf("final order = %s review %v", view.Order.Status, view.Review)
	}
	trial, err := h.ledger.TrialBalance(h.ctx, ledgerusecase.Actor(h.jastiper), ledgerusecase.Period{From: jastipNow.AddDate(0, 0, -1), To: jastipNow.AddDate(0, 1, 0)})
	h.must(err)
	nets := map[string]int64{}
	for _, row := range trial.Rows {
		nets[row.Code] = row.Debit - row.Credit
	}
	if nets["2104"] != 0 || nets["1202"] != 0 || nets["4104"] != -15_000 || nets["1101"]+nets["1102"] != 15_000 {
		t.Fatalf("AK-5 balances = %v", nets)
	}
}

func TestBR_JST_46_AlurG_OverdueRefundFreezesSessions(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.j1Order(buyer.UserID)
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, h.pay(buyer.UserID, orderID)))
	h.clock.Set(jastipNow.Add(27*time.Hour + domain.UndecidedAfter))
	h.must(h.jastip.DecideUndecided(h.ctx, h.session))
	view := h.view(buyer, orderID)
	if view.Order.Bill == nil || view.Order.Bill.Total != 0 || view.RefundOwed != 127_000 || view.Order.Lines[0].Status != domain.LineUnavailable {
		t.Fatalf("after undecided: bill %+v owed %d", view.Order.Bill, view.RefundOwed)
	}
	shopping, err := h.jastip.ShoppingList(h.ctx, h.jastiper, h.session)
	h.must(err)
	if shopping.Lines[0].Status != domain.LineUnavailable || shopping.Lines[0].Note == "" {
		t.Fatalf("shopping line keeps the unavailable reason, got %+v", shopping.Lines[0])
	}
	h.clock.Set(h.clock.Now().Add(domain.RefundWindow))
	h.must(h.jastip.RefundDue(h.ctx, orderID))
	h.clock.Set(h.clock.Now().Add(domain.FreezeAfter))
	h.must(h.jastip.FreezeOverdue(h.ctx, orderID))
	public, err := h.jastip.Public(h.ctx, h.code)
	if err != nil || !public.IsFrozen || public.IsOpen {
		t.Fatalf("public = frozen %v open %v %v", public.IsFrozen, public.IsOpen, err)
	}
	proof := h.seed.EvidenceFile(h.jastiper.UserID, filesdomain.SourceCamera)
	refundID, err := h.jastip.RecordRefund(h.ctx, h.jastiper, usecase.PaymentInput{OrderID: orderID, Method: "BANK_TRANSFER", ProofFileID: &proof})
	h.must(err)
	h.must(h.jastip.ConfirmRefund(h.ctx, buyer, refundID))
	if public, _ = h.jastip.Public(h.ctx, h.code); public.IsFrozen {
		t.Fatal("still frozen after refund confirmed")
	}
}
