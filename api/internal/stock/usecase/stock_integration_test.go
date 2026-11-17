//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/stock/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/stock/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var stockAt = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

func TestBR_AUTHZ_02_OutsiderGetsNotFoundForPartnershipStock(t *testing.T) {
	pool := dbtest.NewSchema(t)
	seed := testkit.Seeder{T: t, Pool: pool, At: stockAt}
	service := &usecase.Service{Repository: store.New(pool), Clock: testkit.NewClock(stockAt)}
	storeOwner, consignorOwner, outsiderOwner := seed.User("Sri Rahayu"), seed.User("Anton Wijaya"), seed.User("Dewi Lestari")
	storeID := seed.Organization(testkit.Organization{Owner: storeOwner, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	consignorID := seed.Organization(testkit.Organization{Owner: consignorOwner, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	seed.Organization(testkit.Organization{Owner: outsiderOwner, Type: "CONSIGNOR", Name: "Kue Bolu Dewi", CityCode: testkit.CitySemarang})
	partnershipID := seed.Partnership(testkit.Partnership{StoreID: storeID, ConsignorID: consignorID})
	ctx := context.Background()

	if _, err := service.PartnershipStock(ctx, usecase.Actor{UserID: storeOwner}, partnershipID); err != nil {
		t.Fatalf("party read: %v", err)
	}
	outsider := usecase.Actor{UserID: outsiderOwner}
	if _, err := service.PartnershipStock(ctx, outsider, partnershipID); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("outsider batches err = %v, want not found", err)
	}
	if _, err := service.Card(ctx, outsider, partnershipID, uuid.New()); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("outsider card err = %v, want not found", err)
	}
}
