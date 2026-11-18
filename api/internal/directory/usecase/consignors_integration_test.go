//go:build integration

package usecase_test

import (
	"strings"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *directoryHarness) consignor(name, product string, kmNorth float64) {
	sku := "PRD-" + strings.ToUpper(strings.ReplaceAll(name, " ", ""))[:6]
	owner := h.seed.User("Pemilik " + name)
	id := h.seed.Organization(testkit.Organization{Owner: owner, Type: "CONSIGNOR", Name: name, CityCode: testkit.CitySemarang})
	h.seed.PlaceOrganization(id, -6.9667+kmNorth/111.0, 110.4167)
	h.seed.Product(testkit.Product{ConsignorID: id, Name: product, SKU: sku, ShelfLifeDays: 3})
}

func TestFR_DIR_02_ConsignorsOrderedNearestFromDevice(t *testing.T) {
	h := newDirectoryHarness(t)
	h.consignor("Keripik Jauh", "Keripik Tempe", 8)
	h.consignor("Bakpia Dekat", "Bakpia Kacang", 1)
	device := &usecase.Point{Latitude: -6.9667, Longitude: 110.4167}
	result, err := h.service.SearchConsignors(h.ctx, usecase.Query{Origin: usecase.OriginDevice, Device: device})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Consignors) != 3 || result.Consignors[1].Name != "Bakpia Dekat" || result.Consignors[2].Name != "Keripik Jauh" {
		t.Fatalf("consignors = %+v", result.Consignors)
	}
	nearest := result.Consignors[1]
	if nearest.DistanceMeters == nil || nearest.Location == nil || nearest.ProductCount != 1 {
		t.Fatalf("BR-DIR-01 distance and location missing: %+v", nearest)
	}
}

func TestFR_DIR_08_ConsignorTextMatchesProductName(t *testing.T) {
	h := newDirectoryHarness(t)
	h.consignor("Dapur Bu Rini", "Bakpia Kacang Hijau", 2)
	h.consignor("Sambal Pak Joko", "Sambal Bawang", 3)
	result, err := h.service.SearchConsignors(h.ctx, usecase.Query{Text: "bakpia"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Consignors) != 1 || result.Consignors[0].Name != "Dapur Bu Rini" || !result.NeedsOrigin {
		t.Fatalf("result = %+v", result)
	}
}

func TestFR_DIR_06_HalalFilterHidesUncertifiedConsignors(t *testing.T) {
	h := newDirectoryHarness(t)
	h.consignor("Dapur Bu Rini", "Bakpia Kacang", 2)
	result, err := h.service.SearchConsignors(h.ctx, usecase.Query{IsHalalOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Consignors) != 0 {
		t.Fatalf("halal filter result = %+v", result.Consignors)
	}
}

func TestFR_DIR_05_StoreKindFilter(t *testing.T) {
	h := newDirectoryHarness(t)
	h.store("Warung Bu Sri", 1)
	result, err := h.service.SearchStores(h.ctx, usecase.Query{StoreKind: "KANTIN"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Stores) != 0 {
		t.Fatalf("kind filter result = %+v", result.Stores)
	}
	all, err := h.service.SearchStores(h.ctx, usecase.Query{StoreKind: "WARUNG"})
	if err != nil || len(all.Stores) != 1 || all.Stores[0].Location == nil {
		t.Fatalf("warung result = %+v err %v", all.Stores, err)
	}
}
