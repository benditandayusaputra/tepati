//go:build integration

package usecase_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/drop/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
	schedulestore "github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var tuesdayMorning = time.Date(2026, 11, 30, 23, 30, 0, 0, time.UTC)

type dropHarness struct {
	t             *testing.T
	ctx           context.Context
	pool          *pgxpool.Pool
	clock         *testkit.ManualClock
	seed          testkit.Seeder
	service       *usecase.Service
	store         usecase.Actor
	consignor     usecase.Actor
	storeID       uuid.UUID
	partnershipID uuid.UUID
	rotiID        uuid.UUID
	checker       seal.Checker
}

func newDropHarness(t *testing.T) *dropHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(tuesdayMorning)
	writer := testkit.NewSealWriter(t)
	repository, err := store.New(pool, writer, idgen.UUIDv7{})
	if err != nil {
		t.Fatal(err)
	}
	keyring, err := seal.NewKeyring(testkit.SealSeed)
	if err != nil {
		t.Fatal(err)
	}
	schedule := &scheduleusecase.Service{Store: schedulestore.New(pool, writer), Clock: clock, IDs: idgen.UUIDv7{}}
	h := &dropHarness{
		t: t, ctx: context.Background(), pool: pool, clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: tuesdayMorning},
		service: &usecase.Service{Store: repository, Calendar: schedule, Clock: clock, IDs: idgen.UUIDv7{}},
		checker: seal.NewChecker(pool, keyring.PublicKeys(), slog.New(slog.NewTextHandler(io.Discard, nil))),
	}
	h.seedPartnership()
	return h
}

func (h *dropHarness) seedPartnership() {
	h.store = usecase.Actor{UserID: h.seed.User("Sri Rahayu")}
	h.consignor = usecase.Actor{UserID: h.seed.User("Anton Wijaya")}
	h.storeID = h.seed.Organization(testkit.Organization{Owner: h.store.UserID, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	consignorID := h.seed.Organization(testkit.Organization{Owner: h.consignor.UserID, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	h.partnershipID = h.seed.Partnership(testkit.Partnership{StoreID: h.storeID, ConsignorID: consignorID})
	h.rotiID = h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	h.seed.Terms(h.partnershipID, "ON_COUNT", testkit.Term{ProductID: h.rotiID, Model: "FIXED_DEPOSIT", RetailPrice: 2000, DepositPrice: 1750})
	h.seed.StoreHours(h.storeID, testkit.Hours{ClosedWeekdays: []time.Weekday{time.Sunday}, OpenFrom: 360, OpenUntil: 1260, ReceiveFrom: 360, ReceiveUntil: 540})
}

func (h *dropHarness) stock() int {
	h.t.Helper()
	var total int
	if err := h.pool.QueryRow(h.ctx, `SELECT COALESCE(sum(qty), 0) FROM stock_movements WHERE partnership_id = $1`, h.partnershipID).Scan(&total); err != nil {
		h.t.Fatal(err)
	}
	return total
}

func (h *dropHarness) status(dropID uuid.UUID) string {
	h.t.Helper()
	detail, err := h.service.Get(h.ctx, h.store, dropID)
	if err != nil {
		h.t.Fatal(err)
	}
	return detail.Drop.Status
}

func (h *dropHarness) storeRecord(qty int, key string) uuid.UUID {
	h.t.Helper()
	id, err := h.service.RecordByStore(h.ctx, h.store, usecase.StoreRecordInput{
		PartnershipID: h.partnershipID, Lines: []usecase.LineInput{{ProductID: h.rotiID, Qty: qty}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)}, IdempotencyKey: key,
	})
	if err != nil {
		h.t.Fatalf("record by store: %v", err)
	}
	return id
}

func (h *dropHarness) waybill(qty int) uuid.UUID {
	h.t.Helper()
	result, err := h.service.CreateWaybill(h.ctx, h.consignor, usecase.WaybillInput{
		PartnershipID: h.partnershipID, Lines: []usecase.LineInput{{ProductID: h.rotiID, Qty: qty}}, DeliveryMethod: domain.DeliveryCourier,
		Courier:      usecase.Courier{Name: "Budi", Service: "Ojek daring", Ref: "OJK-123"},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.consignor.UserID, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		h.t.Fatalf("create waybill: %v", err)
	}
	return result.DropID
}
