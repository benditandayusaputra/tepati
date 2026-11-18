//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *countHarness) listIDs(actor usecase.Actor, filter usecase.Filter) []uuid.UUID {
	h.t.Helper()
	page, _, err := h.counts.List(h.ctx, actor, filter)
	if err != nil {
		h.t.Fatal(err)
	}
	ids := make([]uuid.UUID, 0, len(page.Items))
	for _, count := range page.Items {
		ids = append(ids, count.ID)
	}
	return ids
}

func (h *countHarness) twoCounts() (uuid.UUID, uuid.UUID) {
	h.t.Helper()
	h.drop(20)
	older, err := h.count(h.store, rotiLine(h.rotiID, 20, 15, 0))
	if err != nil {
		h.t.Fatal(err)
	}
	h.clock.Set(countingAt.Add(24 * time.Hour))
	newer, err := h.count(h.store, rotiLine(h.rotiID, 15, 10, 0))
	if err != nil {
		h.t.Fatal(err)
	}
	return older, newer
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

func TestFR_CNT_11_ListFiltersPartnerDateAndStatus(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	older, newer := h.twoCounts()
	if err := h.counts.Confirm(h.ctx, h.consignor, older); err != nil {
		t.Fatal(err)
	}
	foreign := uuid.New()
	secondDay := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		filter usecase.Filter
		want   []uuid.UUID
	}{
		{name: "mitra sendiri", filter: usecase.Filter{PartnershipID: &h.partnershipID}, want: []uuid.UUID{newer, older}},
		{name: "mitra lain kosong", filter: usecase.Filter{PartnershipID: &foreign}, want: []uuid.UUID{}},
		{name: "status terkonfirmasi", filter: usecase.Filter{Status: domain.StatusConfirmed}, want: []uuid.UUID{older}},
		{name: "status tercatat", filter: usecase.Filter{Status: domain.StatusRecorded}, want: []uuid.UUID{newer}},
		{name: "hari kedua", filter: usecase.Filter{List: kernel.ListFilter{From: &secondDay, To: &secondDay}}, want: []uuid.UUID{newer}},
		{name: "nama mitra", filter: usecase.Filter{List: kernel.ListFilter{Text: "bu sri"}}, want: []uuid.UUID{newer, older}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := h.listIDs(h.consignor, tc.filter); !sameIDs(got, tc.want...) {
				t.Fatalf("ids = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSpec26_8_CountListAfterCursorSkipsNewer(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	older, newer := h.twoCounts()
	page, _, err := h.counts.List(h.ctx, h.store, usecase.Filter{})
	if err != nil || len(page.Items) != 2 || page.Items[0].ID != newer {
		t.Fatalf("page = %+v err %v", page.Items, err)
	}
	after := kernel.Cursor{At: page.Items[0].OccurredAt, ID: newer}
	if got := h.listIDs(h.store, usecase.Filter{List: kernel.ListFilter{After: &after}}); !sameIDs(got, older) {
		t.Fatalf("after newer = %v, want only the older count", got)
	}
}

func TestBR_AUTHZ_02_CountListWithForeignPartnerIsEmpty(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.twoCounts()
	outsider := usecase.Actor{UserID: h.seed.User("Tono Saputra")}
	h.seed.Organization(testkit.Organization{Owner: outsider.UserID, Type: "STORE", Name: "Toko Tono", CityCode: testkit.CitySemarang})
	if got := h.listIDs(outsider, usecase.Filter{PartnershipID: &h.partnershipID}); len(got) != 0 {
		t.Fatalf("outsider sees %v", got)
	}
	noBusiness := usecase.Actor{UserID: h.seed.User("Wati Lestari")}
	if _, _, err := h.counts.List(h.ctx, noBusiness, usecase.Filter{}); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("user without business err = %v", err)
	}
}
