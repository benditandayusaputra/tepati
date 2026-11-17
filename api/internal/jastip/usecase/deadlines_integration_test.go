//go:build integration

package usecase_test

import (
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

func TestBR_JST_30_UnpaidOrderExpiresAndQuoteMatchesJ1(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	quote, err := h.jastip.Quote(h.ctx, usecase.OrderInput{Code: h.code, Scheme: domain.SchemeDeposit, Lines: []usecase.OrderLineInput{
		{ItemID: h.items[0], Qty: 3, Cap: 28_000}, {ItemID: h.items[1], Qty: 2, Cap: 35_000}, {ItemID: h.items[2], Qty: 1, Cap: 60_000},
	}})
	if err != nil || quote.Total != 254_000 || quote.Max != 290_400 || quote.Upfront != 127_000 {
		t.Fatalf("quote = %+v %v", quote, err)
	}
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.j1Order(buyer.UserID)
	h.must(h.jastip.ExpireUpfront(h.ctx, orderID))
	if view := h.view(buyer, orderID); view.Order.Status != domain.OrderExpired {
		t.Fatalf("status = %s", view.Order.Status)
	}
	orders, err := h.jastip.BuyerOrders(h.ctx, buyer)
	if err != nil || len(orders) != 1 {
		t.Fatalf("buyer orders = %d %v", len(orders), err)
	}
	dashboard, err := h.jastip.Dashboard(h.ctx, h.jastiper)
	if err != nil || dashboard.Limit != 1_000_000 || len(dashboard.Sessions) != 1 {
		t.Fatalf("dashboard = %+v %v", dashboard, err)
	}
}

func TestEC_38_AND_BR_JST_45_SilenceDeclinesApprovalAndApprovesBill(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.j1Order(buyer.UserID)
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, h.pay(buyer.UserID, orderID)))
	h.shop(h.view(h.jastiper, orderID), 0, true, 3, 90_000)
	h.shop(h.view(h.jastiper, orderID), 1, true, 2, 72_000)
	view := h.view(buyer, orderID)
	h.must(h.jastip.ExpireApproval(h.ctx, view.Order.Lines[0].ID))
	h.must(h.jastip.Decline(h.ctx, buyer, view.Order.Lines[1].ID))
	h.shop(view, 2, false, 0, 0)
	h.must(h.jastip.IssueBill(h.ctx, h.jastiper, orderID, 0))
	h.must(h.jastip.DeemBill(h.ctx, orderID))
	view = h.view(buyer, orderID)
	if view.Order.Lines[0].Status != domain.LineDeclinedByBuyer || view.Order.Lines[1].Status != domain.LineDeclinedByBuyer {
		t.Fatalf("lines = %s %s", view.Order.Lines[0].Status, view.Order.Lines[1].Status)
	}
	if view.Order.Status != domain.OrderFulfilling || view.RefundOwed != 127_000 || view.Order.RefundDueAt == nil {
		t.Fatalf("after deemed bill: status %s owed %d", view.Order.Status, view.RefundOwed)
	}
}
