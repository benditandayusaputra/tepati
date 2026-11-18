//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func (h *ledgerHarness) addOven(acquiredOn time.Time) (uuid.UUID, error) {
	return h.ledger.AddAsset(h.ctx, h.consignor, usecase.AssetInput{Name: "Oven", PaidFrom: "CASH", Asset: domain.Asset{
		Account: "1503", Cost: 6_000_000, UsefulMonths: 48, Method: domain.MethodStraightLine, AcquiredOn: acquiredOn,
	}})
}

func (h *ledgerHarness) depreciationEntries() []time.Time {
	h.t.Helper()
	rows, err := h.pool.Query(h.ctx, "SELECT entry_date FROM journal_entries WHERE kind = 'DEPRECIATION' ORDER BY entry_date")
	if err != nil {
		h.t.Fatal(err)
	}
	defer rows.Close()
	dates := []time.Time{}
	for rows.Next() {
		var date time.Time
		if err := rows.Scan(&date); err != nil {
			h.t.Fatal(err)
		}
		dates = append(dates, date)
	}
	return dates
}

func TestBR_AKT_29_AssetAddedBeforeRunIsChargedOnce(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.clock.Set(time.Date(2026, 12, 31, 17, 10, 0, 0, time.UTC))
	if _, err := h.addOven(time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	h.runMonthStart()
	if dates := h.depreciationEntries(); len(dates) != 1 {
		t.Fatalf("entries = %v", dates)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"6108": 125_000, "1509": -125_000})
}

func TestBR_AKT_29_MonthWithoutAssetsCanCloseAfterLaterAsset(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.runMonthStart()
	h.clock.Set(time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC))
	if _, err := h.addOven(time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	view, err := h.ledger.Periods(h.ctx, h.consignor, december)
	if err != nil || !view.Checklist[1].IsPassed {
		t.Fatalf("checklist = %+v %v", view.Checklist, err)
	}
	h.closeMonth(december)
}

func TestBR_AKT_29_CatchUpPostsOneEntryPerMonth(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.clock.Set(time.Date(2027, 3, 5, 3, 0, 0, 0, time.UTC))
	if _, err := h.addOven(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	dates := h.depreciationEntries()
	want := []time.Time{time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC), time.Date(2027, 2, 28, 0, 0, 0, 0, time.UTC)}
	if len(dates) != len(want) {
		t.Fatalf("dates = %v", dates)
	}
	for index, date := range want {
		if !dates[index].Equal(date) {
			t.Errorf("entry %d = %v, want %v", index, dates[index], date)
		}
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"1509": -375_000})
}

func TestFR_AKT_02_AssetBeforeBookStartRejected(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	if _, err := h.addOven(time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)); !isInvalid(err, "ASSET_BEFORE_START") {
		t.Fatalf("err = %v", err)
	}
}

func TestBR_AKT_26_DisposalBeforeLastPostedMonthRejected(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.clock.Set(time.Date(2027, 2, 2, 3, 0, 0, 0, time.UTC))
	assetID, err := h.addOven(time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	for _, day := range []time.Time{time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC), time.Date(2027, 2, 3, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)} {
		disposal := usecase.DisposalInput{AssetID: assetID, Proceeds: 0, PaidTo: "CASH", DisposedOn: day}
		if err := h.ledger.DisposeAsset(h.ctx, h.consignor, disposal); !isInvalid(err, "DISPOSAL_DATE_INVALID") {
			t.Errorf("%v err = %v", day, err)
		}
	}
	if err := h.ledger.DisposeAsset(h.ctx, h.consignor, usecase.DisposalInput{AssetID: assetID, PaidTo: "PAYABLE", DisposedOn: h.clock.Now()}); !isInvalid(err, "DISPOSAL_INVALID") {
		t.Fatalf("payable err = %v", err)
	}
}

func TestBR_AKT_26_DisposedAssetStopsAccumulating(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.clock.Set(time.Date(2027, 2, 2, 3, 0, 0, 0, time.UTC))
	assetID, err := h.addOven(time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	disposal := usecase.DisposalInput{AssetID: assetID, Proceeds: 5_000_000, PaidTo: "BANK", DisposedOn: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)}
	if err := h.ledger.DisposeAsset(h.ctx, h.consignor, disposal); err != nil {
		t.Fatal(err)
	}
	h.clock.Set(time.Date(2027, 4, 2, 3, 0, 0, 0, time.UTC))
	if err := h.ledger.RunDepreciation(h.ctx, "Asia/Jakarta"); err != nil {
		t.Fatal(err)
	}
	assets, err := h.ledger.Assets(h.ctx, h.consignor)
	if err != nil || assets[0].Accumulated != 250_000 || assets[0].Monthly != 0 || assets[0].BookValue != 5_750_000 {
		t.Fatalf("assets = %+v %v", assets, err)
	}
	expectNets(t, h.balances(h.consignor), map[string]int64{"1503": 0, "1509": 0, "7103": 750_000, "6108": 250_000})
	schedule, err := h.ledger.AssetSchedule(h.ctx, h.consignor, assetID)
	if err != nil || len(schedule.Rows) != 2 || schedule.Rows[1].Status != domain.ScheduleStatusPosted {
		t.Fatalf("schedule = %+v %v", schedule.Rows, err)
	}
}
