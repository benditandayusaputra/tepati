//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func TestBR_RPT_03_DashboardTotalsMatchSettlement(t *testing.T) {
	h := newReportHarness(t)
	sold := h.sellThree()
	detail, err := h.ops.Settlements.Get(h.ctx, settlementusecase.Actor{UserID: h.consignor.owner}, sold.ID)
	if err != nil {
		t.Fatal(err)
	}
	consignor := h.dashboard(h.consignor.owner)
	totals := consignor.Totals
	if consignor.Side != "CONSIGNOR" || totals.UnitsSold != 3 || totals.Gross != 67500 || totals.ConsignorShare != detail.Bill.Consignor {
		t.Fatalf("consignor totals = %+v, settlement %+v", totals, detail.Bill)
	}
	if consignor.Aging.Unpaid != (domain.CountAmount{Count: 1, Amount: detail.Bill.AmountDue}) {
		t.Fatalf("unpaid = %+v, want amount %d", consignor.Aging.Unpaid, detail.Bill.AmountDue)
	}
	store := h.dashboard(h.store.owner)
	if store.Side != "STORE" || store.Totals.StoreShare != detail.Bill.Store {
		t.Fatalf("store totals = %+v, settlement %+v", store.Totals, detail.Bill)
	}
	if len(store.TopPartners) != 1 || store.TopPartners[0].PartnerName != "Kue Rina" || store.TopPartners[0].OwnShare != detail.Bill.Store {
		t.Fatalf("store top partners = %+v", store.TopPartners)
	}
	if store.Totals.ActivePartners != 1 || store.Totals.UnitsOnHand != 0 {
		t.Fatalf("store stock = %+v", store.Totals.PartnerStock)
	}
}

