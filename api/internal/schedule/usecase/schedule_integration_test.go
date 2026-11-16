//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

const (
	openFrom  = 8 * 60
	openUntil = 17 * 60
)

var setupAt = time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)

type scheduleHarness struct {
	t       *testing.T
	ctx     context.Context
	pool    *pgxpool.Pool
	clock   *testkit.ManualClock
	seed    testkit.Seeder
	service *usecase.Service
	checker seal.Checker
}

func newScheduleHarness(t *testing.T) *scheduleHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	keyring, err := seal.NewKeyring(testkit.SealSeed)
	if err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(setupAt)
	writer := seal.NewWriter(keyring, idgen.UUIDv7{})
	return &scheduleHarness{
		t: t, ctx: context.Background(), pool: pool, clock: clock,
		seed:    testkit.Seeder{T: t, Pool: pool, At: setupAt},
		service: &usecase.Service{Store: store.New(pool, writer), Clock: clock, IDs: idgen.UUIDv7{}},
		checker: seal.NewChecker(pool, keyring.PublicKeys(), slog.New(slog.NewTextHandler(io.Discard, nil))),
	}
}

type storeFixture struct {
	owner         usecase.Actor
	storeID       uuid.UUID
	consignor     usecase.Actor
	partnershipID uuid.UUID
}

func (h *scheduleHarness) storeWithPartner(cityCode string) storeFixture {
	h.t.Helper()
	owner := usecase.Actor{UserID: h.seed.User("Sari"), IP: "203.0.113.7"}
	storeID := h.seed.Organization(testkit.Organization{Owner: owner.UserID, Type: "STORE", Name: "Warung Bu Sari", CityCode: cityCode})
	consignor := usecase.Actor{UserID: h.seed.User("Rina"), IP: "203.0.113.8"}
	consignorID := h.seed.Organization(testkit.Organization{Owner: consignor.UserID, Type: "CONSIGNOR", Name: "Kue Rina", CityCode: cityCode})
	partnershipID := h.seed.Partnership(testkit.Partnership{StoreID: storeID, ConsignorID: consignorID})
	if err := h.service.SetWeeklyHours(h.ctx, owner, everyDayOpen()); err != nil {
		h.t.Fatalf("set weekly hours: %v", err)
	}
	return storeFixture{owner: owner, storeID: storeID, consignor: consignor, partnershipID: partnershipID}
}

func everyDayOpen() []domain.DayHours {
	days := make([]domain.DayHours, 0, 7)
	for weekday := time.Sunday; weekday <= time.Saturday; weekday++ {
		days = append(days, domain.DayHours{Weekday: weekday, Open: []domain.TimeRange{{Start: openFrom, End: openUntil}}})
	}
	return days
}

func thursdayClosure() usecase.ClosureRequest {
	return usecase.ClosureRequest{Kind: domain.ClosurePlanned, StartsLocal: "2026-12-10T00:00", EndsLocal: "2026-12-11T00:00"}
}

func (h *scheduleHarness) announce(fixture storeFixture, at time.Time, request usecase.ClosureRequest) usecase.ClosureResult {
	h.t.Helper()
	h.clock.Set(at)
	result, err := h.service.AnnounceClosure(h.ctx, fixture.owner, request)
	if err != nil {
		h.t.Fatalf("announce closure: %v", err)
	}
	return result
}

func TestBR_JDW_03_TimelinessAtZoneBoundaries(t *testing.T) {
	cases := []struct {
		name        string
		cityCode    string
		announcedAt time.Time
		want        domain.Timeliness
	}{
		{"WIB tepat pukul 17.00 sehari sebelumnya", testkit.CitySemarang, time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC), domain.TimelinessOnTime},
		{"WIB satu menit lewat batas", testkit.CitySemarang, time.Date(2026, 12, 9, 10, 1, 0, 0, time.UTC), domain.TimelinessLate},
		{"WITA tepat pukul 17.00 sehari sebelumnya", testkit.CityDenpasar, time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC), domain.TimelinessOnTime},
		{"WITA satu menit lewat batas", testkit.CityDenpasar, time.Date(2026, 12, 9, 9, 1, 0, 0, time.UTC), domain.TimelinessLate},
		{"WIT tepat pukul 17.00 sehari sebelumnya", testkit.CityJayapura, time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC), domain.TimelinessOnTime},
		{"WIT satu menit lewat batas", testkit.CityJayapura, time.Date(2026, 12, 9, 8, 1, 0, 0, time.UTC), domain.TimelinessLate},
		{"WIT diumumkan setelah toko buka", testkit.CityJayapura, time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), domain.TimelinessAfterStart},
	}
	h := newScheduleHarness(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h.clock.Set(setupAt)
			fixture := h.storeWithPartner(tc.cityCode)
			result := h.announce(fixture, tc.announcedAt, thursdayClosure())
			if len(result.Statuses) != 1 || result.Statuses[0].Timeliness != tc.want {
				t.Fatalf("want %s, got %+v", tc.want, result.Statuses)
			}
		})
	}
}

func TestBR_JDW_10_ClosureIsNumberedAndSealed(t *testing.T) {
	h := newScheduleHarness(t)
	fixture := h.storeWithPartner(testkit.CitySemarang)
	result := h.announce(fixture, time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), thursdayClosure())
	if result.Closure.Number != "PT-202612-0001" {
		t.Fatalf("want PT-202612-0001, got %s", result.Closure.Number)
	}
	if err := h.checker.VerifyEntity(h.ctx, "store_closure", result.Closure.ID); err != nil {
		t.Fatalf("want intact seal, got %v", err)
	}
	broken, err := h.checker.VerifyAllChains(h.ctx)
	if err != nil || broken != 0 {
		t.Fatalf("want intact chains, got broken=%d err=%v", broken, err)
	}
}

