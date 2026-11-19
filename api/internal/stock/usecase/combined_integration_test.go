//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/assembly"
	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/stock/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/stock/domain"
	"github.com/benditandayusaputra/tepati/api/internal/stock/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

type combinedHarness struct {
	t             *testing.T
	ctx           context.Context
	seed          testkit.Seeder
	ops           assembly.Operations
	service       *usecase.Service
	store         uuid.UUID
	consignor     uuid.UUID
	partnershipID uuid.UUID
	rotiID        uuid.UUID
}

func newCombinedHarness(t *testing.T) *combinedHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(stockAt)
	h := &combinedHarness{
		t: t, ctx: context.Background(), seed: testkit.Seeder{T: t, Pool: pool, At: stockAt},
		ops: testkit.NewOperations(t, pool, clock), service: &usecase.Service{Repository: store.New(pool), Clock: clock},
	}
	h.store, h.consignor = h.seed.User("Sri Rahayu"), h.seed.User("Anton Wijaya")
	storeID := h.seed.Organization(testkit.Organization{Owner: h.store, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	consignorID := h.seed.Organization(testkit.Organization{Owner: h.consignor, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	h.partnershipID = h.seed.Partnership(testkit.Partnership{StoreID: storeID, ConsignorID: consignorID})
	h.rotiID = h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	h.seed.Terms(h.partnershipID, "ON_COUNT", testkit.Term{ProductID: h.rotiID, Model: "FIXED_DEPOSIT", RetailPrice: 2000, DepositPrice: 1750})
	return h
}

func (h *combinedHarness) dropExpiring(qty, day int) {
	h.t.Helper()
	expiry := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
	_, err := h.ops.Drops.RecordByStore(h.ctx, dropusecase.Actor{UserID: h.store}, dropusecase.StoreRecordInput{
		PartnershipID: h.partnershipID, Lines: []dropusecase.LineInput{{ProductID: h.rotiID, Qty: qty, ExpiresOn: &expiry}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		h.t.Fatal(err)
	}
}

func (h *combinedHarness) only() usecase.Holding {
	h.t.Helper()
	holdings, err := h.service.Combined(h.ctx, usecase.Actor{UserID: h.consignor})
	if err != nil || len(holdings) != 1 {
		h.t.Fatalf("holdings = %+v err %v", holdings, err)
	}
	return holdings[0]
}

func TestFR_STK_05_CombinedStockShowsNearestExpiryAndStatus(t *testing.T) {
	h := newCombinedHarness(t)
	h.dropExpiring(3, 2)
	h.dropExpiring(5, 11)
	first := h.only()
	if first.Units != 8 || first.NearestExpiry == nil || first.NearestExpiry.Day() != 2 || first.Status != domain.StatusNearExpiry {
		t.Fatalf("before sale = %+v", first)
	}
	if first.ShelfLifeDays == nil || *first.ShelfLifeDays != 2 {
		t.Fatalf("shelf life = %v", first.ShelfLifeDays)
	}
	_, err := h.ops.Counts.Record(h.ctx, countusecase.Actor{UserID: h.store}, countusecase.RecordInput{
		PartnershipID: h.partnershipID, IdempotencyKey: uuid.NewString(),
		Lines: []countusecase.LineInput{{ProductID: h.rotiID, ExpectedQty: 8, RemainingQty: 5}},
	})
	if err != nil {
		t.Fatal(err)
	}
	after := h.only()
	if after.Units != 5 || after.NearestExpiry == nil || after.NearestExpiry.Day() != 11 || after.Status != domain.StatusSafe {
		t.Fatalf("after the earlier batch sold out = %+v", after)
	}
	outsider := h.seed.User("Dewi Lestari")
	h.seed.Organization(testkit.Organization{Owner: outsider, Type: "STORE", Name: "Toko Dewi", CityCode: testkit.CitySemarang})
	if holdings, err := h.service.Combined(h.ctx, usecase.Actor{UserID: outsider}); err != nil || len(holdings) != 0 {
		t.Fatalf("BR-AUTHZ-02 outsider holdings = %+v err %v", holdings, err)
	}
}

func TestFR_STK_05_CombinedStockCarriesProductPhoto(t *testing.T) {
	h := newCombinedHarness(t)
	h.dropExpiring(3, 2)
	if photo := h.only().PhotoFileID; photo != nil {
		t.Fatalf("photo without upload = %v", photo)
	}
	photo := h.seed.File(h.consignor, filesdomain.PurposeProduct, filesdomain.SourceGallery)
	if _, err := h.seed.Pool.Exec(h.ctx, "UPDATE products SET photo_file_id = $1 WHERE id = $2", photo, h.rotiID); err != nil {
		t.Fatal(err)
	}
	if got := h.only().PhotoFileID; got == nil || *got != photo {
		t.Fatalf("photo = %v, want %s", got, photo)
	}
}
