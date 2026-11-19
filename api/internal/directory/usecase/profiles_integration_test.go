//go:build integration

package usecase_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/directory/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *directoryHarness) slugOf(t *testing.T, orgID uuid.UUID) string {
	t.Helper()
	var slug string
	if err := h.seed.Pool.QueryRow(h.ctx, "SELECT slug FROM organizations WHERE id = $1", orgID).Scan(&slug); err != nil {
		t.Fatal(err)
	}
	return slug
}

func (h *directoryHarness) organization(name, kind string) uuid.UUID {
	owner := h.seed.User("Pemilik " + name)
	return h.seed.Organization(testkit.Organization{Owner: owner, Type: kind, Name: name, CityCode: testkit.CitySemarang})
}

func TestFR_PUB_02_ListedStoreProfileShowsOnlyPublicFields(t *testing.T) {
	h := newDirectoryHarness(t)
	storeID := h.organization("Warung Bu Sri", "STORE")
	h.seed.ListStore(testkit.ListedStore{ID: storeID, Kind: "WARUNG", Latitude: -6.97, Longitude: 110.42, Category: "ROTI_KUE_BASAH"})
	profiles := usecase.Profiles{Reader: store.New(h.seed.Pool)}
	profile, err := profiles.Store(h.ctx, h.slugOf(t, storeID))
	if err != nil {
		t.Fatal(err)
	}
	if profile.Name != "Warung Bu Sri" || profile.StoreKind != "WARUNG" || len(profile.Categories) != 1 {
		t.Fatalf("profile = %+v", profile)
	}
}

func TestBR_PUB_02_UnlistedProfilesAreNotFound(t *testing.T) {
	h := newDirectoryHarness(t)
	profiles := usecase.Profiles{Reader: store.New(h.seed.Pool)}
	hiddenStore := h.organization("Warung Tersembunyi", "STORE")
	hiddenConsignor := h.organization("Keripik Tersembunyi", "CONSIGNOR")
	if _, err := profiles.Store(h.ctx, h.slugOf(t, hiddenStore)); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("store err = %v, want not found", err)
	}
	if _, err := profiles.Consignor(h.ctx, h.slugOf(t, hiddenConsignor)); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("consignor err = %v, want not found", err)
	}
}

func TestFR_PUB_03_ConsignorProfileListsActiveProducts(t *testing.T) {
	h := newDirectoryHarness(t)
	profiles := usecase.Profiles{Reader: store.New(h.seed.Pool)}
	var consignorID uuid.UUID
	err := h.seed.Pool.QueryRow(h.ctx, "SELECT consignor_org_id FROM products WHERE sku = 'ROT-0001'").Scan(&consignorID)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := profiles.Consignor(h.ctx, h.slugOf(t, consignorID))
	if err != nil {
		t.Fatal(err)
	}
	if profile.Name != "Roti Mas Anton" || len(profile.Products) != 1 || profile.Products[0].SKU != "ROT-0001" {
		t.Fatalf("profile = %+v", profile)
	}
}

func TestFR_PUB_02_StoreProfileShowsLocationAndJoinDate(t *testing.T) {
	h := newDirectoryHarness(t)
	storeID := h.organization("Warung Bu Sri", "STORE")
	h.seed.ListStore(testkit.ListedStore{ID: storeID, Kind: "WARUNG", Latitude: -6.97, Longitude: 110.42})
	profiles := usecase.Profiles{Reader: store.New(h.seed.Pool)}
	profile, err := profiles.Store(h.ctx, h.slugOf(t, storeID))
	if err != nil {
		t.Fatal(err)
	}
	if profile.ID != storeID || profile.Location == nil || profile.JoinedAt.IsZero() || profile.PhotoFileIDs == nil {
		t.Fatalf("showcase = %+v", profile.Showcase)
	}
}

func TestFR_PUB_03_ConsignorProductsNameTheirCategory(t *testing.T) {
	h := newDirectoryHarness(t)
	profiles := usecase.Profiles{Reader: store.New(h.seed.Pool)}
	var consignorID uuid.UUID
	err := h.seed.Pool.QueryRow(h.ctx, "SELECT consignor_org_id FROM products WHERE sku = 'ROT-0001'").Scan(&consignorID)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := profiles.Consignor(h.ctx, h.slugOf(t, consignorID))
	if err != nil {
		t.Fatal(err)
	}
	if len(profile.Categories) != 1 || profile.Products[0].CategoryName == "" || profile.Location == nil {
		t.Fatalf("profile = %+v", profile)
	}
}
