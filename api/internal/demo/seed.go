package demo

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	deliveryusecase "github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/demo/demodb"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	fileusecase "github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	jastipusecase "github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	proposalusecase "github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

const (
	Password        = "coba-tepati-2026"
	historyDays     = 30
	booksLeadMonths = 2
	zoneName        = "Asia/Jakarta"
)

type Clock struct {
	mu  sync.Mutex
	now time.Time
}

func NewClock(at time.Time) *Clock {
	return &Clock{now: at}
}

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *Clock) Set(at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = at
}

type PasswordHasher interface {
	Hash(plain string) string
}

type Uploader interface {
	Upload(ctx context.Context, input fileusecase.UploadInput) (fileusecase.Record, error)
}

type Services struct {
	Drops       *dropusecase.Service
	Counts      *countusecase.Service
	Settlements *settlementusecase.Service
	Ledger      *ledgerusecase.Service
	Jastip      *jastipusecase.Service
	Disputes    *disputeusecase.Service
	Deliveries  *deliveryusecase.Service
	Schedule    *scheduleusecase.Service
	Proposals   *proposalusecase.Service
	Files       Uploader
}

type Seeding struct {
	Pool     *pgxpool.Pool
	Clock    *Clock
	Hasher   PasswordHasher
	Services Services
	Today    time.Time
}

type seeder struct {
	Seeding
	ctx       context.Context
	zone      *time.Location
	cast      cast
	goods     goods
	neighbors neighbors
}

func Reset(ctx context.Context, pool *pgxpool.Pool) error {
	if err := demodb.New(pool).ResetAllData(ctx); err != nil {
		return fmt.Errorf("reset demo data: %w", err)
	}
	return nil
}

func Seed(ctx context.Context, seeding Seeding) error {
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		return fmt.Errorf("load demo zone: %w", err)
	}
	s := &seeder{Seeding: seeding, ctx: ctx, zone: zone}
	s.Clock.Set(s.bookStart())
	steps := []func() error{
		s.createCast, s.createGoods, s.createNeighbors, s.openBooks, s.keepMonthlyBooks, s.runHistory, s.stockNeighbors,
		s.runJastip, s.openNeighborJastip, s.proposePartnerships, s.planAhead, s.closeEndedMonths,
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	s.Clock.Set(seeding.Today)
	return nil
}

func (s *seeder) dayAt(day, minuteOfDay int) time.Time {
	local := s.Today.In(s.zone).AddDate(0, 0, day-historyDays)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, minuteOfDay, 0, 0, s.zone).UTC()
}

func (s *seeder) firstMonth() time.Time {
	local := s.Today.In(s.zone).AddDate(0, 0, -historyDays)
	return time.Date(local.Year(), local.Month()-booksLeadMonths, 1, 0, 0, 0, 0, s.zone)
}

func (s *seeder) currentMonth() time.Time {
	local := s.Today.In(s.zone)
	return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, s.zone)
}

func (s *seeder) bookStart() time.Time {
	return s.monthAt(s.firstMonth(), 1, morningMinute)
}

func (s *seeder) dateOf(at time.Time) time.Time {
	local := at.In(s.zone)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *seeder) monthAt(month time.Time, day, minuteOfDay int) time.Time {
	local := month.In(s.zone)
	return time.Date(local.Year(), local.Month(), day, 0, minuteOfDay, 0, 0, s.zone).UTC()
}

func (s *seeder) at(day, minuteOfDay int) {
	s.Clock.Set(s.dayAt(day, minuteOfDay))
}

func newKey() string {
	return uuid.NewString()
}
