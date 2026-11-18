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
	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *harness) summary() usecase.Summary {
	h.t.Helper()
	summary, err := h.jastip.Summary(h.ctx, h.jastiper)
	h.must(err)
	return summary
}

func (h *harness) buyerSummary(buyer uuid.UUID) usecase.BuyerSummary {
	h.t.Helper()
	summary, err := h.jastip.BuyerSummary(h.ctx, usecase.Actor{UserID: buyer})
	h.must(err)
	return summary
}

func (h *harness) paidOrder(buyer uuid.UUID) uuid.UUID {
	h.t.Helper()
	orderID := h.j1Order(buyer)
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, h.pay(buyer, orderID)))
	return orderID
}

func insightCodes(insights []reportdomain.Insight) map[string]int {
	codes := map[string]int{}
	for _, insight := range insights {
		codes[insight.Code]++
	}
	return codes
}

func TestFR_DSH_19_2_JastiperSummaryMeterMatchesDashboard(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	h.paidOrder(h.seed.User("Dimas Saputra"))
	summary := h.summary()
	dashboard, err := h.jastip.Dashboard(h.ctx, h.jastiper)
	h.must(err)
	if summary.Held != dashboard.Held || summary.Held != 127_000 || summary.Limit != domain.TrustLimit(summary.Tier) || summary.IsFrozen {
		t.Fatalf("summary meter %d/%d tier %d, dashboard %d/%d", summary.Held, summary.Limit, summary.Tier, dashboard.Held, dashboard.Limit)
	}
	last := summary.Daily[len(summary.Daily)-1]
	if len(summary.Daily) != reportdomain.WindowDays || summary.OrdersCount != 1 || last.Value.Orders != 1 || last.Value.Amount != 254_000 {
		t.Fatalf("daily %d entries, orders %d, last %+v", len(summary.Daily), summary.OrdersCount, last)
	}
	if summary.MoneyReceived != 127_000 || summary.FeeEarned != 0 || summary.Zone.String() != "Asia/Jakarta" {
		t.Fatalf("money %d fee %d zone %s", summary.MoneyReceived, summary.FeeEarned, summary.Zone)
	}
	if len(summary.Sessions) != 1 || !summary.Sessions[0].IsOpen || summary.Sessions[0].Orders != 1 || summary.Sessions[0].UnitsOrdered != 6 {
		t.Fatalf("sessions = %+v", summary.Sessions)
	}
	if codes := insightCodes(summary.Insights); codes[reportdomain.CodeSessionClosing] != 1 {
		t.Fatalf("INS-11 missing for a session closing in 2 hours at 1 of 15 orders: %+v", summary.Insights)
	}
}

func TestBR_RPT_02_JastiperSummaryIgnoresOtherJastiper(t *testing.T) {
	h := newHarness(t)
	mine := h.jastiper
	h.jastiper = usecase.Actor{UserID: h.seed.User("Bayu Prakoso")}
	h.seed.Organization(testkit.Organization{Owner: h.jastiper.UserID, Type: "JASTIPER", Name: "Jastip Bayu", CityCode: testkit.CitySemarang})
	h.openSession(caseJ1())
	theirs := h.paidOrder(h.seed.User("Dimas Saputra"))
	_, err := h.pool.Exec(h.ctx, `UPDATE jastip_orders SET status = 'CANCELLED', cancel_code = 'JASTIPER', ended_at = $2 WHERE id = $1`, theirs, jastipNow)
	h.must(err)
	if owed := h.summary().Refunds; owed.Count != 1 || owed.Amount != 127_000 {
		t.Fatalf("other jastiper refunds = %+v", owed)
	}
	h.jastiper, h.items = mine, nil
	h.openSession(caseJ1())
	summary := h.summary()
	if len(summary.Sessions) != 1 || summary.Sessions[0].ID != h.session.String() || summary.Sessions[0].Orders != 0 {
		t.Fatalf("sessions leak: %+v", summary.Sessions)
	}
	if summary.OrdersCount != 0 || summary.MoneyReceived != 0 || summary.Held != 0 || summary.Refunds != (usecase.RefundSummary{}) {
		t.Fatalf("summary leaks other jastiper: %+v", summary)
	}
}

func TestBR_RPT_01_BuyerSummaryShowsOnlyOwnOrders(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyerX, buyerY := h.seed.User("Dimas Saputra"), h.seed.User("Ayu Lestari")
	orderX := h.paidOrder(buyerX)
	h.j1Order(buyerY)
	mine := h.buyerSummary(buyerX)
	if len(mine.Orders) != 1 || mine.Orders[0].ID != orderX || mine.Orders[0].JastiperName != "Jastip Mbak Laras" {
		t.Fatalf("buyer orders = %+v", mine.Orders)
	}
	if len(mine.Held) != 1 || mine.Held[0].Amount != 127_000 || mine.Spent != 127_000 {
		t.Fatalf("buyer money held %+v spent %d", mine.Held, mine.Spent)
	}
	if other := h.buyerSummary(buyerY); len(other.Orders) != 1 || other.Orders[0].ID == orderX || len(other.Held) != 0 || other.Spent != 0 {
		t.Fatalf("other buyer = %+v", other)
	}
	if stranger := h.buyerSummary(h.seed.User("Orang Lain")); len(stranger.Orders) != 0 || len(stranger.Held) != 0 || stranger.Spent != 0 {
		t.Fatalf("stranger = %+v", stranger)
	}
}

