package dbtest

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

const urlVariable = "TEST_DATABASE_URL"

func NewSchema(t testing.TB) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv(urlVariable)
	if url == "" {
		t.Fatalf("%s wajib diisi untuk uji integrasi", urlVariable)
	}
	ctx := context.Background()
	schema := "it_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin := connect(t, url, "")
	prepareSchema(t, admin, schema)
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop schema %s: %v", schema, err)
		}
		admin.Close()
	})
	migrateSchema(t, url, schema)
	pool := connect(t, url, schema)
	t.Cleanup(pool.Close)
	return pool
}

func prepareSchema(t testing.TB, admin *pgxpool.Pool, schema string) {
	t.Helper()
	statements := []string{
		"CREATE EXTENSION IF NOT EXISTS postgis SCHEMA public",
		"CREATE EXTENSION IF NOT EXISTS pg_trgm SCHEMA public",
		"CREATE EXTENSION IF NOT EXISTS btree_gist SCHEMA public",
		"CREATE SCHEMA " + schema,
	}
	for _, statement := range statements {
		if _, err := admin.Exec(context.Background(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
}

func migrateSchema(t testing.TB, url, schema string) {
	t.Helper()
	config, err := pgx.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.RuntimeParams["search_path"] = searchPath(schema)
	if err := database.MigrateWithConfig(context.Background(), config); err != nil {
		t.Fatal(err)
	}
}

func connect(t testing.TB, url, schema string) *pgxpool.Pool {
	t.Helper()
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	if schema != "" {
		config.ConnConfig.RuntimeParams["search_path"] = searchPath(schema)
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	return pool
}

func searchPath(schema string) string {
	return fmt.Sprintf("%s,public", schema)
}
