//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

func (h *harness) sessionStatus(sessionID uuid.UUID) string {
	h.t.Helper()
	detail, _, err := h.jastip.SessionDetail(h.ctx, h.jastiper, sessionID)
	h.must(err)
	return detail.Session.Status
}

func (h *harness) limits(deadline time.Time, orderQuota int) usecase.AdjustInput {
	return usecase.AdjustInput{SessionID: h.session, Limits: domain.Limits{Description: "Titip oleh-oleh Malang", OrderDeadline: deadline, OrderQuota: orderQuota, UnitQuota: 100}}
}

func (h *harness) refundAndConfirm(buyer usecase.Actor, orderID uuid.UUID) {
	h.t.Helper()
	proof := h.seed.EvidenceFile(h.jastiper.UserID, filesdomain.SourceCamera)
	refundID, err := h.jastip.RecordRefund(h.ctx, h.jastiper, usecase.PaymentInput{OrderID: orderID, Method: "BANK_TRANSFER", ProofFileID: &proof})
	h.must(err)
	h.must(h.jastip.ConfirmRefund(h.ctx, buyer, refundID))
}

func (h *harness) cancelSession(withStepUp bool) error {
	sign := signer(h.jastiper.UserID)
	sign.HasFreshStepUp = withStepUp
	return h.jastip.CancelSession(h.ctx, sign, usecase.CancelSessionInput{SessionID: h.session, Reason: "Jadwal kereta berubah"})
}

func TestBR_JST_08_OnlyDraftIsEditedFully(t *testing.T) {
	h := newHarness(t)
	spec := caseJ1()
	draftID := h.draftSession(spec)
	detail, _, err := h.jastip.SessionDetail(h.ctx, h.jastiper, draftID)
	h.must(err)
	input := usecase.SessionInput{SessionInput: domain.SessionInput{
		Title: "Jastip Batu ke Jakarta", OrderDeadline: jastipNow.Add(4 * time.Hour), ShopStart: jastipNow.Add(5 * time.Hour),
		ShopEnd: jastipNow.Add(29 * time.Hour), ArriveFrom: detail.Session.ArriveFrom, ArriveTo: detail.Session.ArriveTo,
		Handover: domain.HandMeetup, Schemes: []string{domain.SchemeFull}, OrderQuota: 5, UnitQuota: 20,
		Terms: domain.Terms{FeeModel: domain.FeePercent, FeeBPS: 1000},
	}, ApprovalMinutes: 30}
	h.must(h.jastip.UpdateDraft(h.ctx, h.jastiper, draftID, input))
	h.must(h.jastip.UpdateItem(h.ctx, h.jastiper, usecase.Item{ID: h.items[0], Name: "Keripik Tempe 500 g", Estimate: 40_000, PerBuyerLimit: 5}))
	h.must(h.jastip.DeleteItem(h.ctx, h.jastiper, h.items[2]))
	detail, _, err = h.jastip.SessionDetail(h.ctx, h.jastiper, draftID)
	h.must(err)
	if detail.Session.Title != "Jastip Batu ke Jakarta" || detail.Session.OrderQuota != 5 || len(detail.Items) != 2 || detail.Items[0].PerBuyerLimit != 5 {
		t.Fatalf("draft = %+v items %+v", detail.Session, detail.Items)
	}
	h.must(h.jastip.Open(h.ctx, signer(h.jastiper.UserID), draftID))
	if err := h.jastip.UpdateDraft(h.ctx, h.jastiper, draftID, input); !isRule(err, "SESSION_ACTION_NOT_ALLOWED") {
		t.Fatalf("update open session err = %v", err)
	}
	if err := h.jastip.DeleteItem(h.ctx, h.jastiper, h.items[0]); !isRule(err, "SESSION_ACTION_NOT_ALLOWED") {
		t.Fatalf("delete item of open session err = %v", err)
	}
}