func TestFR_JDW_07_ShorteningKeepsOriginalTimeliness(t *testing.T) {
	h := newScheduleHarness(t)
	fixture := h.storeWithPartner(testkit.CitySemarang)
	original := h.announce(fixture, time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), thursdayClosure())
	h.clock.Set(time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC))
	shorter := thursdayClosure()
	shorter.EndsLocal = "2026-12-10T12:00"
	changed, err := h.service.ChangeClosure(h.ctx, fixture.owner, original.Closure.ID, shorter)
	if err != nil {
		t.Fatalf("change closure: %v", err)
	}
	if changed.Statuses[0].Timeliness != domain.TimelinessOnTime || changed.Closure.Number != "PT-202612-0002" {
		t.Fatalf("want inherited ON_TIME with new number, got %+v", changed)
	}
}

func TestFR_JDW_07_ExtendingIsJudgedAgain(t *testing.T) {
	h := newScheduleHarness(t)
	fixture := h.storeWithPartner(testkit.CitySemarang)
	original := h.announce(fixture, time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), thursdayClosure())
	h.clock.Set(time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC))
	longer := thursdayClosure()
	longer.StartsLocal = "2026-12-09T00:00"
	changed, err := h.service.ChangeClosure(h.ctx, fixture.owner, original.Closure.ID, longer)
	if err != nil {
		t.Fatalf("change closure: %v", err)
	}
	if changed.Statuses[0].Timeliness != domain.TimelinessAfterStart {
		t.Fatalf("want AFTER_START, got %+v", changed.Statuses)
	}
}

func TestFR_JDW_07_StartedClosureCannotBeCancelled(t *testing.T) {
	h := newScheduleHarness(t)
	fixture := h.storeWithPartner(testkit.CitySemarang)
	result := h.announce(fixture, time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), thursdayClosure())
	h.clock.Set(time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC))
	if _, err := h.service.CancelClosure(h.ctx, fixture.owner, result.Closure.ID); !errors.Is(err, domain.ErrClosureStarted) {
		t.Fatalf("want ErrClosureStarted, got %v", err)
	}
}

func TestFR_JDW_07_CancelledClosureLeavesCalendar(t *testing.T) {
	h := newScheduleHarness(t)
	fixture := h.storeWithPartner(testkit.CitySemarang)
	result := h.announce(fixture, time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), thursdayClosure())
	cancelled, err := h.service.CancelClosure(h.ctx, fixture.owner, result.Closure.ID)
	if err != nil || cancelled.CancelledAt == nil {
		t.Fatalf("want cancellation, got %+v err=%v", cancelled, err)
	}
	upcoming, err := h.service.UpcomingClosures(h.ctx, fixture.owner)
	if err != nil || len(upcoming) != 0 {
		t.Fatalf("want no upcoming closures, got %d err=%v", len(upcoming), err)
	}
}

func TestFR_JDW_06_PartnerSeesCalendarStrangerGetsNotFound(t *testing.T) {
	h := newScheduleHarness(t)
	fixture := h.storeWithPartner(testkit.CitySemarang)
	h.announce(fixture, time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), thursdayClosure())
	calendar, err := h.service.Calendar(h.ctx, fixture.consignor, fixture.storeID)
	if err != nil || len(calendar.Days) != domain.CalendarDays || len(calendar.Closures) != 1 {
		t.Fatalf("want 14 days with one closure, got %+v err=%v", calendar, err)
	}
	stranger := usecase.Actor{UserID: h.seed.User("Budi")}
	if _, err := h.service.Calendar(h.ctx, stranger, fixture.storeID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestFR_JDW_01_OnlyStoreManagesHours(t *testing.T) {
	h := newScheduleHarness(t)
	fixture := h.storeWithPartner(testkit.CitySemarang)
	if err := h.service.SetWeeklyHours(h.ctx, fixture.consignor, everyDayOpen()); !errors.Is(err, domain.ErrNotStore) {
		t.Fatalf("want ErrNotStore, got %v", err)
	}
}

func TestBR_JDW_02_HoursChangeTakesEffectTomorrow(t *testing.T) {
	h := newScheduleHarness(t)
	fixture := h.storeWithPartner(testkit.CitySemarang)
	if err := h.service.SetWeeklyHours(h.ctx, fixture.owner, everyDayOpen()[:6]); err != nil {
		t.Fatalf("set weekly hours: %v", err)
	}
	view, err := h.service.WeeklyHours(h.ctx, fixture.owner)
	if err != nil || view.Upcoming == nil || view.Current[time.Saturday].IsClosed() {
		t.Fatalf("want current hours kept and change upcoming, got %+v err=%v", view, err)
	}
}

func TestFR_JDW_08_PublicStatusShowsClosedToday(t *testing.T) {
	h := newScheduleHarness(t)
	fixture := h.storeWithPartner(testkit.CitySemarang)
	h.announce(fixture, time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), thursdayClosure())
	h.clock.Set(time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC))
	status, err := h.service.PublicStatus(h.ctx, "uji-"+fixture.storeID.String())
	if err != nil || status.Status.Kind != domain.StatusClosedToday {
		t.Fatalf("want CLOSED_TODAY, got %+v err=%v", status, err)
	}
	if _, err := h.service.PublicStatus(h.ctx, "tidak-ada"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
