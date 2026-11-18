//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

func (h *harness) notices(userID uuid.UUID, kind string) int {
	h.t.Helper()
	var count int
	h.must(h.pool.QueryRow(h.ctx, `SELECT count(*) FROM notifications WHERE user_id = $1 AND type = $2`, userID, kind).Scan(&count))
	return count
}

func (h *harness) dashboardHeld() int64 {
	h.t.Helper()
	dashboard, err := h.jastip.Dashboard(h.ctx, h.jastiper)
	h.must(err)
	return dashboard.Held
}

func TestEC_50_DefaultAfterSevenDaysMatchesJ5(t *testing.T) {
	h := newHarness(t)
	h.enableBooks()
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.approvedJ1(buyer)
	if err := h.jastip.DeclareDefault(h.ctx, h.jastiper, orderID); !isRule(err, "ORDER_ACTION_NOT_ALLOWED") {
		t.Fatalf("default before 7 days err = %v", err)
	}
	if opens := h.view(h.jastiper, orderID).Actions.DefaultOpensAt; opens == nil || !opens.Equal(jastipNow.Add(domain.DefaultAfter)) {
		t.Fatalf("default opens at %v", opens)
	}
	h.clock.Set(jastipNow.Add(domain.DefaultAfter))
	actions := h.view(h.jastiper, orderID).Actions
	want := domain.Default{Fee: 15_000, Compensation: 15_000, Withheld: 30_000, Refund: 97_000}
	if !actions.CanDefault || actions.DefaultPreview == nil || *actions.DefaultPreview != want {
		t.Fatalf("actions = %+v", actions)
	}
	h.must(h.jastip.DeclareDefault(h.ctx, h.jastiper, orderID))
	view := h.view(buyer, orderID)
	if view.Order.Status != domain.OrderDefaulted || view.RefundOwed != 97_000 || view.Order.DefaultFee != 15_000 {
		t.Fatalf("order %s owed %d fee %d", view.Order.Status, view.RefundOwed, view.Order.DefaultFee)
	}
	if nets := h.ledgerNets(); nets["1306"] != 150_000 || nets["4104"] != -15_000 || nets["7101"] != -15_000 {
		t.Fatalf("AK-6 ledger = %v", nets)
	}
	if held := h.dashboardHeld(); held != 127_000 {
		t.Fatalf("held before refund = %d", held)
	}
	h.refundAndConfirm(buyer, orderID)
	if held := h.dashboardHeld(); held != 0 {
		t.Fatalf("held after refund = %d", held)
	}
}

func TestBR_JST_51_SettlementRemindersNotifyBuyer(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.approvedJ1(buyer)
	if h.pendingDeadlines(orderID, usecase.DeadlineSettleFirst) != 1 || h.pendingDeadlines(orderID, usecase.DeadlineSettleSecond) != 1 {
		t.Fatal("settlement reminders not scheduled")
	}
	h.clock.Set(jastipNow.Add(domain.SettleFirstReminder))
	h.must(h.jastip.RemindSettlement(h.ctx, orderID))
	if count := h.notices(buyer.UserID, "JASTIP_SETTLE_REMINDER"); count != 1 {
		t.Fatalf("reminders = %d", count)
	}
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, h.pay(buyer.UserID, orderID)))
	h.clock.Set(jastipNow.Add(domain.SettleSecondReminder))
	h.must(h.jastip.RemindSettlement(h.ctx, orderID))
	if count := h.notices(buyer.UserID, "JASTIP_SETTLE_REMINDER"); count != 1 {
		t.Fatalf("reminder sent after payment: %d", count)
	}
}

