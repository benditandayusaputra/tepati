//go:build integration

package deadline_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

const kindPeriodic = "UJI_BERKALA"

func TestFR_STL_02_HandlerThatReschedulesItselfStaysPending(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.NewSchema(t)
	start := time.Date(2026, 11, 22, 13, 0, 0, 0, time.UTC)
	clock := testkit.NewClock(start)
	subject := uuid.New()
	engine := deadline.NewEngine(pool, clock, slog.New(slog.NewTextHandler(io.Discard, nil)))
	runs := 0
	engine.Register(kindPeriodic, deadline.HandlerFunc(func(ctx context.Context, due deadline.Due) error {
		runs++
		return deadline.Schedule(ctx, database.ExecutorOf(ctx, pool), deadline.Deadline{
			ID: uuid.New(), SubjectType: "UJI", SubjectID: subject, Kind: kindPeriodic, DueAt: due.DueAt.Add(24 * time.Hour), CreatedAt: start,
		})
	}))
	if err := deadline.Schedule(ctx, pool, deadline.Deadline{
		ID: uuid.New(), SubjectType: "UJI", SubjectID: subject, Kind: kindPeriodic, DueAt: start, CreatedAt: start,
	}); err != nil {
		t.Fatal(err)
	}
	for day := range 3 {
		clock.Set(start.Add(time.Duration(day) * 24 * time.Hour))
		if _, err := engine.RunDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if runs != 3 {
		t.Fatalf("periodic handler ran %d times, want 3", runs)
	}
}
