//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

const zoneJakarta = "Asia/Jakarta"

func (h *dropHarness) list(actor usecase.Actor, filter usecase.Filter) kernel.Page[usecase.DropRecord] {
	h.t.Helper()
	page, _, err := h.service.List(h.ctx, actor, filter)
	if err != nil {
		h.t.Fatal(err)
	}
	return page
}

func idsOf(page kernel.Page[usecase.DropRecord]) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(page.Items))
	for _, drop := range page.Items {
		ids = append(ids, drop.ID)
	}
	return ids
}

func sameIDs(got []uuid.UUID, want ...uuid.UUID) bool {
	if len(got) != len(want) {
		return false
	}
	for index := range got {
		if got[index] != want[index] {
			return false
		}
	}
	return true
}

func localDay(day int) *time.Time {
	date := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
	return &date
}

func (h *dropHarness) otherPartnerDrop() (uuid.UUID, uuid.UUID) {
	h.t.Helper()
	owner := h.seed.User("Lina Marlina")
	consignorID := h.seed.Organization(testkit.Organization{Owner: owner, Type: "CONSIGNOR", Name: "Kripik Lina", CityCode: testkit.CitySemarang})
	partnershipID := h.seed.Partnership(testkit.Partnership{StoreID: h.storeID, ConsignorID: consignorID})
	kripik := h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Kripik Singkong", SKU: "KRI-0001", ShelfLifeDays: 30})
	h.seed.Terms(partnershipID, "ON_COUNT", testkit.Term{ProductID: kripik, Model: "FIXED_DEPOSIT", RetailPrice: 5000, DepositPrice: 4000})
	id, err := h.service.RecordByStore(h.ctx, h.store, usecase.StoreRecordInput{
		PartnershipID: partnershipID, Lines: []usecase.LineInput{{ProductID: kripik, Qty: 5}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return partnershipID, id
}

func TestFR_DRP_10_ListFiltersPartnerStatusDateAndNumber(t *testing.T) {
	h := newDropHarness(t)
	confirmed := h.storeRecord(10, uuid.NewString())
	if err := h.service.ConfirmByConsignor(h.ctx, h.consignor, confirmed); err != nil {
		t.Fatal(err)
	}
	otherPartnership, other := h.otherPartnerDrop()
	h.clock.Set(tuesdayMorning.Add(24 * time.Hour))
	recorded := h.storeRecord(4, uuid.NewString())
	detail, err := h.service.Get(h.ctx, h.store, recorded)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		filter usecase.Filter
		want   []uuid.UUID
	}{
		{name: "mitra", filter: usecase.Filter{PartnershipID: &otherPartnership}, want: []uuid.UUID{other}},
		{name: "status terkonfirmasi", filter: usecase.Filter{Status: domain.StatusConfirmed}, want: []uuid.UUID{confirmed}},
		{name: "status tak dikenal kosong", filter: usecase.Filter{Status: "HILANG"}, want: []uuid.UUID{}},
		{name: "hari kedua", filter: usecase.Filter{List: kernel.ListFilter{From: localDay(2), To: localDay(2)}}, want: []uuid.UUID{recorded}},
		{name: "sampai hari pertama", filter: usecase.Filter{List: kernel.ListFilter{To: localDay(1)}}, want: []uuid.UUID{other, confirmed}},
		{name: "nomor", filter: usecase.Filter{List: kernel.ListFilter{Text: detail.Drop.Number}}, want: []uuid.UUID{recorded}},
		{name: "nama mitra", filter: usecase.Filter{List: kernel.ListFilter{Text: "kripik"}}, want: []uuid.UUID{other}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := idsOf(h.list(h.store, tc.filter)); !sameIDs(got, tc.want...) {
				t.Fatalf("ids = %v, want %v", got, tc.want)
			}
		})
	}
	for _, drop := range h.list(h.consignor, usecase.Filter{}).Items {
		if drop.StoreZone == nil || drop.StoreZone.String() != zoneJakarta {
			t.Fatalf("drop %s store zone = %v", drop.Number, drop.StoreZone)
		}
	}
}

func TestSpec26_8_DropListPagesWithoutGapsOrRepeats(t *testing.T) {
	h := newDropHarness(t)
	for range kernel.ListFetchLimit {
		h.storeRecord(1, uuid.NewString())
	}
	first := h.list(h.store, usecase.Filter{})
	if len(first.Items) != kernel.ListPageSize || first.Next == nil {
		t.Fatalf("first page = %d items, next %v", len(first.Items), first.Next)
	}
	second := h.list(h.store, usecase.Filter{List: kernel.ListFilter{After: first.Next}})
	if len(second.Items) != 1 || second.Next != nil {
		t.Fatalf("second page = %d items, next %v", len(second.Items), second.Next)
	}
	seen := map[uuid.UUID]bool{}
	for _, id := range append(idsOf(first), idsOf(second)...) {
		seen[id] = true
	}
	if len(seen) != kernel.ListFetchLimit {
		t.Fatalf("distinct drops = %d, want %d", len(seen), kernel.ListFetchLimit)
	}
}

func TestBR_AUTHZ_02_DropListWithForeignPartnerIsEmpty(t *testing.T) {
	h := newDropHarness(t)
	h.storeRecord(3, uuid.NewString())
	outsider := usecase.Actor{UserID: h.seed.User("Tono Saputra")}
	h.seed.Organization(testkit.Organization{Owner: outsider.UserID, Type: "CONSIGNOR", Name: "Keripik Tono", CityCode: testkit.CitySemarang})
	if got := h.list(outsider, usecase.Filter{PartnershipID: &h.partnershipID}); len(got.Items) != 0 {
		t.Fatalf("outsider sees %d drops", len(got.Items))
	}
	noBusiness := usecase.Actor{UserID: h.seed.User("Wati Lestari")}
	if _, _, err := h.service.List(h.ctx, noBusiness, usecase.Filter{}); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("user without business err = %v", err)
	}
}
