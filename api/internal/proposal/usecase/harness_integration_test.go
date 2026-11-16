//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/documents"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var proposedAt = time.Date(2026, 11, 30, 2, 0, 0, 0, time.UTC)

type proposalHarness struct {
	t           *testing.T
	ctx         context.Context
	pool        *pgxpool.Pool
	clock       *testkit.ManualClock
	seed        testkit.Seeder
	service     *usecase.Service
	consignor   usecase.Actor
	store       usecase.Actor
	consignorID uuid.UUID
	storeID     uuid.UUID
	rotiID      uuid.UUID
	keripikID   uuid.UUID
}

func newProposalHarness(t *testing.T) *proposalHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(proposedAt)
	repository, err := store.New(pool, idgen.UUIDv7{})
	if err != nil {
		t.Fatal(err)
	}
	h := &proposalHarness{t: t, ctx: context.Background(), pool: pool, clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: proposedAt}}
	h.service = &usecase.Service{
		Store: repository, Documents: documents.Signer{Service: testkit.NewDocuments(t, pool, clock)}, Clock: clock, IDs: idgen.UUIDv7{},
	}
	h.consignor = signer(h.seed.User("Anton Wijaya"))
	h.store = signer(h.seed.User("Sri Rahayu"))
	h.consignorID = h.seed.Organization(testkit.Organization{Owner: h.consignor.UserID, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	h.storeID = h.seed.Organization(testkit.Organization{Owner: h.store.UserID, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	h.rotiID = h.seed.Product(testkit.Product{ConsignorID: h.consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	h.keripikID = h.seed.Product(testkit.Product{ConsignorID: h.consignorID, Name: "Keripik Pedas", SKU: "KER-0001", Category: "KERIPIK_KERUPUK", ShelfLifeDays: 60})
	return h
}

func signer(userID uuid.UUID) usecase.Actor {
	return usecase.Actor{UserID: userID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: "PASSKEY", IP: "203.0.113.7", UserAgent: "uji"}
}

func pointer[T any](value T) *T {
	return &value
}

func standardTerms() domain.Terms {
	return domain.Terms{
		SettlementSchedule: domain.ScheduleOnCount, CountRhythm: domain.RhythmDaily, NoticeCutoffDays: 1,
		NoticeCutoffMinutes: domain.DefaultCutoffMinute, FailedDeliveryFee: domain.DefaultFailedFee,
		StandingWeekdays: []int{1, 2, 3, 4, 5, 6}, StandingWindow: &domain.Window{Start: 390, End: 450},
	}
}

func (h *proposalHarness) rotiOffer(deposit int64) usecase.OfferInput {
	return usecase.OfferInput{
		Terms:   standardTerms(),
		Items:   []usecase.ItemInput{{ProductID: h.rotiID, PricingModel: domain.ModelFixedDeposit, RetailPrice: 2000, DepositPrice: pointer(deposit)}},
		Message: "Roti kami dibuat tiap pagi.",
	}
}

func (h *proposalHarness) submit() uuid.UUID {
	h.t.Helper()
	id, err := h.service.Submit(h.ctx, h.consignor, usecase.SubmitInput{TargetOrgID: h.storeID, Kind: domain.KindNew, Offer: h.rotiOffer(1800)})
	if err != nil {
		h.t.Fatalf("submit: %v", err)
	}
	return id
}

func (h *proposalHarness) count(query string, args ...any) int {
	h.t.Helper()
	var total int
	if err := h.pool.QueryRow(h.ctx, query, args...).Scan(&total); err != nil {
		h.t.Fatalf("count: %v", err)
	}
	return total
}
