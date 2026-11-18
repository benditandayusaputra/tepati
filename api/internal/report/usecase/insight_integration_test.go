//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
	scheduledomain "github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func insightsOf(board []domain.Insight, code string) []domain.Insight {
	found := []domain.Insight{}
	for _, insight := range board {
		if insight.Code == code {
			found = append(found, insight)
		}
	}
	return found
}

func TestINS_06_OverdueSettlementAppearsAfterDueDate(t *testing.T) {
	h := newReportHarness(t)
	sold := h.sellThree()
	if overdue := insightsOf(h.dashboard(h.consignor.owner).Insights, domain.CodeSettlementOverdue); len(overdue) != 0 {
		t.Fatalf("fresh settlement already overdue: %+v", overdue)
	}
	h.clock.Set(sold.DueDate.AddDate(0, 0, 2))
	board := h.dashboard(h.consignor.owner)
	if board.Aging.Overdue != (domain.CountAmount{Count: 1, Amount: sold.Remaining()}) {
		t.Fatalf("aging overdue = %+v, want %d", board.Aging.Overdue, sold.Remaining())
	}
	overdue := insightsOf(board.Insights, domain.CodeSettlementOverdue)
	if len(overdue) != 1 || overdue[0].Level != domain.LevelHigh || overdue[0].Number != sold.Number || overdue[0].Days != 2 ||
		overdue[0].PartnerName != "Toko Pak Dedi" || overdue[0].Amount != sold.Remaining() {
		t.Fatalf("INS-06 = %+v", overdue)
	}
}

func TestINS_03_FastSellerWithLittleStockSuggestsRestock(t *testing.T) {
	h := newReportHarness(t)
	h.drop(h.kue, 10, nil)
	h.count(h.kue, 10, 4)
	board := h.dashboard(h.consignor.owner)
	runningOut := insightsOf(board.Insights, domain.CodeRunningOut)
	if len(runningOut) != 1 || runningOut[0].Level != domain.LevelMedium || runningOut[0].Units != 4 ||
		runningOut[0].SubjectID != h.kue.productID.String() || runningOut[0].Days != 0 {
		t.Fatalf("INS-03 = %+v", board.Insights)
	}
	if board.Totals.UnitsOnHand != 4 || board.Totals.UnitsSold != 6 {
		t.Fatalf("totals = %+v", board.Totals)
	}
}

func TestINS_02_EndingPartnershipKeepsSalesForecastWithoutRestock(t *testing.T) {
	h := newReportHarness(t)
	expiresOn := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	h.drop(h.kue, 10, &expiresOn)
	h.count(h.kue, 10, 4)
	_, err := h.pool.Exec(h.ctx, `UPDATE partnerships SET status = 'ENDING', ending_requested_by = consignor_org_id,
		ending_effective_on = DATE '2026-12-31' WHERE id = $1`, h.kue.partnership)
	if err != nil {
		t.Fatal(err)
	}
	board := h.dashboard(h.consignor.owner)
	nearExpiry := insightsOf(board.Insights, domain.CodeNearExpiry)
	if len(nearExpiry) != 1 || nearExpiry[0].Level != domain.LevelMedium || nearExpiry[0].Units != 4 || nearExpiry[0].Days != 2 {
		t.Fatalf("INS-02 = %+v", board.Insights)
	}
	if runningOut := insightsOf(board.Insights, domain.CodeRunningOut); len(runningOut) != 0 {
		t.Fatalf("INS-03 for an ending partnership: %+v", runningOut)
	}
}

func TestINS_01_ExpiredBatchSuggestsCount(t *testing.T) {
	h := newReportHarness(t)
	expiresOn := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	h.drop(h.kue, 4, &expiresOn)
	h.clock.Set(soldAt.AddDate(0, 0, 3))
	expired := insightsOf(h.dashboard(h.consignor.owner).Insights, domain.CodeExpired)
	if len(expired) != 1 || expired[0].Level != domain.LevelHigh || expired[0].Units != 4 || expired[0].Days != 2 ||
		expired[0].SubjectName != "Kue Bawang 250 g" || expired[0].PartnerName != "Toko Pak Dedi" {
		t.Fatalf("INS-01 = %+v", expired)
	}
	storeSide := insightsOf(h.dashboard(h.store.owner).Insights, domain.CodeExpired)
	if len(storeSide) != 1 || storeSide[0].PartnerName != "Kue Rina" {
		t.Fatalf("store INS-01 = %+v", storeSide)
	}
}

func TestINS_16_ClosureBeforeExpirySuggestsPickup(t *testing.T) {
	h := newReportHarness(t)
	warung := h.business("Sri Rahayu", "STORE", "Warung Bu Sri")
	h.seed.StoreHours(warung.orgID, testkit.Hours{OpenFrom: 360, OpenUntil: 1260, ReceiveFrom: 360, ReceiveUntil: 540})
	roti := h.supply(warung, h.consignor, testkit.Product{Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	expiresOn := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	h.drop(roti, 6, &expiresOn)
	closure, err := h.ops.Schedule.AnnounceClosure(h.ctx, scheduleusecase.Actor{UserID: warung.owner}, scheduleusecase.ClosureRequest{
		Kind: scheduledomain.ClosurePlanned, StartsLocal: "2026-12-03T00:00", EndsLocal: "2026-12-06T00:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	insights := h.dashboard(h.consignor.owner).Insights
	whileClosed := insightsOf(insights, domain.CodeExpiresWhileClosed)
	if len(whileClosed) != 1 || whileClosed[0].Level != domain.LevelHigh || whileClosed[0].Units != 6 || whileClosed[0].Days != 1 ||
		whileClosed[0].SubjectName != "Roti Manis" || whileClosed[0].PartnerName != "Warung Bu Sri" {
		t.Fatalf("INS-16 = %+v", insights)
	}
	if nearExpiry := insightsOf(insights, domain.CodeNearExpiry); len(nearExpiry) != 0 {
		t.Fatalf("INS-02 must not repeat INS-16: %+v", nearExpiry)
	}
	if _, err := h.ops.Schedule.CancelClosure(h.ctx, scheduleusecase.Actor{UserID: warung.owner}, closure.Closure.ID); err != nil {
		t.Fatal(err)
	}
	insights = h.dashboard(h.consignor.owner).Insights
	if len(insightsOf(insights, domain.CodeExpiresWhileClosed)) != 0 || len(insightsOf(insights, domain.CodeNearExpiry)) != 1 {
		t.Fatalf("after cancelling the closure: %+v", insights)
	}
}
