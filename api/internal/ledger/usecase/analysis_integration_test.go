//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

var decemberPeriod = usecase.Period{From: december, To: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)}

func (h *ledgerHarness) storePays(amount int64) {
	h.t.Helper()
	_, err := h.ledger.PostQuick(h.ctx, h.consignor, usecase.QuickInput{
		Type: usecase.QuickMoneyIn, Amount: amount, Date: h.clock.Now(), Description: "Setoran toko", Account: domain.StoreReceivable,
		CashAccount: domain.Cash, PartnershipID: &h.partnershipID,
	})
	if err != nil {
		h.t.Fatalf("store payment: %v", err)
	}
}

func TestFR_AKT_22_CashFlowEndsAtCashBalance(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.capital(h.consignor, domain.Cash, 1_000_000)
	h.capital(h.consignor, domain.Bank, 200_000)
	h.produceRoti()
	h.drop(20)
	h.count(2, 2)
	h.storePays(31_500)
	flow, err := h.ledger.CashFlow(h.ctx, h.consignor, decemberPeriod)
	if err != nil {
		t.Fatal(err)
	}
	nets := h.balances(h.consignor)
	if flow.Beginning != 0 || flow.Ending != nets[domain.Cash]+nets[domain.Bank] {
		t.Fatalf("flow %+v, cash %d bank %d", flow, nets[domain.Cash], nets[domain.Bank])
	}
	if flow.Activities[2].Total != 1_200_000 || flow.Activities[0].Items[0].Label != "Penerimaan dari toko mitra" {
		t.Fatalf("activities = %+v", flow.Activities)
	}
	next, err := h.ledger.CashFlow(h.ctx, h.consignor, usecase.Period{From: january, To: january})
	if err != nil || next.Beginning != flow.Ending || next.NetChange != 0 {
		t.Fatalf("next = %+v %v", next, err)
	}
}

func TestAK_15_AgingFromCountAndPayment(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.produceRoti()
	h.drop(20)
	h.count(2, 2)
	h.storePays(20_000)
	report, err := h.ledger.Aging(h.ctx, h.consignor, bookStart.AddDate(0, 0, 40))
	if err != nil || len(report.Receivables) != 1 || len(report.Payables) != 0 {
		t.Fatalf("report = %+v %v", report, err)
	}
	receivable := report.Receivables[0]
	if receivable.Code != domain.StoreReceivable || receivable.Name != "Piutang toko mitra" || receivable.Total != 11_500 || receivable.Buckets[1] != 11_500 {
		t.Fatalf("receivable = %+v", receivable)
	}
	party := receivable.Parties[0]
	if party.Kind != domain.PartyPartner || party.Name != "Warung Bu Sri" || party.Total != 11_500 {
		t.Fatalf("party = %+v", party)
	}
	if report.Totals.Receivables != 11_500 || report.Totals.ReceivablesOverSecond != 0 {
		t.Fatalf("totals = %+v", report.Totals)
	}
}

func TestBR_AKT_35_EntryCountNotCappedAt200(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	for range 200 {
		h.capital(h.consignor, domain.Cash, 1_000)
	}
	if _, err := h.ledger.PostQuick(h.ctx, h.consignor, usecase.QuickInput{Type: usecase.QuickCapital, Amount: 5, Date: bookStart, Description: "Modal khusus", CashAccount: domain.Cash}); err != nil {
		t.Fatal(err)
	}
	statements, err := h.ledger.Statements(h.ctx, h.consignor, decemberPeriod)
	if err != nil || statements.EntryCount != 201 {
		t.Fatalf("entry count = %d %v", statements.EntryCount, err)
	}
	first, err := h.ledger.Entries(h.ctx, h.consignor, usecase.EntryPageInput{Period: decemberPeriod})
	if err != nil || len(first.Entries) != 20 || first.Total != 201 || first.Page != 1 || first.Size != 20 {
		t.Fatalf("first page = %d %d %v", len(first.Entries), first.Total, err)
	}
	last, err := h.ledger.Entries(h.ctx, h.consignor, usecase.EntryPageInput{Period: decemberPeriod, Page: 11})
	if err != nil || len(last.Entries) != 1 {
		t.Fatalf("last page = %d %v", len(last.Entries), err)
	}
	found, err := h.ledger.Entries(h.ctx, h.consignor, usecase.EntryPageInput{Period: decemberPeriod, Text: " khusus ", Size: 9999})
	if err != nil || found.Total != 1 || len(found.Entries) != 1 || len(found.Entries[0].Lines) != 2 || found.Size != 20 {
		t.Fatalf("search = %+v %v", found, err)
	}
}

func TestFR_AKT_14_StoreNotesListConsignedGoods(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.store, bookStart)
	h.drop(20)
	notes, err := h.ledger.Notes(h.ctx, h.store, decemberPeriod)
	if err != nil || len(notes.Consigned) != 1 || len(notes.Deposits) != 0 {
		t.Fatalf("notes = %+v %v", notes, err)
	}
	if goods := notes.Consigned[0]; goods.ConsignorName != "Roti Mas Anton" || goods.Units != 20 || goods.RetailValue != 40_000 {
		t.Fatalf("consigned = %+v", goods)
	}
	before, err := h.ledger.Notes(h.ctx, h.store, usecase.Period{From: bookStart.AddDate(0, -1, 0), To: bookStart.AddDate(0, 0, -1)})
	if err != nil || len(before.Consigned) != 0 {
		t.Fatalf("before drop = %+v %v", before.Consigned, err)
	}
}

func TestFR_AKT_14_ConsignorNotesSplitInventoryByStore(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	h.produceRoti()
	h.drop(20)
	notes, err := h.ledger.Notes(h.ctx, h.consignor, decemberPeriod)
	if err != nil {
		t.Fatal(err)
	}
	var atStore *domain.InventoryRow
	for index := range notes.Inventory {
		if notes.Inventory[index].Code == domain.GoodsAtStores {
			atStore = &notes.Inventory[index]
		}
	}
	if atStore == nil || atStore.Location != "Warung Bu Sri" || atStore.Amount != 25_820 {
		t.Fatalf("inventory = %+v", notes.Inventory)
	}
	if notes.General.Name != "Roti Mas Anton" || len(notes.Policies) != 8 || notes.General.FormLabel != "Orang pribadi" {
		t.Fatalf("general = %+v", notes.General)
	}
}
