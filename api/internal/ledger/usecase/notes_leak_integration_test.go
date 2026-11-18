//go:build integration

package usecase_test

import (
	"testing"

	"github.com/google/uuid"

	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

type secondStore struct {
	owner         usecase.Actor
	partnershipID uuid.UUID
	productID     uuid.UUID
}

func (h *ledgerHarness) secondStore(consignorID uuid.UUID, consignorName string) secondStore {
	h.t.Helper()
	owner := usecase.Actor{UserID: h.seed.User("Budi Santoso")}
	storeID := h.seed.Organization(testkit.Organization{Owner: owner.UserID, Type: "STORE", Name: "Toko Pak Budi", CityCode: testkit.CitySemarang})
	partnershipID := h.seed.Partnership(testkit.Partnership{StoreID: storeID, ConsignorID: consignorID})
	productID := h.rotiID
	if consignorName != "" {
		productID = h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Keripik " + consignorName, SKU: "KRP-0001", ShelfLifeDays: 30})
	}
	h.seed.Terms(partnershipID, "ON_COUNT", testkit.Term{ProductID: productID, Model: "FIXED_DEPOSIT", RetailPrice: 3000, DepositPrice: 2500})
	return secondStore{owner: owner, partnershipID: partnershipID, productID: productID}
}

func (h *ledgerHarness) dropAt(store secondStore, qty int) uuid.UUID {
	h.t.Helper()
	dropID, err := h.drops.RecordByStore(h.ctx, dropusecase.Actor(store.owner), dropusecase.StoreRecordInput{
		PartnershipID: store.partnershipID, Lines: []dropusecase.LineInput{{ProductID: store.productID, Qty: qty}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(store.owner.UserID, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		h.t.Fatalf("drop at second store: %v", err)
	}
	return dropID
}

func (h *ledgerHarness) consignorID() uuid.UUID {
	h.t.Helper()
	var id uuid.UUID
	if err := h.pool.QueryRow(h.ctx, "SELECT consignor_org_id FROM partnerships WHERE id = $1", h.partnershipID).Scan(&id); err != nil {
		h.t.Fatal(err)
	}
	return id
}

func TestBR_RPT_02_StoreNotesShowOnlyOwnConsignedGoods(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.store, bookStart)
	other := h.secondStore(h.consignorID(), "")
	h.drop(20)
	otherDrop := h.dropAt(other, 7)
	if _, err := h.pool.Exec(h.ctx, "UPDATE drops SET status = 'IN_TRANSIT' WHERE id = $1", otherDrop); err != nil {
		t.Fatal(err)
	}
	notes, err := h.ledger.Notes(h.ctx, h.store, decemberPeriod)
	if err != nil || len(notes.Consigned) != 1 || notes.Consigned[0].Units != 20 {
		t.Fatalf("consigned = %+v %v", notes.Consigned, err)
	}
	view, err := h.ledger.Periods(h.ctx, h.store, december)
	if err != nil || view.Checklist[4].Count != 0 {
		t.Fatalf("in transit = %+v %v", view.Checklist[4], err)
	}
}

func TestBR_RPT_02_ConsignorNotesNameOwnStoresOnly(t *testing.T) {
	h := newLedgerHarness(t, bookStart)
	h.enable(h.consignor, bookStart)
	rival := usecase.Actor{UserID: h.seed.User("Dewi Lestari")}
	rivalID := h.seed.Organization(testkit.Organization{Owner: rival.UserID, Type: "CONSIGNOR", Name: "Keripik Bu Dewi", CityCode: testkit.CitySemarang})
	if err := h.ledger.Enable(h.ctx, rival, usecase.EnableInput{StartedOn: bookStart, TaxpayerForm: "INDIVIDUAL", Method: "STRAIGHT_LINE", Capitalization: 500_000}); err != nil {
		t.Fatal(err)
	}
	h.dropAt(h.secondStore(rivalID, "Dewi"), 7)
	h.produceRoti()
	h.drop(20)
	notes, err := h.ledger.Notes(h.ctx, h.consignor, decemberPeriod)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range notes.Inventory {
		if row.Code == domain.GoodsAtStores && row.Location != "Warung Bu Sri" {
			t.Fatalf("foreign store in notes: %+v", row)
		}
	}
	rivalNotes, err := h.ledger.Notes(h.ctx, rival, decemberPeriod)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rivalNotes.Inventory {
		if row.Location == "Warung Bu Sri" {
			t.Fatalf("rival sees other partnership: %+v", row)
		}
	}
}
