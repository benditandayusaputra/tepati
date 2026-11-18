//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func (h *ledgerHarness) movements(materialID uuid.UUID) (usecase.Material, []usecase.MovementRow) {
	h.t.Helper()
	material, rows, err := h.ledger.MaterialMovements(h.ctx, h.consignor, materialID)
	if err != nil {
		h.t.Fatalf("movements: %v", err)
	}
	return material, rows
}

func TestFR_AKT_07_AND_10_MaterialHistoryMatchesStock(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.produceRoti()
	flour := h.material("Tepung terigu")
	if err := h.ledger.CountMaterial(h.ctx, h.consignor, flour, 23_000); err != nil {
		t.Fatal(err)
	}
	material, rows := h.movements(flour)
	kinds := []string{usecase.MovementPurchase, usecase.MovementProductionUse, usecase.MovementStocktake}
	if len(rows) != len(kinds) {
		t.Fatalf("rows = %+v", rows)
	}
	for index, kind := range kinds {
		if rows[index].Kind != kind {
			t.Errorf("row %d = %s, want %s", index, rows[index].Kind, kind)
		}
	}
	last := rows[len(rows)-1]
	if last.BalanceQty != material.Stock.Qty || last.BalanceValue != material.Stock.Value || last.BalanceQty != 23_000 {
		t.Fatalf("last %+v, stock %+v", last, material.Stock)
	}
	if *rows[0].Packs != 1 || *rows[0].PackContent != 25_000 || rows[1].Qty != -1_000 || rows[1].Value != -12_500 {
		t.Fatalf("purchase %+v use %+v", rows[0], rows[1])
	}
}

func TestFR_AKT_10_BackdatedProductionKeepsRunningBalance(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.produceRoti()
	flour := h.material("Tepung terigu")
	if err := h.ledger.CountMaterial(h.ctx, h.consignor, flour, 0); err != nil {
		t.Fatal(err)
	}
	h.clock.Set(bookStart.AddDate(0, 0, 9))
	if err := h.ledger.Purchase(h.ctx, h.consignor, usecase.PurchaseInput{MaterialID: flour, Packages: 1, Content: 25_000, Price: 312_500, PaidFrom: "CASH", At: h.clock.Now()}); err != nil {
		t.Fatal(err)
	}
	producedOn := bookStart.AddDate(0, 0, 4)
	if _, err := h.ledger.Produce(h.ctx, h.consignor, usecase.ProductionInput{ProductID: h.rotiID, Batches: 1, ActualYield: 40, Conversion: 4000, PaidFrom: "CASH", ProducedOn: producedOn}); err != nil {
		t.Fatal(err)
	}
	_, rows := h.movements(flour)
	if len(rows) != 5 || !rows[4].OccurredOn.Equal(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("rows = %+v", rows)
	}
	for _, row := range rows {
		if row.BalanceQty < 0 || row.BalanceValue < 0 {
			t.Fatalf("negative running balance %+v", row)
		}
	}
	if rows[4].BalanceQty != 24_000 {
		t.Fatalf("final = %+v", rows[4])
	}
}

func TestFR_AKT_04_MaterialJournalsLinkToMovement(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.produceRoti()
	_, rows := h.movements(h.material("Tepung terigu"))
	purchase, use := rows[0], rows[1]
	var sourceID uuid.UUID
	if err := h.pool.QueryRow(h.ctx, "SELECT source_id FROM journal_entries WHERE id = $1", *purchase.EntryID).Scan(&sourceID); err != nil || sourceID != purchase.ID {
		t.Fatalf("purchase source = %v %v", sourceID, err)
	}
	if use.ProductionID == nil || use.EntryID == nil {
		t.Fatalf("use = %+v", use)
	}
	if err := h.pool.QueryRow(h.ctx, "SELECT source_id FROM journal_entries WHERE id = $1", *use.EntryID).Scan(&sourceID); err != nil || sourceID != *use.ProductionID {
		t.Fatalf("production source = %v %v", sourceID, err)
	}
}