func TestBR_RPT_03_NetProfitMatchesLedgerStatement(t *testing.T) {
	h := newReportHarness(t)
	err := h.ops.Ledger.Enable(h.ctx, ledgerusecase.Actor{UserID: h.consignor.owner}, ledgerusecase.EnableInput{
		StartedOn: soldAt, TaxpayerForm: "INDIVIDUAL", Method: "STRAIGHT_LINE", Capitalization: 500_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	h.sellThree()
	board := h.dashboard(h.consignor.owner)
	statements, err := h.ops.Ledger.Statements(h.ctx, ledgerusecase.Actor{UserID: h.consignor.owner}, ledgerusecase.Period{From: board.Period.From, To: board.Period.To})
	if err != nil {
		t.Fatal(err)
	}
	if board.NetProfit == nil || *board.NetProfit != statements.Income.NetProfit || statements.Income.TotalRevenue == 0 {
		t.Fatalf("net profit = %v, statement %+v", board.NetProfit, statements.Income)
	}
	if store := h.dashboard(h.store.owner); store.NetProfit != nil {
		t.Fatalf("store without book net profit = %d", *store.NetProfit)
	}
}

func TestFR_RPT_05_DailySeriesHasThirtyLocalDaysWithSaleOnLocalDay(t *testing.T) {
	h := newReportHarness(t)
	h.clock.Set(time.Date(2026, 12, 2, 16, 30, 0, 0, time.UTC))
	h.sellThree()
	board := h.dashboard(h.consignor.owner)
	if len(board.Daily) != domain.WindowDays || board.Zone.String() != "Asia/Makassar" {
		t.Fatalf("daily = %d entries in %s", len(board.Daily), board.Zone)
	}
	last, dayBefore := board.Daily[domain.WindowDays-1], board.Daily[domain.WindowDays-2]
	if last.Date.Format(time.DateOnly) != "2026-12-03" || !last.Date.Equal(board.Period.To) {
		t.Fatalf("last day = %s, period to %s", last.Date, board.Period.To)
	}
	if last.Value.UnitsSold != 3 || last.Value.Gross != 67500 || dayBefore.Value.UnitsSold != 0 {
		t.Fatalf("sale on %+v, day before %+v", last, dayBefore)
	}
	if last.Value.OwnShare != board.Totals.ConsignorShare {
		t.Fatalf("own share %d, consignor share %d", last.Value.OwnShare, board.Totals.ConsignorShare)
	}
}

func TestBR_RPT_02_ConsignorSeesOnlyOwnPartnershipWithSharedStore(t *testing.T) {
	h := newReportHarness(t)
	other := h.business("Bagus Pratama", "CONSIGNOR", "Keripik Bagus")
	keripik := h.supply(h.store, other, testkit.Product{Name: "Keripik Tempe", SKU: "KRP-0001", Category: "KUE_KERING_CAMILAN", ShelfLifeDays: 30})
	h.sell(h.kue, 3)
	h.sell(keripik, 2)
	mine := h.dashboard(h.consignor.owner)
	if mine.Totals.UnitsSold != 3 || mine.Totals.ActivePartners != 1 {
		t.Fatalf("consignor totals leak: %+v", mine.Totals)
	}
	if len(mine.TopPartners) != 1 || mine.TopPartners[0].PartnerName != "Toko Pak Dedi" {
		t.Fatalf("consignor top partners = %+v", mine.TopPartners)
	}
	if len(mine.TopProducts) != 1 || mine.TopProducts[0].ProductID != h.kue.productID {
		t.Fatalf("consignor top products = %+v", mine.TopProducts)
	}
	store := h.dashboard(h.store.owner)
	if len(store.TopPartners) != 2 || store.TopPartners[0].PartnerName != "Kue Rina" || store.TopPartners[1].PartnerName != "Keripik Bagus" {
		t.Fatalf("store top partners = %+v", store.TopPartners)
	}
	if store.Totals.UnitsSold != 5 || len(store.TopProducts) != 2 {
		t.Fatalf("store totals = %+v products %+v", store.Totals, store.TopProducts)
	}
}

func TestBR_RPT_02_UnrelatedStoreSeesZeroes(t *testing.T) {
	h := newReportHarness(t)
	h.sellThree()
	expiresOn := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	h.drop(h.kue, 4, &expiresOn)
	h.clock.Set(soldAt.AddDate(0, 0, 3))
	if expired := insightsOf(h.dashboard(h.store.owner).Insights, domain.CodeExpired); len(expired) != 1 {
		t.Fatalf("related store INS-01 = %+v", expired)
	}
	unrelated := h.business("Tono Hartono", "STORE", "Toko Tono")
	board := h.dashboard(unrelated.owner)
	if board.Totals != (usecase.Totals{}) || board.Aging != (domain.Aging{}) || board.NetProfit != nil {
		t.Fatalf("unrelated store sees %+v %+v", board.Totals, board.Aging)
	}
	if len(board.TopProducts) != 0 || len(board.TopPartners) != 0 || len(board.Insights) != 0 || len(board.Daily) != domain.WindowDays {
		t.Fatalf("unrelated store lists: %+v", board)
	}
	for _, day := range board.Daily {
		if day.Value != (usecase.DailySale{}) {
			t.Fatalf("unrelated store day %+v", day)
		}
	}
}

func TestBR_AUTHZ_02_UserWithoutBusinessGetsNotFound(t *testing.T) {
	h := newReportHarness(t)
	plain := h.seed.User("Dimas Saputra")
	if _, err := h.report.Dashboard(h.ctx, usecase.Actor{UserID: plain}); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestBR_RPT_01_JastiperOwnerGetsNotFoundOnBusinessDashboard(t *testing.T) {
	h := newReportHarness(t)
	jastiper := h.business("Laras Wulandari", "JASTIPER", "Jastip Laras")
	if _, err := h.report.Dashboard(h.ctx, usecase.Actor{UserID: jastiper.owner}); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("jastiper err = %v, want not found", err)
	}
	staff := h.seed.User("Ayu Lestari")
	_, err := h.pool.Exec(h.ctx, `INSERT INTO memberships (organization_id, user_id, role, created_at) VALUES ($1, $2, 'STAFF', $3)`, h.store.orgID, staff, soldAt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.report.Dashboard(h.ctx, usecase.Actor{UserID: staff}); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("staff err = %v, want not found", err)
	}
}