func TestFR_JST_06_CloseExtendAndRaiseQuotaBeforeShopping(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	h.must(h.jastip.CloseSession(h.ctx, h.jastiper, h.session))
	if status := h.sessionStatus(h.session); status != domain.SessionClosed {
		t.Fatalf("status after close = %s", status)
	}
	later := jastipNow.Add(150 * time.Minute)
	h.must(h.jastip.AdjustSession(h.ctx, h.jastiper, h.limits(later, 20)))
	if status := h.sessionStatus(h.session); status != domain.SessionOpen {
		t.Fatalf("status after widening = %s", status)
	}
	if err := h.jastip.AdjustSession(h.ctx, h.jastiper, h.limits(later, 10)); !isValidation(err, "QUOTA_LOWERED") {
		t.Fatalf("lower quota err = %v", err)
	}
	h.clock.Set(jastipNow.Add(3 * time.Hour))
	if err := h.jastip.AdjustSession(h.ctx, h.jastiper, h.limits(later, 25)); !isRule(err, "SESSION_ACTION_NOT_ALLOWED") {
		t.Fatalf("adjust after shop start err = %v", err)
	}
}

func TestBR_JST_12_CancelSessionCancelsOrdersWithRefundDue(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	if err := h.cancelSession(false); !isRule(err, "STEP_UP_REQUIRED") {
		t.Fatalf("cancel without step-up err = %v", err)
	}
	h.must(h.cancelSession(true))
	view := h.view(buyer, orderID)
	due := jastipNow.Add(domain.RefundWindow)
	if view.Order.Status != domain.OrderCancelled || view.Order.CancelCode != domain.CancelByJastiper || view.RefundOwed != 127_000 {
		t.Fatalf("order = %s %s owed %d", view.Order.Status, view.Order.CancelCode, view.RefundOwed)
	}
	if view.Order.RefundDueAt == nil || !view.Order.RefundDueAt.Equal(due) || h.pendingDeadlines(orderID, usecase.DeadlineRefund) != 1 {
		t.Fatalf("refund due = %v", view.Order.RefundDueAt)
	}
	if next := h.summary().Refunds.NextDueAt; next == nil || !next.Equal(due) {
		t.Fatalf("summary next due = %v", next)
	}
	h.clock.Set(due.Add(-11 * time.Hour))
	if codes := insightCodes(h.summary().Insights); codes[reportdomain.CodeRefundDue] != 1 {
		t.Fatalf("INS-12 missing 11 hours before the due date")
	}
	if status := h.sessionStatus(h.session); status != domain.SessionCancelled {
		t.Fatalf("session = %s", status)
	}
}

func (h *harness) pendingDeadlines(subjectID uuid.UUID, kind string) int {
	h.t.Helper()
	var count int
	h.must(h.pool.QueryRow(h.ctx, `SELECT count(*) FROM deadlines WHERE subject_id = $1 AND kind = $2 AND status = 'PENDING'`, subjectID, kind).Scan(&count))
	return count
}

func TestEC_55_CannotCancelSessionAfterShoppingStarts(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	h.clock.Set(jastipNow.Add(3 * time.Hour))
	if err := h.cancelSession(true); !isRule(err, "SESSION_ACTION_NOT_ALLOWED") {
		t.Fatalf("cancel after shop start err = %v", err)
	}
}

func Test17_13_CannotCancelSessionWithBoughtLine(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	h.shop(h.view(h.jastiper, orderID), 0, true, 3, 78_000)
	detail, _, err := h.jastip.SessionDetail(h.ctx, h.jastiper, h.session)
	h.must(err)
	if detail.Actions.CanCancel {
		t.Fatal("session with a bought line offers cancel")
	}
	if err := h.cancelSession(true); !isRule(err, "CANNOT_CANCEL_BOUGHT") {
		t.Fatalf("cancel err = %v", err)
	}
	if status := h.view(buyer, orderID).Order.Status; status != domain.OrderActive || h.sessionStatus(h.session) != domain.SessionOpen {
		t.Fatalf("order %s session %s", status, h.sessionStatus(h.session))
	}
}

func TestFR_JST_09_DuplicateCopiesTermsAndCatalogAsDraft(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	copyID, err := h.jastip.DuplicateSession(h.ctx, h.jastiper, h.session)
	h.must(err)
	detail, _, err := h.jastip.SessionDetail(h.ctx, h.jastiper, copyID)
	h.must(err)
	copied := detail.Session
	if copied.Status != domain.SessionDraft || copied.Title != "Jastip Malang ke Jakarta" || len(detail.Items) != 3 || detail.Items[0].Name != "Keripik Tempe 250 g" {
		t.Fatalf("copy = %+v items %d", copied, len(detail.Items))
	}
	if copied.OrderDeadline.Before(jastipNow.Add(24*time.Hour)) || copied.ShopEnd.Sub(copied.ShopStart) != 24*time.Hour || copied.Terms != caseJ1Terms() {
		t.Fatalf("schedule %v to %v, terms %+v", copied.OrderDeadline, copied.ShopEnd, copied.Terms)
	}
}

