//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/count/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	dropstore "github.com/benditandayusaputra/tepati/api/internal/drop/adapter/store"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	schedulestore "github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	settlementstore "github.com/benditandayusaputra/tepati/api/internal/settlement/adapter/store"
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
	writer := testkit.NewSealWriter(t)
	h := &countHarness{t: t, ctx: context.Background(), pool: pool, clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: countingAt}}
	h.settlements = &settlementusecase.Service{Store: settlementstore.New(pool, idgen.UUIDv7{}), Clock: clock, IDs: idgen.UUIDv7{}}
	counts, err := store.New(pool, idgen.UUIDv7{})
	if err != nil {
		t.Fatal(err)
	}
	h.counts = &usecase.Service{Store: counts, Settlements: h.settlements, Clock: clock, IDs: idgen.UUIDv7{}}
	drops, err := dropstore.New(pool, writer, idgen.UUIDv7{})
	if err != nil {
		t.Fatal(err)
	}
	schedule2 := &scheduleusecase.Service{Store: schedulestore.New(pool, writer), Clock: clock, IDs: idgen.UUIDv7{}}
	h.drops = &dropusecase.Service{Store: drops, Calendar: schedule2, Clock: clock, IDs: idgen.UUIDv7{}}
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
