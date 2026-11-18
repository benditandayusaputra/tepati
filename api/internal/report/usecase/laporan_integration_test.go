//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	countdomain "github.com/benditandayusaputra/tepati/api/internal/count/domain"
	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var last30 = domain.RangeRequest{Preset: domain.PresetLast30}

func (h *reportHarness) sales(owner uuid.UUID, request domain.RangeRequest) usecase.SalesReport {
	h.t.Helper()
	report, err := h.report.SalesReport(h.ctx, usecase.Actor{UserID: owner}, request)
	if err != nil {
		h.t.Fatalf("sales report: %v", err)
	}
	return report
}

func (h *reportHarness) settlementsReport(owner uuid.UUID) usecase.SettlementReport {
	h.t.Helper()
	report, err := h.report.SettlementReport(h.ctx, usecase.Actor{UserID: owner}, last30)
	if err != nil {
		h.t.Fatalf("settlement report: %v", err)
	}
	return report
}

func (h *reportHarness) disputesReport(owner uuid.UUID) usecase.DisputeReport {
	h.t.Helper()
	report, err := h.report.DisputeReport(h.ctx, usecase.Actor{UserID: owner}, last30)
	if err != nil {
		h.t.Fatalf("dispute report: %v", err)
	}
	return report
}

func (h *reportHarness) sellWithReturn(line supply, qty, returned int) {
	h.t.Helper()
	h.drop(line, qty, nil)
	_, err := h.ops.Counts.Record(h.ctx, countusecase.Actor{UserID: line.store.owner}, countusecase.RecordInput{
		PartnershipID: line.partnership, IdempotencyKey: uuid.NewString(),
		Lines: []countusecase.LineInput{{
			ProductID: line.productID, ExpectedQty: qty, RemainingQty: returned, ReturnedQty: returned, ReturnReason: countdomain.ReasonUnsold,
		}},
	})
	if err != nil {
		h.t.Fatalf("count with return: %v", err)
	}
}

