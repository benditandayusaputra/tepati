//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/assembly"
	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	reportstore "github.com/benditandayusaputra/tepati/api/internal/report/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var soldAt = time.Date(2026, 12, 2, 4, 0, 0, 0, time.UTC)

type business struct {
	owner uuid.UUID
	orgID uuid.UUID
}

type supply struct {
	store       business
	partnership uuid.UUID
	productID   uuid.UUID
}

type reportHarness struct {
	t         *testing.T
	ctx       context.Context
	pool      *pgxpool.Pool
	clock     *testkit.ManualClock
	seed      testkit.Seeder
	ops       assembly.Operations
	report    *usecase.Service
	store     business
	consignor business
	kue       supply
}

func newReportHarness(t *testing.T) *reportHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(soldAt)
	h := &reportHarness{t: t, ctx: context.Background(), pool: pool, clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: soldAt}}
	h.ops = testkit.NewOperations(t, pool, clock)
	h.report = &usecase.Service{Repository: reportstore.New(pool), Clock: clock}
	h.store = h.business("Dedi Kurniawan", "STORE", "Toko Pak Dedi")
	h.consignor = h.business("Rina Kartika", "CONSIGNOR", "Kue Rina")
	h.kue = h.supply(h.store, h.consignor, testkit.Product{Name: "Kue Bawang 250 g", SKU: "KUE-0001", Category: "KUE_KERING_CAMILAN", ShelfLifeDays: 30})
	return h
}

func (h *reportHarness) business(ownerName, kind, name string) business {
	h.t.Helper()
	owner := h.seed.User(ownerName)
	orgID := h.seed.Organization(testkit.Organization{Owner: owner, Type: kind, Name: name, CityCode: testkit.CityDenpasar})
	return business{owner: owner, orgID: orgID}
}

func (h *reportHarness) supply(store, consignor business, product testkit.Product) supply {
	h.t.Helper()
	partnership := h.seed.Partnership(testkit.Partnership{StoreID: store.orgID, ConsignorID: consignor.orgID})
	product.ConsignorID = consignor.orgID
	productID := h.seed.Product(product)
	h.seed.Terms(partnership, "ON_COUNT", testkit.Term{ProductID: productID, Model: "COMMISSION", RetailPrice: 22500, CommissionBPS: 1750})
	return supply{store: store, partnership: partnership, productID: productID}
}

func (h *reportHarness) drop(line supply, qty int, expiresOn *time.Time) {
	h.t.Helper()
	_, err := h.ops.Drops.RecordByStore(h.ctx, dropusecase.Actor{UserID: line.store.owner}, dropusecase.StoreRecordInput{
		PartnershipID: line.partnership, Lines: []dropusecase.LineInput{{ProductID: line.productID, Qty: qty, ExpiresOn: expiresOn}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(line.store.owner, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		h.t.Fatalf("drop: %v", err)
	}
}

func (h *reportHarness) sell(line supply, qty int) {
	h.t.Helper()
	h.drop(line, qty, nil)
	h.count(line, qty, 0)
}

func (h *reportHarness) count(line supply, expected, remaining int) {
	h.t.Helper()
	_, err := h.ops.Counts.Record(h.ctx, countusecase.Actor{UserID: line.store.owner}, countusecase.RecordInput{
		PartnershipID: line.partnership, IdempotencyKey: uuid.NewString(),
		Lines: []countusecase.LineInput{{ProductID: line.productID, ExpectedQty: expected, RemainingQty: remaining}},
	})
	if err != nil {
		h.t.Fatalf("count: %v", err)
	}
}

func (h *reportHarness) sellThree() settlementusecase.Summary {
	h.t.Helper()
	h.sell(h.kue, 3)
	page, err := h.ops.Settlements.List(h.ctx, settlementusecase.Actor{UserID: h.store.owner}, settlementusecase.Filter{})
	summaries := page.Items
	if err != nil || len(summaries) != 1 {
		h.t.Fatalf("settlements = %d %v", len(summaries), err)
	}
	return summaries[0]
}

func (h *reportHarness) dashboard(owner uuid.UUID) usecase.Dashboard {
	h.t.Helper()
	board, err := h.report.Dashboard(h.ctx, usecase.Actor{UserID: owner})
	if err != nil {
		h.t.Fatalf("dashboard: %v", err)
	}
	return board
}
