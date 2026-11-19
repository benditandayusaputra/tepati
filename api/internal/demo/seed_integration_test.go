//go:build integration

package demo_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/assembly"
	"github.com/benditandayusaputra/tepati/api/internal/demo"
	filestore "github.com/benditandayusaputra/tepati/api/internal/files/adapter/store"
	fileusecase "github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	jastipdocuments "github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/documents"
	klgstore "github.com/benditandayusaputra/tepati/api/internal/klg/adapter/store"
	klgusecase "github.com/benditandayusaputra/tepati/api/internal/klg/usecase"
	ledgerdocuments "github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/documents"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/files"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	proposaldocuments "github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/documents"
	proposalstore "github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/store"
	proposalusecase "github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
	schedulestore "github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var seededAt = time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC)

type plainHasher struct{}

func (plainHasher) Hash(plain string) string {
	return "demo:" + plain
}

func seeding(t *testing.T) demo.Seeding {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := demo.NewClock(seededAt)
	writer := testkit.NewSealWriter(t)
	calendar := &scheduleusecase.Service{Store: schedulestore.New(pool, writer), Clock: clock, IDs: idgen.UUIDv7{}}
	inPerson := &klgusecase.Service{Repository: klgstore.New(pool), Master: []byte(testkit.InPersonMaster), Clock: clock}
	ops, err := assembly.NewOperations(assembly.OperationsDeps{Pool: pool, InPerson: inPerson, Sealer: writer, Schedule: calendar, Clock: clock, IDs: idgen.UUIDv7{}})
	if err != nil {
		t.Fatal(err)
	}
	documents := testkit.NewDocuments(t, pool, clock)
	ops.Jastip.Publisher = jastipdocuments.Publisher{Service: documents}
	ops.Ledger.Publisher = ledgerdocuments.Publisher{Service: documents}
	proposals, err := proposalstore.New(pool, idgen.UUIDv7{})
	if err != nil {
		t.Fatal(err)
	}
	storage, err := files.NewDiskStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	uploads := fileusecase.Service{Repository: filestore.New(pool), Storage: storage, Processor: filestore.Processor{}, Clock: clock, IDs: idgen.UUIDv7{}}
	return demo.Seeding{
		Pool: pool, Clock: clock, Hasher: plainHasher{}, Today: seededAt,
		Services: demo.Services{
			Drops: ops.Drops, Counts: ops.Counts, Settlements: ops.Settlements, Ledger: ops.Ledger, Jastip: ops.Jastip, Disputes: ops.Disputes,
			Deliveries: ops.Deliveries, Schedule: ops.Schedule, Files: uploads,
			Proposals: &proposalusecase.Service{Store: proposals, Documents: proposaldocuments.Signer{Service: documents}, Clock: clock, IDs: idgen.UUIDv7{}},
		},
	}
}

func TestSpec30_1_DemoSeedBuildsBalancedBooksAndOpenJastip(t *testing.T) {
	ctx := context.Background()
	seed := seeding(t)
	if err := demo.Seed(ctx, seed); err != nil {
		t.Fatalf("seed: %v", err)
	}
	var demoUsers, openSessions, paidSettlements, openSettlements int
	err := seed.Pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM users WHERE is_demo),
		(SELECT count(*) FROM jastip_sessions WHERE status = 'OPEN'),
		(SELECT count(*) FROM settlements WHERE status = 'PAID'),
		(SELECT count(*) FROM settlements WHERE status = 'ISSUED')`).Scan(&demoUsers, &openSessions, &paidSettlements, &openSettlements)
	if err != nil {
		t.Fatal(err)
	}
	if demoUsers < 4 || openSessions != demoBusinessesPerType || paidSettlements < 20 || openSettlements == 0 {
		t.Fatalf("users %d sessions %d paid %d open %d", demoUsers, openSessions, paidSettlements, openSettlements)
	}
	var bakerID string
	if err := seed.Pool.QueryRow(ctx, "SELECT id FROM users WHERE email = 'penitip@demo.tepati.id'").Scan(&bakerID); err != nil {
		t.Fatal(err)
	}
	statements, err := seed.Services.Ledger.Statements(ctx, ledgerusecase.Actor{UserID: mustUUID(t, bakerID)}, ledgerusecase.Period{
		From: seededAt.AddDate(0, -2, 0), To: seededAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	if statements.Trial.TotalDebit != statements.Trial.TotalCredit || statements.Trial.TotalDebit == 0 {
		t.Fatalf("AK-12 trial balance %d/%d", statements.Trial.TotalDebit, statements.Trial.TotalCredit)
	}
	for _, row := range statements.Trial.Rows {
		if row.Code == "1101" && row.Debit-row.Credit <= 0 {
			t.Fatalf("cash balance %d, want positive", row.Debit-row.Credit)
		}
	}
}

func TestSpec30_1_ResetRemovesDemoDataButKeepsRegions(t *testing.T) {
	ctx := context.Background()
	seed := seeding(t)
	if err := demo.Seed(ctx, seed); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := demo.Reset(ctx, seed.Pool); err != nil {
		t.Fatalf("reset: %v", err)
	}
	var users, cities int
	if err := seed.Pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM users), (SELECT count(*) FROM cities)").Scan(&users, &cities); err != nil {
		t.Fatal(err)
	}
	if users != 0 || cities == 0 {
		t.Fatalf("after reset users %d cities %d", users, cities)
	}
}

func mustUUID(t *testing.T, raw string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
