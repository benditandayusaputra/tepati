//go:build integration

package usecase_test

import (
	"slices"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
	"github.com/benditandayusaputra/tepati/api/internal/org/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

const productBlocker = "satu produk aktif"

func (h *orgHarness) blockers(actor usecase.Actor) []string {
	h.t.Helper()
	mine, err := h.service.Mine(h.ctx, actor)
	if err != nil {
		h.t.Fatal(err)
	}
	return mine.ListingBlockers
}

func TestBR_ORG_05_ConsignorWithActiveProductCanBeListed(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	created := h.create(actor, domain.TypeConsignor, "Kue Sari", testkit.CitySemarang)
	if err := h.service.SetLocation(h.ctx, actor, domain.Coordinates{Latitude: -6.98, Longitude: 110.41}); err != nil {
		t.Fatal(err)
	}
	if blockers := h.blockers(actor); !slices.Equal(blockers, []string{productBlocker}) {
		t.Fatalf("want only the product blocker, got %v", blockers)
	}
	h.seed.Product(testkit.Product{ConsignorID: created.ID, Name: "Roti Sobek", SKU: "ROTI-001", ShelfLifeDays: 3})
	if blockers := h.blockers(actor); len(blockers) != 0 {
		t.Fatalf("want no blockers, got %v", blockers)
	}
	if err := h.service.SetListed(h.ctx, actor, true); err != nil {
		t.Fatal(err)
	}
}