func TestBR_RPT_01_SummaryNeedsJastiperOwner(t *testing.T) {
	h := newHarness(t)
	if _, err := h.jastip.Summary(h.ctx, usecase.Actor{UserID: h.seed.User("Dimas Saputra")}); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("plain user err = %v, want not found", err)
	}
	consignor := h.seed.User("Rina Kartika")
	h.seed.Organization(testkit.Organization{Owner: consignor, Type: "CONSIGNOR", Name: "Kue Rina", CityCode: testkit.CitySemarang})
	if _, err := h.jastip.Summary(h.ctx, usecase.Actor{UserID: consignor}); !errors.Is(err, usecase.ErrNotJastiper) {
		t.Fatalf("consignor err = %v, want JASTIPER_ONLY", err)
	}
}

func TestFR_RPT_09_BuyerHeldEqualsJastiperMeterForSoleBuyer(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := h.seed.User("Dimas Saputra")
	h.pay(buyer, h.j1Order(buyer))
	held := int64(0)
	for _, funds := range h.buyerSummary(buyer).Held {
		held += funds.Amount
	}
	if summary := h.summary(); held != summary.Held || held != 127_000 {
		t.Fatalf("buyer held %d, jastiper meter %d", held, summary.Held)
	}
}

func TestINS_12_RefundOwedListedWithDueDate(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.paidOrder(buyer.UserID)
	h.clock.Set(jastipNow.Add(27*time.Hour + domain.UndecidedAfter))
	h.must(h.jastip.DecideUndecided(h.ctx, h.session))
	dueAt := h.view(buyer, orderID).Order.RefundDueAt
	summary := h.summary()
	if dueAt == nil || summary.Refunds.Count != 1 || summary.Refunds.Amount != 127_000 || summary.Refunds.NextDueAt == nil || !summary.Refunds.NextDueAt.Equal(*dueAt) {
		t.Fatalf("refunds = %+v, due %v", summary.Refunds, dueAt)
	}
	if codes := insightCodes(summary.Insights); codes[reportdomain.CodeRefundDue] != 0 {
		t.Fatalf("INS-12 fired 48 hours early: %+v", summary.Insights)
	}
	h.clock.Set(dueAt.Add(-11 * time.Hour))
	insights := h.summary().Insights
	if len(insights) == 0 || insights[0].Code != reportdomain.CodeRefundDue || insights[0].Amount != 127_000 || insights[0].SubjectID != orderID.String() {
		t.Fatalf("INS-12 = %+v", insights)
	}
}

func TestFR_DSH_19_2_CancelledPaidOrderCountsAsRefundOwed(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	orderID := h.paidOrder(h.seed.User("Dimas Saputra"))
	_, err := h.pool.Exec(h.ctx, `UPDATE jastip_orders SET status = 'CANCELLED', cancel_code = 'JASTIPER', ended_at = $2 WHERE id = $1`, orderID, jastipNow)
	h.must(err)
	summary := h.summary()
	if summary.Refunds.Count != 1 || summary.Refunds.Amount != 127_000 || summary.Refunds.NextDueAt != nil {
		t.Fatalf("refunds = %+v", summary.Refunds)
	}
	if codes := insightCodes(summary.Insights); codes[reportdomain.CodeRefundDue] != 0 {
		t.Fatalf("INS-12 without a due date: %+v", summary.Insights)
	}
}

func TestINS_11_FrozenJastiperGetsNoShareSuggestion(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	_, err := h.pool.Exec(h.ctx, `INSERT INTO jastiper_profiles (organization_id, tier_since, frozen_at, updated_at)
		SELECT jastiper_org_id, $2, $2, $2 FROM jastip_sessions WHERE id = $1
		ON CONFLICT (organization_id) DO UPDATE SET frozen_at = EXCLUDED.frozen_at`, h.session, jastipNow)
	h.must(err)
	summary := h.summary()
	if !summary.IsFrozen || len(summary.Sessions) != 1 || summary.Sessions[0].IsOpen {
		t.Fatalf("frozen %v sessions %+v", summary.IsFrozen, summary.Sessions)
	}
	if codes := insightCodes(summary.Insights); codes[reportdomain.CodeSessionClosing] != 0 {
		t.Fatalf("INS-11 for a frozen jastiper: %+v", summary.Insights)
	}
}
