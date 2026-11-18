//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var disputedAt = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

type listHarness struct {
	t       *testing.T
	ctx     context.Context
	clock   *testkit.ManualClock
	seed    testkit.Seeder
	ops     testOps
	store   usecase.Actor
	storeID uuid.UUID
}

type testOps struct {
	drops    *dropusecase.Service
	counts   *countusecase.Service
	disputes *usecase.Service
}

type pair struct {
	consignor     usecase.Actor
	partnershipID uuid.UUID
	productID     uuid.UUID
}

func newListHarness(t *testing.T) *listHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(disputedAt)
	all := testkit.NewOperations(t, pool, clock)
	h := &listHarness{
		t: t, ctx: context.Background(), clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: disputedAt},
		ops: testOps{drops: all.Drops, counts: all.Counts, disputes: all.Disputes},
	}
	h.store = actorOf(h.seed.User("Sri Rahayu"))
	h.storeID = h.seed.Organization(testkit.Organization{Owner: h.store.UserID, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	return h
}

func actorOf(userID uuid.UUID) usecase.Actor {
	return usecase.Actor{UserID: userID, IsVerified: true, HasFreshStepUp: true}
}

func (h *listHarness) pairWith(name string) pair {
	h.t.Helper()
	consignor := actorOf(h.seed.User("Pemilik " + name))
	consignorID := h.seed.Organization(testkit.Organization{Owner: consignor.UserID, Type: "CONSIGNOR", Name: name, CityCode: testkit.CitySemarang})
	partnershipID := h.seed.Partnership(testkit.Partnership{StoreID: h.storeID, ConsignorID: consignorID})
	productID := h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	h.seed.Terms(partnershipID, "ON_COUNT", testkit.Term{ProductID: productID, Model: "FIXED_DEPOSIT", RetailPrice: 2000, DepositPrice: 1750})
	return pair{consignor: consignor, partnershipID: partnershipID, productID: productID}
}

func (h *listHarness) disputedCount(p pair) uuid.UUID {
	h.t.Helper()
	storeActor := countusecase.Actor{UserID: h.store.UserID}
	_, err := h.ops.drops.RecordByStore(h.ctx, dropusecase.Actor(storeActor), dropusecase.StoreRecordInput{
		PartnershipID: p.partnershipID, Lines: []dropusecase.LineInput{{ProductID: p.productID, Qty: 10}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	countID, err := h.ops.counts.Record(h.ctx, storeActor, countusecase.RecordInput{
		PartnershipID: p.partnershipID, IdempotencyKey: uuid.NewString(),
		Lines: []countusecase.LineInput{{ProductID: p.productID, ExpectedQty: 10, RemainingQty: 4}},
	})
	if err == nil {
		err = h.ops.counts.Reject(h.ctx, countusecase.Actor{UserID: p.consignor.UserID}, countID, countusecase.RejectInput{
			Reason: "REMAINING_QTY_WRONG", Note: "Sisa roti di rak tinggal dua.", Proposal: map[string]int64{p.productID.String(): 2},
		})
	}
	if err != nil {
		h.t.Fatal(err)
	}
	page, _, err := h.ops.disputes.List(h.ctx, h.store, usecase.Filter{SubjectID: &countID})
	if err != nil || len(page.Items) != 1 {
		h.t.Fatalf("disputes of count = %+v, %v", page.Items, err)
	}
	return page.Items[0].ID
}

func (h *listHarness) list(actor usecase.Actor, filter usecase.Filter) []usecase.Record {
	h.t.Helper()
	page, _, err := h.ops.disputes.List(h.ctx, actor, filter)
	if err != nil {
		h.t.Fatal(err)
	}
	return page.Items
}

func idsOf(records []usecase.Record) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.ID)
	}
	return ids
}

func (h *listHarness) openAndWithdrawn() (usecase.Record, uuid.UUID) {
	h.t.Helper()
	open := h.disputedCount(h.pairWith("Roti Mas Anton"))
	h.clock.Set(disputedAt.Add(time.Hour))
	lina := h.pairWith("Kripik Lina")
	withdrawn := h.disputedCount(lina)
	if err := h.ops.disputes.Withdraw(h.ctx, lina.consignor, withdrawn); err != nil {
		h.t.Fatal(err)
	}
	for _, record := range h.list(h.store, usecase.Filter{}) {
		if record.ID == open {
			return record, withdrawn
		}
	}
	h.t.Fatal("open dispute missing")
	return usecase.Record{}, uuid.Nil
}

func TestFR_DSP_08_ListFiltersActiveClosedAndText(t *testing.T) {
	h := newListHarness(t)
	open, withdrawn := h.openAndWithdrawn()
	cases := []struct {
		name   string
		filter usecase.Filter
		want   uuid.UUID
	}{
		{name: "masih berjalan", filter: usecase.Filter{Group: "ACTIVE"}, want: open.ID},
		{name: "selesai", filter: usecase.Filter{Group: "CLOSED"}, want: withdrawn},
		{name: "nomor catatan", filter: usecase.Filter{List: kernel.ListFilter{Text: open.SubjectNumber}}, want: open.ID},
		{name: "nama mitra", filter: usecase.Filter{List: kernel.ListFilter{Text: "lina"}}, want: withdrawn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := idsOf(h.list(h.store, tc.filter)); len(got) != 1 || got[0] != tc.want {
				t.Fatalf("ids = %v, want %v", got, tc.want)
			}
		})
	}
	var validation kernel.ValidationError
	if _, _, err := h.ops.disputes.List(h.ctx, h.store, usecase.Filter{Group: "SELESAI"}); !errors.As(err, &validation) {
		t.Fatalf("unknown group err = %v, want validation failure", err)
	}
}

func TestSpec26_8_DisputeListAfterCursorSkipsNewer(t *testing.T) {
	h := newListHarness(t)
	open, withdrawn := h.openAndWithdrawn()
	all := h.list(h.store, usecase.Filter{})
	if len(all) != 2 || all[0].ID != withdrawn {
		t.Fatalf("all = %v, want the newer dispute first", idsOf(all))
	}
	after := kernel.Cursor{At: all[0].CreatedAt, ID: withdrawn}
	if got := idsOf(h.list(h.store, usecase.Filter{List: kernel.ListFilter{After: &after}})); len(got) != 1 || got[0] != open.ID {
		t.Fatalf("after newer = %v, want only the older dispute", got)
	}
}

func TestBR_AUTHZ_02_DisputeListWithForeignPartnerIsEmpty(t *testing.T) {
	h := newListHarness(t)
	anton := h.pairWith("Roti Mas Anton")
	h.disputedCount(anton)
	outsider := actorOf(h.seed.User("Tono Saputra"))
	h.seed.Organization(testkit.Organization{Owner: outsider.UserID, Type: "STORE", Name: "Toko Tono", CityCode: testkit.CitySemarang})
	if got := h.list(outsider, usecase.Filter{PartnershipID: &anton.partnershipID}); len(got) != 0 {
		t.Fatalf("outsider sees %v", idsOf(got))
	}
	noBusiness := actorOf(h.seed.User("Wati Lestari"))
	if _, _, err := h.ops.disputes.List(h.ctx, noBusiness, usecase.Filter{}); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("user without business err = %v", err)
	}
}
