//go:build integration

package usecase_test

import (
	"testing"

	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func TestBR_AKT_21_AND_39_OpnameAndOpeningBalance(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	if _, err := h.ledger.BookOf(h.ctx, h.consignor); err != nil {
		t.Fatal(err)
	}
	if _, err := h.ledger.PostOpening(h.ctx, h.consignor, map[string]int64{domain.Cash: 500_000, domain.AccountsPayable: 100_000}); err != nil {
		t.Fatal(err)
	}
	h.produceRoti()
	materials, err := h.ledger.Materials(h.ctx, h.consignor)
	if err != nil || len(materials) != len(rotiMaterials) {
		t.Fatalf("materials = %d %v", len(materials), err)
	}
	flour := materials[len(materials)-1]
	for _, material := range materials {
		if material.Name == "Tepung terigu" {
			flour = material
		}
	}
	if err := h.ledger.CountMaterial(h.ctx, h.consignor, flour.ID, flour.Stock.Qty-1000); err != nil {
		t.Fatal(err)
	}
	if err := h.ledger.CountMaterial(h.ctx, h.consignor, flour.ID, flour.Stock.Qty); err != nil {
		t.Fatal(err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"3101": -400_000, "2101": -100_000, "6103": 0})
}

func TestFR_AKT_14_AND_15_ReportsAndPartnerProfit(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.produceRoti()
	h.drop(20)
	h.count(2, 2)
	period := usecase.Period{From: bookStart.AddDate(0, 0, -1), To: bookStart.AddDate(0, 0, 1)}
	entries, err := h.ledger.Entries(h.ctx, h.consignor, usecase.EntryPageInput{Period: period})
	if err != nil || len(entries.Entries) == 0 || entries.Total != len(entries.Entries) {
		t.Fatalf("entries = %+v %v", entries, err)
	}
	opening, rows, err := h.ledger.Ledger(h.ctx, h.consignor, domain.StoreReceivable, period)
	if err != nil || opening != 0 || len(rows) != 1 || rows[0].Balance != 31_500 {
		t.Fatalf("ledger = %d %+v %v", opening, rows, err)
	}
	trial, err := h.ledger.TrialBalance(h.ctx, h.consignor, period)
	if err != nil || trial.TotalDebit != trial.TotalCredit {
		t.Fatalf("trial = %+v %v", trial, err)
	}
	report, err := h.ledger.PartnerProfits(h.ctx, h.consignor, period)
	if err != nil || len(report.Partners) != 1 || report.Partners[0].Profit != 5_680 || report.Partners[0].Name != "Warung Bu Sri" {
		t.Fatalf("profits = %+v %v", report, err)
	}
	partner := report.Partners[0]
	if partner.Commission != 4_500 || partner.COGS != 23_238 || partner.Unsold != 2_582 || report.Total.Profit != 5_680 || report.Total.MarginPermil != 158 {
		t.Fatalf("components = %+v total %+v", partner, report.Total)
	}
}

func TestFR_AKT_16_ProductCostAndSuggestedPrice(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.produceRoti()
	products, err := h.ledger.Products(h.ctx, h.consignor)
	if err != nil || len(products) != 1 || products[0].StandardCost != 1291 {
		t.Fatalf("products = %+v %v", products, err)
	}
	cost, err := h.ledger.ProductCost(h.ctx, h.consignor, h.rotiID, 2000)
	if err != nil || cost.SuggestedDeposit != 1750 || cost.SuggestedRetail != 2350 {
		t.Fatalf("cost = %+v %v", cost, err)
	}
	notices, err := h.ledger.CheckPrices(h.ctx, h.consignor, []usecase.PriceItem{{ProductID: h.rotiID, Model: "FIXED_DEPOSIT", Price: 1200}})
	if err != nil || len(notices) != 1 || notices[0].Warning.LossPerUnit != 91 {
		t.Fatalf("notices = %+v %v", notices, err)
	}
}

func TestFR_AKT_13_AND_BR_AKT_30_DisposalAndCancelledDrop(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.produceRoti()
	dropID := h.drop(20)
	if err := h.drops.CancelByStore(h.ctx, dropusecase.Actor(h.store), dropID); err != nil {
		t.Fatal(err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"1305": 0, "1303": 51_640})
	oven := domain.Asset{Account: "1503", Cost: 6_000_000, UsefulMonths: 48, Method: domain.MethodStraightLine, AcquiredOn: bookStart}
	if schedule := h.ledger.Schedule(oven); len(schedule) != 48 || schedule[0] != 125_000 {
		t.Fatalf("schedule = %v", schedule)
	}
	assetID, err := h.ledger.AddAsset(h.ctx, h.consignor, usecase.AssetInput{Name: "Oven", PaidFrom: "CASH", Asset: oven})
	if err != nil {
		t.Fatal(err)
	}
	h.clock.Set(bookStart.AddDate(0, 1, 0))
	if err := h.ledger.EnsureDepreciationRuns(h.ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.ledger.RunDepreciation(h.ctx, "Asia/Jakarta"); err != nil {
		t.Fatal(err)
	}
	disposal := usecase.DisposalInput{AssetID: assetID, Proceeds: 5_000_000, PaidTo: "CASH", DisposedOn: bookStart.AddDate(0, 1, 0)}
	if err := h.ledger.DisposeAsset(h.ctx, h.consignor, disposal); err != nil {
		t.Fatal(err)
	}
	if err := h.ledger.DisposeAsset(h.ctx, h.consignor, disposal); !isRule(err, "ASSET_ALREADY_DISPOSED") {
		t.Fatalf("second disposal err = %v", err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"1503": 0, "1509": 0, "7103": 875_000})
}
