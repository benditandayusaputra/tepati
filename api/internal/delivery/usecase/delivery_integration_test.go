//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/assembly"
	"github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
	"github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	scheduledomain "github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var tuesdayMorning = time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC)

type deliveryHarness struct {
	t             *testing.T
	ctx           context.Context
	pool          *pgxpool.Pool
	clock         *testkit.ManualClock
	seed          testkit.Seeder
	ops           assembly.Operations
	store         usecase.Actor
	consignor     usecase.Actor
	storeID       uuid.UUID
	partnershipID uuid.UUID
}

func newDeliveryHarness(t *testing.T) *deliveryHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(tuesdayMorning)
	h := &deliveryHarness{t: t, ctx: context.Background(), pool: pool, clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: tuesdayMorning}}
	h.ops = testkit.NewOperations(t, pool, clock)
	h.store = usecase.Actor{UserID: h.seed.User("Sri Rahayu")}
	h.consignor = usecase.Actor{UserID: h.seed.User("Anton Wijaya")}
	h.storeID = h.seed.Organization(testkit.Organization{Owner: h.store.UserID, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	consignorID := h.seed.Organization(testkit.Organization{Owner: h.consignor.UserID, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	h.partnershipID = h.seed.Partnership(testkit.Partnership{StoreID: h.storeID, ConsignorID: consignorID})
	roti := h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	h.seed.Terms(h.partnershipID, "ON_COUNT", testkit.Term{ProductID: roti, Model: "FIXED_DEPOSIT", RetailPrice: 2000, DepositPrice: 1750})
	h.seed.StoreHours(h.storeID, testkit.Hours{ClosedWeekdays: []time.Weekday{time.Sunday}, OpenFrom: 360, OpenUntil: 1260, ReceiveFrom: 360, ReceiveUntil: 540})
	return h
}

func (h *deliveryHarness) request(start, end string) (uuid.UUID, error) {
	return h.ops.Deliveries.Request(h.ctx, h.consignor, usecase.RequestInput{PartnershipID: h.partnershipID, StartLocal: start, EndLocal: end})
}

func (h *deliveryHarness) status(planID uuid.UUID) string {
	h.t.Helper()
	plan, err := h.ops.Deliveries.Get(h.ctx, h.consignor, planID)
	if err != nil {
		h.t.Fatal(err)
	}
	return plan.Status
}

func TestBR_ANT_02_EC_93_PlanFortyMinutesBeforeWindowRejected(t *testing.T) {
	h := newDeliveryHarness(t)
	h.clock.Set(time.Date(2026, 12, 8, 23, 50, 0, 0, time.UTC))
	if _, err := h.request("2026-12-09T07:30", "2026-12-09T08:30"); !errors.Is(err, domain.ErrTooSoon) {
		t.Fatalf("err = %v, want PLAN_TOO_SOON", err)
	}
}

func TestBR_ANT_01_EC_94_OverlappingPlansRejected(t *testing.T) {
	h := newDeliveryHarness(t)
	if _, err := h.request("2026-12-09T06:30", "2026-12-09T07:30"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.request("2026-12-09T07:00", "2026-12-09T08:00"); !errors.Is(err, domain.ErrOverlap) {
		t.Fatalf("err = %v, want PLAN_OVERLAP", err)
	}
	if _, err := h.request("2026-12-13T06:30", "2026-12-13T07:30"); !errors.Is(err, domain.ErrStoreClosed) {
		t.Fatalf("sunday err = %v, want STORE_CLOSED", err)
	}
}

func TestFR_ANT_03_ConfirmThenClosureCancelsPlan(t *testing.T) {
	h := newDeliveryHarness(t)
	planID, err := h.request("2026-12-09T06:30", "2026-12-09T07:30")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.ops.Deliveries.Confirm(h.ctx, h.store, planID); err != nil {
		t.Fatal(err)
	}
	_, err = h.ops.Schedule.AnnounceClosure(h.ctx, scheduleusecase.Actor{UserID: h.store.UserID}, scheduleusecase.ClosureRequest{
		Kind: scheduledomain.ClosurePlanned, StartsLocal: "2026-12-09T00:00", EndsLocal: "2026-12-10T00:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := h.status(planID); got != domain.StatusCancelledByClosure {
		t.Fatalf("status = %s, want CANCELLED_BY_CLOSURE", got)
	}
	var urgent int
	err = h.pool.QueryRow(h.ctx, `SELECT count(*) FROM notifications WHERE urgency = 'URGENT' AND type = 'CLOSURE_ANNOUNCED'`).Scan(&urgent)
	if err != nil || urgent == 0 {
		t.Fatalf("urgent closure notices = %d, %v", urgent, err)
	}
}

func TestBR_ANT_02_UnansweredAfterDeadline(t *testing.T) {
	h := newDeliveryHarness(t)
	planID, err := h.request("2026-12-09T06:30", "2026-12-09T07:30")
	if err != nil {
		t.Fatal(err)
	}
	h.clock.Set(time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC))
	if err := h.ops.Deliveries.ExpireAnswer(h.ctx, planID); err != nil {
		t.Fatal(err)
	}
	if got := h.status(planID); got != domain.StatusUnanswered {
		t.Fatalf("status = %s, want UNANSWERED", got)
	}
}

func TestE2E_10_FailedDeliveryChargedAfterSilenceIntoNextSettlement(t *testing.T) {
	h := newDeliveryHarness(t)
	h.clock.Set(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	photo := h.seed.EvidenceFile(h.consignor.UserID, filesdomain.SourceCamera)
	failedID, err := h.ops.Deliveries.RecordFailed(h.ctx, h.consignor, usecase.FailedInput{
		PartnershipID: h.partnershipID, Reason: domain.ReasonStoreClosed, PhotoFileID: photo,
	})
	if err != nil {
		t.Fatal(err)
	}
	h.clock.Set(h.clock.Now().Add(domain.RejectWindow))
	if err := h.ops.Deliveries.ChargeAfterWindow(h.ctx, failedID); err != nil {
		t.Fatal(err)
	}
	var unsettled int64
	err = h.pool.QueryRow(h.ctx, `SELECT COALESCE(sum(amount), 0) FROM settlement_charges WHERE source_id = $1 AND settlement_id IS NULL`, failedID).Scan(&unsettled)
	if err != nil || unsettled != 10000 {
		t.Fatalf("charge = %d, %v, want 10000 waiting for next settlement", unsettled, err)
	}
	h.clock.Set(h.clock.Now().Add(domain.ChargeFallbackDelay))
	if err := h.ops.Settlements.IssueChargeFallback(h.ctx, h.partnershipID); err != nil {
		t.Fatal(err)
	}
	var due int64
	if err := h.pool.QueryRow(h.ctx, `SELECT amount_due FROM settlements WHERE partnership_id = $1`, h.partnershipID).Scan(&due); err != nil || due != 10000 {
		t.Fatalf("compensation settlement = %d, %v", due, err)
	}
}

func TestBR_ANT_05_FailedDeliveryOutsideReceivingHoursRejected(t *testing.T) {
	h := newDeliveryHarness(t)
	h.clock.Set(time.Date(2026, 12, 9, 6, 0, 0, 0, time.UTC))
	photo := h.seed.EvidenceFile(h.consignor.UserID, filesdomain.SourceCamera)
	_, err := h.ops.Deliveries.RecordFailed(h.ctx, h.consignor, usecase.FailedInput{
		PartnershipID: h.partnershipID, Reason: domain.ReasonStoreClosed, PhotoFileID: photo,
	})
	if !errors.Is(err, domain.ErrOutsideHours) {
		t.Fatalf("err = %v, want OUTSIDE_RECEIVING_HOURS", err)
	}
}
