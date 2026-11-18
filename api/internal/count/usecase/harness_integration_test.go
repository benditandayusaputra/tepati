//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var countingAt = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

type countHarness struct {
	t             *testing.T
	ctx           context.Context
	pool          *pgxpool.Pool
	clock         *testkit.ManualClock
	seed          testkit.Seeder
	counts        *usecase.Service
	drops         *dropusecase.Service
	settlements   *settlementusecase.Service
	disputes      *disputeusecase.Service
	store         usecase.Actor
	consignor     usecase.Actor
	partnershipID uuid.UUID
	consignorID   uuid.UUID
	rotiID        uuid.UUID
}

func newCountHarness(t *testing.T, schedule string) *countHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(countingAt)
	h := &countHarness{t: t, ctx: context.Background(), pool: pool, clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: countingAt}}
	ops := testkit.NewOperations(t, pool, clock)
	h.settlements, h.counts, h.drops, h.disputes = ops.Settlements, ops.Counts, ops.Drops, ops.Disputes
	h.seedPartnership(schedule)
	return h
}

func (h *countHarness) seedPartnership(schedule string) {
	h.store = usecase.Actor{UserID: h.seed.User("Sri Rahayu")}
	h.consignor = usecase.Actor{UserID: h.seed.User("Anton Wijaya")}
	storeID := h.seed.Organization(testkit.Organization{Owner: h.store.UserID, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	h.consignorID = h.seed.Organization(testkit.Organization{Owner: h.consignor.UserID, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	h.partnershipID = h.seed.Partnership(testkit.Partnership{StoreID: storeID, ConsignorID: h.consignorID})
	h.rotiID = h.seed.Product(testkit.Product{ConsignorID: h.consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	h.seed.Terms(h.partnershipID, schedule, testkit.Term{ProductID: h.rotiID, Model: "FIXED_DEPOSIT", RetailPrice: 2000, DepositPrice: 1750})
}

func (h *countHarness) drop(qty int) {
	h.t.Helper()
	_, err := h.drops.RecordByStore(h.ctx, dropusecase.Actor(h.store), dropusecase.StoreRecordInput{
		PartnershipID: h.partnershipID, Lines: []dropusecase.LineInput{{ProductID: h.rotiID, Qty: qty}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		h.t.Fatalf("seed drop: %v", err)
	}
}

func (h *countHarness) count(actor usecase.Actor, line usecase.LineInput) (uuid.UUID, error) {
	return h.counts.Record(h.ctx, actor, usecase.RecordInput{PartnershipID: h.partnershipID, Lines: []usecase.LineInput{line}, IdempotencyKey: uuid.NewString()})
}

func rotiLine(id uuid.UUID, expected, remaining, returned int) usecase.LineInput {
	line := usecase.LineInput{ProductID: id, ExpectedQty: expected, RemainingQty: remaining, ReturnedQty: returned}
	if returned > 0 {
		line.ReturnReason = domain.ReasonUnsold
	}
	return line
}

func (h *countHarness) only(settlements []settlementusecase.Summary) settlementusecase.Summary {
	h.t.Helper()
	if len(settlements) != 1 {
		h.t.Fatalf("settlements = %d, want 1", len(settlements))
	}
	return settlements[0]
}

func (h *countHarness) issueAt(at time.Time) []settlementusecase.Summary {
	h.t.Helper()
	h.clock.Set(at)
	if err := h.settlements.IssuePeriodic(h.ctx, "Asia/Jakarta"); err != nil {
		h.t.Fatal(err)
	}
	page, err := h.settlements.List(h.ctx, settlementusecase.Actor(h.store), settlementusecase.Filter{})
	if err != nil {
		h.t.Fatal(err)
	}
	return page.Items
}