func TestFR_JST_30_RejectedLateUpfrontExpiresOrder(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.j1Order(buyer.UserID)
	paymentID := h.pay(buyer.UserID, orderID)
	h.clock.Set(jastipNow.Add(3 * time.Hour))
	h.must(h.jastip.RejectPayment(h.ctx, h.jastiper, usecase.RejectInput{PaymentID: paymentID, Reason: "Bukti transfer tidak terbaca"}))
	view := h.view(buyer, orderID)
	if view.Order.Status != domain.OrderExpired || view.Payments[0].Status != domain.PaymentRejected || view.Payments[0].RejectReason != "Bukti transfer tidak terbaca" {
		t.Fatalf("order %s payment %+v", view.Order.Status, view.Payments[0])
	}
	if count := h.notices(buyer.UserID, "JASTIP_PAYMENT_REJECTED"); count != 1 {
		t.Fatalf("rejection notices = %d", count)
	}
}

func TestFR_JST_32_RefundRejectedAfterDueIsOverdue(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	h.must(h.cancelOrder(buyer, orderID))
	proof := h.seed.EvidenceFile(h.jastiper.UserID, filesdomain.SourceCamera)
	refundID, err := h.jastip.RecordRefund(h.ctx, h.jastiper, usecase.PaymentInput{OrderID: orderID, Method: "BANK_TRANSFER", ProofFileID: &proof})
	h.must(err)
	h.clock.Set(jastipNow.Add(domain.RefundWindow))
	h.must(h.jastip.RejectRefund(h.ctx, buyer, usecase.RejectInput{PaymentID: refundID, Reason: "Uang belum masuk"}))
	if view := h.view(buyer, orderID); view.Order.RefundOverdue == nil || view.RefundOwed != 127_000 {
		t.Fatalf("overdue %v owed %d", view.Order.RefundOverdue, view.RefundOwed)
	}
}

func TestFR_JST_50_AND_BR_JST_60_ReviewCreateEditAndWindow(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.completeJ1(buyer)
	if actions := h.view(buyer, orderID).Actions; !actions.CanReview || actions.ReviewUntil == nil {
		t.Fatalf("actions = %+v", actions)
	}
	h.must(h.jastip.ReviewOrder(h.ctx, buyer, orderID, usecase.Review{Rating: 4, Comment: "Rapi."}))
	h.clock.Set(jastipNow.Add(domain.ReviewEditWindow - time.Minute))
	h.must(h.jastip.ReviewOrder(h.ctx, buyer, orderID, usecase.Review{Rating: 5, Comment: "Rapi dan cepat."}))
	if review := h.view(buyer, orderID).Review; review.Rating != 5 || review.Comment != "Rapi dan cepat." {
		t.Fatalf("review = %+v", review)
	}
	h.clock.Set(jastipNow.Add(domain.ReviewEditWindow))
	if err := h.jastip.ReviewOrder(h.ctx, buyer, orderID, usecase.Review{Rating: 1}); !isRule(err, "ORDER_ACTION_NOT_ALLOWED") {
		t.Fatalf("edit after 7 days err = %v", err)
	}
}

func TestFR_JST_51_JastiperRepliesOnce(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.completeJ1(buyer)
	if err := h.jastip.ReplyReview(h.ctx, h.jastiper, orderID, "Terima kasih."); !isRule(err, "ORDER_ACTION_NOT_ALLOWED") {
		t.Fatalf("reply without review err = %v", err)
	}
	h.must(h.jastip.ReviewOrder(h.ctx, buyer, orderID, usecase.Review{Rating: 5, Comment: "Rapi dan cepat."}))
	if !h.view(h.jastiper, orderID).Actions.CanReply {
		t.Fatal("jastiper cannot reply")
	}
	h.must(h.jastip.ReplyReview(h.ctx, h.jastiper, orderID, "Terima kasih."))
	if review := h.view(buyer, orderID).Review; review.Reply != "Terima kasih." || review.RepliedAt == nil {
		t.Fatalf("review = %+v", review)
	}
	if err := h.jastip.ReplyReview(h.ctx, h.jastiper, orderID, "Sekali lagi."); !isRule(err, "ORDER_ACTION_NOT_ALLOWED") {
		t.Fatalf("second reply err = %v", err)
	}
}
