//go:build integration

package seal_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
)

const integrationSeed = "c2VlZC11amktc2VnZWwtdGVwYXRpLTMyLWJ5dGUhISE="

func appendEntries(t *testing.T, chainID uuid.UUID, count int) (*seal.Checker, func(string) error) {
	t.Helper()
	pool := dbtest.NewSchema(t)
	keyring, err := seal.NewKeyring(integrationSeed)
	if err != nil {
		t.Fatal(err)
	}
	writer := seal.NewWriter(keyring, idgen.UUIDv7{})
	ctx := context.Background()
	for index := range count {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			_, err := writer.Append(ctx, tx, seal.Input{
				ChainType: "PARTNERSHIP", ChainID: chainID, EventType: "CLOSURE_ANNOUNCED",
				EntityType: "store_closure", EntityID: uuid.New(), EntityNumber: "PT-202612-000" + string(rune('1'+index)),
				ContentHash: make([]byte, 32), OccurredAt: time.Date(2026, 12, 9, 5, 30, index, 999, time.UTC),
			})
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	checker := seal.NewChecker(pool, keyring.PublicKeys(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	exec := func(statement string) error {
		_, err := pool.Exec(ctx, statement)
		return err
	}
	return &checker, exec
}

func TestBR_SIG_03_AppendBuildsVerifiableChain(t *testing.T) {
	checker, _ := appendEntries(t, uuid.New(), 3)
	broken, err := checker.VerifyAllChains(context.Background())
	if err != nil || broken != 0 {
		t.Fatalf("want intact chain, got broken=%d err=%v", broken, err)
	}
}

func TestBR_SIG_04_SealsAreAppendOnly(t *testing.T) {
	_, exec := appendEntries(t, uuid.New(), 2)
	if err := exec("UPDATE seals SET entity_number = 'PT-PALSU'"); err == nil {
		t.Fatal("want update rejected")
	}
	if err := exec("DELETE FROM seals"); err == nil {
		t.Fatal("want delete rejected")
	}
}

func TestFR_SIG_04_DailyCheckDetectsBrokenChain(t *testing.T) {
	checker, exec := appendEntries(t, uuid.New(), 3)
	statement := "BEGIN; SET LOCAL tepati.demo_reset = 'on'; DELETE FROM seals WHERE seq = 2; COMMIT;"
	if err := exec(statement); err != nil {
		t.Fatal(err)
	}
	broken, err := checker.VerifyAllChains(context.Background())
	if err != nil || broken != 1 {
		t.Fatalf("want one broken chain, got broken=%d err=%v", broken, err)
	}
}