func TestBR_RPT_03_SalesReportTotalsMatchDashboardAndSettlement(t *testing.T) {
	h := newReportHarness(t)
	sold := h.sellThree()
	detail, err := h.ops.Settlements.Get(h.ctx, settlementusecase.Actor{UserID: h.consignor.owner}, sold.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range []uuid.UUID{h.consignor.owner, h.store.owner} {
		report, board := h.sales(owner, last30), h.dashboard(owner)
		totals, want := report.Totals, board.Totals
		if totals.UnitsSold != want.UnitsSold || totals.Gross != want.Gross || totals.StoreShare != want.StoreShare || totals.ConsignorShare != want.ConsignorShare {
			t.Fatalf("report %+v, dashboard %+v", totals, want)
		}
		if totals.ConsignorShare != detail.Bill.Consignor || totals.StoreShare != detail.Bill.Store || report.Period != board.Period {
			t.Fatalf("report %+v, bill %+v", totals, detail.Bill)
		}
	}
	store := h.sales(h.store.owner, last30)
	if store.Side != "STORE" || len(store.Partners) != 1 || store.Partners[0].PartnerName != "Kue Rina" || store.Partners[0].UnitsSold != 3 {
		t.Fatalf("store partners = %+v", store.Partners)
	}
}

func TestFR_RPT_04_ReturnsComeFromReturnAllocations(t *testing.T) {
	h := newReportHarness(t)
	h.sellWithReturn(h.kue, 10, 2)
	report := h.sales(h.consignor.owner, last30)
	want := domain.Figures{UnitsReceived: 10, UnitsSold: 8, UnitsReturned: 2}
	product := report.Products[0].Figures
	if len(report.Products) != 1 || product.UnitsReceived != want.UnitsReceived || product.UnitsSold != want.UnitsSold || product.UnitsReturned != want.UnitsReturned || product.ReturnedBPS() != 2000 {
		t.Fatalf("product = %+v", report.Products)
	}
	saleDay := report.Days[len(report.Days)-1]
	if saleDay.Value.UnitsReturned != 2 || saleDay.Value.UnitsReceived != 10 || saleDay.Value.ReturnedBPS() != 2000 {
		t.Fatalf("sale day = %+v", saleDay)
	}
}

func TestFR_RPT_01_DailyRecapPaidFromConfirmedPayments(t *testing.T) {
	h := newReportHarness(t)
	sold := h.sellThree()
	_, err := h.ops.Settlements.ReceiveCash(h.ctx, settlementusecase.Actor{UserID: h.consignor.owner}, sold.ID, settlementusecase.PaymentInput{Amount: 20000})
	if err != nil {
		t.Fatal(err)
	}
	report := h.sales(h.store.owner, domain.RangeRequest{Preset: domain.PresetToday})
	if report.Totals.UnitsSold != 3 || report.Paid != 20000 || len(report.Partners) != 1 || report.Partners[0].Paid != 20000 {
		t.Fatalf("daily recap = %+v", report.SalesBreakdown)
	}
}

func TestBR_ORG_08_PresetTodayUsesBusinessZone(t *testing.T) {
	h := newReportHarness(t)
	h.clock.Set(time.Date(2026, 12, 2, 16, 30, 0, 0, time.UTC))
	h.sell(h.kue, 3)
	report := h.sales(h.store.owner, domain.RangeRequest{Preset: domain.PresetToday})
	if report.Period.From.Format(time.DateOnly) != "2026-12-03" || len(report.Days) != 1 {
		t.Fatalf("period = %+v days %d", report.Period, len(report.Days))
	}
	if day := report.Days[0]; day.Date.Format(time.DateOnly) != "2026-12-03" || day.Value.UnitsSold != 3 {
		t.Fatalf("day = %+v", day)
	}
}

func TestFR_RPT_06_SettlementReportStatusesAndAging(t *testing.T) {
	h := newReportHarness(t)
	sold := h.sellThree()
	report := h.settlementsReport(h.store.owner)
	if report.ByStatus["ISSUED"].Count != 1 || report.Aging[0] != (domain.AgingBucket{Bucket: domain.AgingNotDue, CountAmount: domain.CountAmount{Count: 1, Amount: sold.Bill.AmountDue}}) {
		t.Fatalf("report = %+v aging %+v", report.SettlementSummary, report.Aging)
	}
	h.clock.Set(time.Date(sold.DueDate.Year(), sold.DueDate.Month(), sold.DueDate.Day()+2, 4, 0, 0, 0, time.UTC))
	late := h.settlementsReport(h.store.owner)
	if late.Overdue.Count != 1 || late.Aging[1].Bucket != domain.AgingWeek || late.Aging[1].Count != 1 {
		t.Fatalf("late = %+v aging %+v", late.Overdue, late.Aging)
	}
	if partner := late.Partners[0]; partner.PartnerName != "Kue Rina" || partner.Overdue != partner.Unpaid() {
		t.Fatalf("partner = %+v", partner)
	}
}

func TestFR_RPT_10_DisputeReportCountsOpenDispute(t *testing.T) {
	h := newReportHarness(t)
	sold := h.sellThree()
	disputeID, err := h.ops.Settlements.DisputeValue(h.ctx, settlementusecase.Actor{UserID: h.consignor.owner}, sold.ID, settlementusecase.ValueDisputeInput{
		Reason: "TERMS_WRONG", Note: "Harga jual di Setoran tidak sesuai kesepakatan.", Amount: 1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	open := h.disputesReport(h.consignor.owner)
	if open.Opened != 1 || open.Running != 1 || open.AverageHours != nil {
		t.Fatalf("open = %+v", open.DisputeSummary)
	}
	h.clock.Set(soldAt.Add(2 * time.Hour))
	if err := h.ops.Disputes.Withdraw(h.ctx, disputeusecase.Actor{UserID: h.consignor.owner}, disputeID); err != nil {
		t.Fatal(err)
	}
	done := h.disputesReport(h.store.owner)
	if done.Resolved != 1 || done.Running != 0 || done.AverageHours == nil || *done.AverageHours != 2 {
		t.Fatalf("done = %+v", done.DisputeSummary)
	}
}

func TestBR_RPT_02_ReportsSeeOnlyOwnPartnerships(t *testing.T) {
	h := newReportHarness(t)
	other := h.business("Bagus Pratama", "CONSIGNOR", "Keripik Bagus")
	keripik := h.supply(h.store, other, testkit.Product{Name: "Keripik Tempe", SKU: "KRP-0001", Category: "KUE_KERING_CAMILAN", ShelfLifeDays: 30})
	h.sell(h.kue, 3)
	h.sell(keripik, 2)
	mine := h.sales(h.consignor.owner, last30)
	if mine.Totals.UnitsSold != 3 || len(mine.Partners) != 1 || len(mine.Products) != 1 || mine.Products[0].ProductID != h.kue.productID.String() {
		t.Fatalf("consignor report leaks: %+v", mine.SalesBreakdown)
	}
	if settlements := h.settlementsReport(h.consignor.owner); settlements.Totals.Count != 1 || len(settlements.Partners) != 1 {
		t.Fatalf("consignor settlements leak: %+v", settlements.SettlementSummary)
	}
	if disputes := h.disputesReport(other.owner); disputes.Opened != 0 {
		t.Fatalf("other consignor disputes = %+v", disputes.DisputeSummary)
	}
	if store := h.sales(h.store.owner, last30); len(store.Partners) != 2 || store.Totals.UnitsSold != 5 {
		t.Fatalf("store partners = %+v", store.Partners)
	}
}

func TestBR_RPT_01_ReportsNotFoundForNonOwnerAndJastiper(t *testing.T) {
	h := newReportHarness(t)
	jastiper := h.business("Laras Wulandari", "JASTIPER", "Jastip Laras")
	for _, user := range []uuid.UUID{h.seed.User("Dimas Saputra"), jastiper.owner} {
		actor := usecase.Actor{UserID: user}
		_, salesErr := h.report.SalesReport(h.ctx, actor, last30)
		_, settlementErr := h.report.SettlementReport(h.ctx, actor, last30)
		_, disputeErr := h.report.DisputeReport(h.ctx, actor, last30)
		for _, err := range []error{salesErr, settlementErr, disputeErr} {
			if !errors.Is(err, kernel.ErrNotFound) {
				t.Fatalf("err = %v, want not found", err)
			}
		}
	}
}

func TestBR_RPT_04_InvalidRangeIsValidationError(t *testing.T) {
	h := newReportHarness(t)
	tooLong := domain.RangeRequest{From: "2024-01-01", To: "2026-01-02"}
	_, err := h.report.SalesReport(h.ctx, usecase.Actor{UserID: h.store.owner}, tooLong)
	var validation kernel.ValidationError
	if !errors.As(err, &validation) || validation.Fields[0].Code != "RANGE_TOO_LONG" {
		t.Fatalf("err = %v, want RANGE_TOO_LONG", err)
	}
	if _, err := h.report.SalesReport(h.ctx, usecase.Actor{UserID: h.seed.User("Dimas Saputra")}, tooLong); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("non-owner err = %v, want not found", err)
	}
}
