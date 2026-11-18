//go:build integration

package usecase_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var reportRange = reportdomain.RangeRequest{Preset: reportdomain.PresetLast30}

func (h *harness) jastiperReport() usecase.JastiperReport {
	h.t.Helper()
	report, err := h.jastip.JastiperReport(h.ctx, h.jastiper, reportRange)
	h.must(err)
	return report
}

func (h *harness) buyerReport(buyer uuid.UUID) usecase.BuyerReport {
	h.t.Helper()
	report, err := h.jastip.BuyerReport(h.ctx, usecase.Actor{UserID: buyer}, reportRange)
	h.must(err)
	return report
}

func (h *harness) completeJ1(buyer usecase.Actor) uuid.UUID {
	h.t.Helper()
	orderID := h.j1Order(buyer.UserID)
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, h.pay(buyer.UserID, orderID)))
	h.shop(h.view(h.jastiper, orderID), 0, true, 3, 78_000)
	h.shop(h.view(h.jastiper, orderID), 1, true, 2, 72_000)
	view := h.view(buyer, orderID)
	h.must(h.jastip.Approve(h.ctx, buyer, view.Order.Lines[1].ID))
	h.shop(view, 2, false, 0, 0)
	h.must(h.jastip.IssueBill(h.ctx, h.jastiper, orderID, 48_000))
	h.must(h.jastip.ApproveBill(h.ctx, buyer, orderID))
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, h.pay(buyer.UserID, orderID)))
	h.must(h.jastip.Ship(h.ctx, h.jastiper, orderID, "JNE", "JNE123456"))
	h.must(h.jastip.Receive(h.ctx, buyer, orderID))
	return orderID
}

func ordersAddUp(figures usecase.JastipFigures) bool {
	return figures.Orders == figures.Running+figures.Completed+figures.Cancelled+figures.Expired+figures.Defaulted
}

func TestFR_RPT_07_SessionReportFeeMatchesSummary(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.completeJ1(buyer)
	report, summary := h.jastiperReport(), h.summary()
	bill := h.view(buyer, orderID).Order.Bill
	totals := report.Totals
	if totals.Fee != summary.FeeEarned || totals.Fee != bill.Fee || totals.Completed != 1 || totals.Goods != bill.Goods || totals.Shipping != bill.Shipping {
		t.Fatalf("totals = %+v, summary fee %d, bill %+v", totals, summary.FeeEarned, bill)
	}
	if len(report.Sessions) != 1 || report.Sessions[0].JastipFigures != totals || report.Sessions[0].ID != h.session {
		t.Fatalf("sessions = %+v", report.Sessions)
	}
	if !ordersAddUp(totals) || !ordersAddUp(report.Sessions[0].JastipFigures) || report.Period != summary.Period {
		t.Fatalf("order buckets do not add up: %+v", totals)
	}
}

func TestBR_RPT_02_SessionReportIgnoresOtherJastiper(t *testing.T) {
	h := newHarness(t)
	mine := h.jastiper
	h.jastiper = usecase.Actor{UserID: h.seed.User("Bayu Prakoso")}
	h.seed.Organization(testkit.Organization{Owner: h.jastiper.UserID, Type: "JASTIPER", Name: "Jastip Bayu", CityCode: testkit.CitySemarang})
	h.openSession(caseJ1())
	h.paidOrder(h.seed.User("Dimas Saputra"))
	if theirs := h.jastiperReport(); len(theirs.Sessions) != 1 || theirs.Totals.Orders != 1 {
		t.Fatalf("other jastiper report = %+v", theirs)
	}
	h.jastiper = mine
	if report := h.jastiperReport(); len(report.Sessions) != 0 || report.Totals != (usecase.JastipFigures{}) {
		t.Fatalf("report leaks other jastiper: %+v", report)
	}
}

func TestFR_RPT_09_BuyerReportSpentEqualsBuyerSummary(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := h.seed.User("Dimas Saputra")
	h.paidOrder(buyer)
	report, summary := h.buyerReport(buyer), h.buyerSummary(buyer)
	held := int64(0)
	for _, funds := range summary.Held {
		held += funds.Amount
	}
	if report.Totals.Spent() != summary.Spent || report.Held != held || held != 127_000 {
		t.Fatalf("report spent %d held %d, summary spent %d held %d", report.Totals.Spent(), report.Held, summary.Spent, held)
	}
	if len(report.Months) != 1 || report.Months[0].Month != "2026-12" || report.Months[0].Paid != 127_000 {
		t.Fatalf("months = %+v", report.Months)
	}
	if len(report.Jastipers) != 1 || report.Jastipers[0].JastiperName != "Jastip Mbak Laras" || report.Jastipers[0].Held != held {
		t.Fatalf("jastipers = %+v", report.Jastipers)
	}
}

func TestBR_RPT_01_BuyerReportShowsOnlyOwnPayments(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyerX, buyerY := h.seed.User("Dimas Saputra"), h.seed.User("Ayu Lestari")
	h.paidOrder(buyerX)
	h.j1Order(buyerY)
	if mine := h.buyerReport(buyerX); mine.Totals.Paid != 127_000 || len(mine.Jastipers) != 1 {
		t.Fatalf("buyer X report = %+v", mine)
	}
	if other := h.buyerReport(buyerY); other.Totals != (usecase.SpendingFigures{}) || other.Held != 0 || len(other.Jastipers) != 0 || len(other.Months) != 0 {
		t.Fatalf("buyer Y sees %+v", other)
	}
}

func TestBR_RPT_01_JastiperReportForOtherCallers(t *testing.T) {
	h := newHarness(t)
	if _, err := h.jastip.JastiperReport(h.ctx, usecase.Actor{UserID: h.seed.User("Dimas Saputra")}, reportRange); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("plain user err = %v, want not found", err)
	}
	consignor := h.seed.User("Rina Kartika")
	h.seed.Organization(testkit.Organization{Owner: consignor, Type: "CONSIGNOR", Name: "Kue Rina", CityCode: testkit.CitySemarang})
	if _, err := h.jastip.JastiperReport(h.ctx, usecase.Actor{UserID: consignor}, reportRange); !errors.Is(err, usecase.ErrNotJastiper) {
		t.Fatalf("consignor err = %v, want JASTIPER_ONLY", err)
	}
	tooLong := reportdomain.RangeRequest{From: "2024-01-01", To: "2026-01-02"}
	var validation kernel.ValidationError
	if _, err := h.jastip.BuyerReport(h.ctx, usecase.Actor{UserID: consignor}, tooLong); !errors.As(err, &validation) {
		t.Fatalf("buyer report err = %v, want validation", err)
	}
}

func TestFR_RPT_07_SessionReportCountsDefaultedAndCompensation(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.approvedJ1(buyer)
	h.clock.Set(jastipNow.Add(domain.DefaultAfter))
	h.must(h.jastip.DeclareDefault(h.ctx, h.jastiper, orderID))
	totals := h.jastiperReport().Totals
	if totals.Defaulted != 1 || totals.Compensation != 15_000 || !ordersAddUp(totals) {
		t.Fatalf("totals = %+v", totals)
	}
}
