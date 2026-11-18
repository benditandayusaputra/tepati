//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *settlementHarness) sellOn(day int) uuid.UUID {
	h.t.Helper()
	h.clock.Set(time.Date(2026, 12, day, 4, 0, 0, 0, time.UTC))
	return h.sellThree()
}

func (h *settlementHarness) listIDs(actor usecase.Actor, filter usecase.Filter) []uuid.UUID {
	h.t.Helper()
	page, err := h.service.List(h.ctx, actor, filter)
	if err != nil {
		h.t.Fatal(err)
	}
	ids := make([]uuid.UUID, 0, len(page.Items))
	for _, summary := range page.Items {
		ids = append(ids, summary.ID)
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

func TestFR_STL_13_ListFiltersByStatusAgeAndText(t *testing.T) {
	h := newSettlementHarness(t)
	paid := h.sellOn(1)
	if _, err := h.service.ReceiveCash(h.ctx, h.consignor, paid, usecase.PaymentInput{Amount: h.detail(paid).Bill.AmountDue}); err != nil {
		t.Fatal(err)
	}
	yesterday, today, later := h.sellOn(2), h.sellOn(3), h.sellOn(7)
	h.clock.Set(time.Date(2026, 12, 3, 4, 0, 0, 0, time.UTC))
	cases := []struct {
		name   string
		filter usecase.Filter
		want   []uuid.UUID
	}{
		{name: "lewat tempo hanya yang jatuh tempo kemarin", filter: usecase.Filter{Age: "OVERDUE"}, want: []uuid.UUID{yesterday}},
		{name: "segera jatuh tempo hanya yang jatuh tempo hari ini", filter: usecase.Filter{Age: "DUE_SOON"}, want: []uuid.UUID{today}},
		{name: "umur tak dikenal kosong", filter: usecase.Filter{Age: "LAMA"}, want: []uuid.UUID{}},
		{name: "status lunas", filter: usecase.Filter{Status: domain.StatusPaid}, want: []uuid.UUID{paid}},
		{name: "status terbit", filter: usecase.Filter{Status: domain.StatusIssued}, want: []uuid.UUID{later, today, yesterday}},
		{name: "nomor tepat", filter: usecase.Filter{List: kernel.ListFilter{Text: h.detail(today).Number}}, want: []uuid.UUID{today}},
		{name: "nama mitra huruf kecil", filter: usecase.Filter{List: kernel.ListFilter{Text: "rina"}}, want: []uuid.UUID{later, today, yesterday, paid}},
		{name: "teks tanpa hasil", filter: usecase.Filter{List: kernel.ListFilter{Text: "zzz"}}, want: []uuid.UUID{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := h.listIDs(h.store, tc.filter); !sameIDs(got, tc.want...) {
				t.Fatalf("ids = %v, want %v", got, tc.want)
			}
		})
	}
	aged, err := h.service.List(h.ctx, h.store, usecase.Filter{Age: "OVERDUE"})
	if err != nil || aged.Next != nil {
		t.Fatalf("aged page next = %v err %v, want no next page", aged.Next, err)
	}
}

func TestBR_ORG_08_SettlementListDatesUseStoreZone(t *testing.T) {
	h := newSettlementHarnessIn(t, testkit.CitySemarang)
	h.clock.Set(time.Date(2026, 12, 2, 16, 30, 0, 0, time.UTC))
	issued := h.sellThree()
	storeDay := usecase.Filter{List: kernel.ListFilter{From: localDay(3), To: localDay(3)}}
	if got := h.listIDs(h.consignor, storeDay); !sameIDs(got, issued) {
		t.Fatalf("3 Dec in WITA = %v, want the settlement", got)
	}
	consignorDay := usecase.Filter{List: kernel.ListFilter{From: localDay(2), To: localDay(2)}}
	if got := h.listIDs(h.consignor, consignorDay); len(got) != 0 {
		t.Fatalf("2 Dec in WIB = %v, want none because the store zone decides", got)
	}
}

func TestSpec26_8_SettlementListPagesWithoutGapsOrRepeats(t *testing.T) {
	h := newSettlementHarness(t)
	for index := range kernel.ListFetchLimit {
		h.clock.Set(issuedAt.Add(time.Duration(index) * time.Minute))
		h.sellThree()
	}
	first, err := h.service.List(h.ctx, h.store, usecase.Filter{})
	if err != nil || len(first.Items) != kernel.ListPageSize || first.Next == nil {
		t.Fatalf("first page = %d items, next %v, err %v", len(first.Items), first.Next, err)
	}
	second, err := h.service.List(h.ctx, h.store, usecase.Filter{List: kernel.ListFilter{After: first.Next}})
	if err != nil || len(second.Items) != 1 || second.Next != nil {
		t.Fatalf("second page = %d items, next %v, err %v", len(second.Items), second.Next, err)
	}
	seen := map[uuid.UUID]bool{}
	for _, summary := range append(first.Items, second.Items...) {
		seen[summary.ID] = true
	}
	if len(seen) != kernel.ListFetchLimit {
		t.Fatalf("distinct settlements = %d, want %d", len(seen), kernel.ListFetchLimit)
	}
}

func TestBR_AUTHZ_02_SettlementListWithForeignPartnerIsEmpty(t *testing.T) {
	h := newSettlementHarness(t)
	h.sellThree()
	outsider := usecase.Actor{UserID: h.seed.User("Tono Saputra")}
	h.seed.Organization(testkit.Organization{Owner: outsider.UserID, Type: "CONSIGNOR", Name: "Keripik Tono", CityCode: testkit.CityDenpasar})
	if got := h.listIDs(outsider, usecase.Filter{PartnershipID: &h.partnership}); len(got) != 0 {
		t.Fatalf("outsider sees %v", got)
	}
	noBusiness := usecase.Actor{UserID: h.seed.User("Wati Lestari")}
	if _, err := h.service.List(h.ctx, noBusiness, usecase.Filter{}); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("user without business err = %v", err)
	}
}
