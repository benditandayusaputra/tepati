//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/directory/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var searchedAt = time.Date(2026, 11, 30, 3, 0, 0, 0, time.UTC)

type directoryHarness struct {
	ctx      context.Context
	seed     testkit.Seeder
	service  *usecase.Service
	viewerID uuid.UUID
}

func newDirectoryHarness(t *testing.T) *directoryHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	h := &directoryHarness{
		ctx: context.Background(), seed: testkit.Seeder{T: t, Pool: pool, At: searchedAt},
		service: &usecase.Service{Repository: store.New(pool), Clock: testkit.NewClock(searchedAt)},
	}
	h.viewerID = h.seed.User("Anton Wijaya")
	consignorID := h.seed.Organization(testkit.Organization{Owner: h.viewerID, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	h.seed.ListStore(testkit.ListedStore{ID: consignorID, Kind: "WARUNG", Latitude: -6.9667, Longitude: 110.4167})
	h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	return h
}

func (h *directoryHarness) store(name string, kmNorth float64) {
	owner := h.seed.User("Pemilik " + name)
	id := h.seed.Organization(testkit.Organization{Owner: owner, Type: "STORE", Name: name, CityCode: testkit.CitySemarang})
	h.seed.ListStore(testkit.ListedStore{ID: id, Kind: "WARUNG", Latitude: -6.9667 + kmNorth/111.0, Longitude: 110.4167, Category: "ROTI_KUE_BASAH"})
}

func TestFR_DIR_03_StoresOrderedNearestFirst(t *testing.T) {
	h := newDirectoryHarness(t)
	h.store("Toko Jauh", 9)
	h.store("Warung Dekat", 1.2)
	h.store("Kantin Tengah", 4)
	result, err := h.service.SearchStores(h.ctx, usecase.Query{ViewerID: &h.viewerID})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, card := range result.Stores {
		names = append(names, card.Name)
	}
	want := []string{"Warung Dekat", "Kantin Tengah", "Toko Jauh"}
	if len(names) != 3 || names[0] != want[0] || names[1] != want[1] || names[2] != want[2] {
		t.Fatalf("order = %v, want %v", names, want)
	}
	first := result.Stores[0]
	if first.Match == nil || first.Match.Score < 50 || first.DistanceMeters == nil {
		t.Fatalf("FR-DIR-09 match missing: %+v", first)
	}
}

func TestBR_DIR_03_FewResultsWidenRadius(t *testing.T) {
	h := newDirectoryHarness(t)
	h.store("Warung Dekat", 1)
	h.store("Toko Jauh", 9)
	result, err := h.service.SearchStores(h.ctx, usecase.Query{ViewerID: &h.viewerID, RadiusKm: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsRadiusWider || len(result.Stores) != 2 {
		t.Fatalf("result = radius %d wider %v stores %d", result.RadiusKm, result.IsRadiusWider, len(result.Stores))
	}
}

func TestBR_DIR_04_AnonymousWithoutOriginAndSearchText(t *testing.T) {
	h := newDirectoryHarness(t)
	h.store("Warung Bu Sri", 1)
	h.store("Kantin Pak Darto", 2)
	result, err := h.service.SearchStores(h.ctx, usecase.Query{Text: "sri"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.NeedsOrigin || len(result.Stores) != 1 || result.Stores[0].Match != nil {
		t.Fatalf("result = %+v", result)
	}
	city, err := h.service.SearchStores(h.ctx, usecase.Query{Origin: usecase.OriginCity, CityCode: testkit.CitySemarang})
	if err != nil || city.NeedsOrigin || len(city.Stores) != 2 {
		t.Fatalf("city origin result = %+v err %v", city, err)
	}
	if _, err := h.service.SearchStores(h.ctx, usecase.Query{RadiusKm: 3}); err == nil {
		t.Fatal("unknown radius must fail")
	}
}