func caseJ1Terms() domain.Terms {
	return domain.Terms{FeeModel: domain.FeePercent, FeeBPS: 1000, ShippingModel: domain.ShipCapped, ShippingEstimate: 45_000, ShippingCap: 55_000, DepositBPS: 5000, CompensationBPS: 1000}
}

func (h *harness) movePhases(at time.Time) {
	h.t.Helper()
	h.clock.Set(at)
	h.must(h.jastip.CloseAtDeadline(h.ctx, h.session))
	h.must(h.jastip.StartShopping(h.ctx, h.session))
	h.must(h.jastip.FinishShopping(h.ctx, h.session))
}

func Test17_2_SessionMovesClosedShoppingDeliveringCompleted(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	h.must(h.jastip.AdjustSession(h.ctx, h.jastiper, h.limits(jastipNow.Add(150*time.Minute), 15)))
	h.clock.Set(jastipNow.Add(2 * time.Hour))
	h.must(h.jastip.CloseAtDeadline(h.ctx, h.session))
	if status := h.sessionStatus(h.session); status != domain.SessionOpen {
		t.Fatalf("closed before the extended deadline: %s", status)
	}
	h.must(h.jastip.CancelOrder(h.ctx, signer(buyer.UserID), usecase.CancelInput{OrderID: orderID, Reason: "Salah pilih jastiper"}))
	steps := []struct {
		at     time.Time
		apply  func(context.Context, uuid.UUID) error
		status string
	}{
		{jastipNow.Add(150 * time.Minute), h.jastip.CloseAtDeadline, domain.SessionClosed},
		{jastipNow.Add(3 * time.Hour), h.jastip.StartShopping, domain.SessionShopping},
		{jastipNow.Add(27 * time.Hour), h.jastip.FinishShopping, domain.SessionDelivery},
	}
	for _, step := range steps {
		h.clock.Set(step.at)
		h.must(step.apply(h.ctx, h.session))
		if status := h.sessionStatus(h.session); status != step.status {
			t.Fatalf("status = %s, want %s", status, step.status)
		}
	}
	h.refundAndConfirm(buyer, orderID)
	if status := h.sessionStatus(h.session); status != domain.SessionCompleted {
		t.Fatalf("status after last refund = %s", status)
	}
}

func Test17_2_SessionCompletesAfterRejectedPayment(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.j1Order(buyer.UserID)
	paymentID := h.pay(buyer.UserID, orderID)
	h.must(h.jastip.CancelOrder(h.ctx, signer(buyer.UserID), usecase.CancelInput{OrderID: orderID, Reason: "Salah pilih jastiper"}))
	h.movePhases(jastipNow.Add(27 * time.Hour))
	if status := h.sessionStatus(h.session); status != domain.SessionDelivery {
		t.Fatalf("status with refund pending = %s", status)
	}
	h.must(h.jastip.RejectPayment(h.ctx, h.jastiper, usecase.RejectInput{PaymentID: paymentID, Reason: "Bukti transfer tidak terbaca"}))
	if view := h.view(buyer, orderID); view.Order.RefundDueAt != nil || h.sessionStatus(h.session) != domain.SessionCompleted {
		t.Fatalf("after reject: due %v session %s", view.Order.RefundDueAt, h.sessionStatus(h.session))
	}
}

func Test17_2_SessionCompletesWhenNothingBought(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	h.clock.Set(jastipNow.Add(27*time.Hour + domain.UndecidedAfter))
	h.must(h.jastip.DecideUndecided(h.ctx, h.session))
	h.movePhases(h.clock.Now())
	h.refundAndConfirm(buyer, orderID)
	if status := h.view(buyer, orderID).Order.Status; status != domain.OrderFulfilling || h.sessionStatus(h.session) != domain.SessionCompleted {
		t.Fatalf("alur G order %s session %s", status, h.sessionStatus(h.session))
	}
}
