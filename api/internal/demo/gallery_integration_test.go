//go:build integration

package demo_test

import (
	"context"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/demo"
)

const minimumOrgPhotos = 2

func TestSpec30_1_DemoBusinessesAndProductsHaveRealPhotos(t *testing.T) {
	ctx := context.Background()
	seed := seeding(t)
	if err := demo.Seed(ctx, seed); err != nil {
		t.Fatalf("seed: %v", err)
	}
	rows, err := seed.Pool.Query(ctx, `SELECT o.name,
		(SELECT f.purpose FROM files f WHERE f.id = o.logo_file_id),
		(SELECT count(*) FROM org_photos p JOIN files f ON f.id = p.file_id
			WHERE p.organization_id = o.id AND f.purpose = 'ORG_PHOTO' AND f.visibility = 'PUBLIC')
		FROM organizations o WHERE o.is_demo ORDER BY o.name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	businesses := 0
	for rows.Next() {
		var name string
		var logoPurpose *string
		var photos int
		if err := rows.Scan(&name, &logoPurpose, &photos); err != nil {
			t.Fatal(err)
		}
		businesses++
		if logoPurpose == nil || *logoPurpose != "ORG_LOGO" || photos < minimumOrgPhotos {
			t.Errorf("%s logo %v photos %d", name, logoPurpose, photos)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if businesses == 0 {
		t.Fatal("no demo businesses seeded")
	}
	assertProductPhotos(ctx, t, seed)
}

func assertProductPhotos(ctx context.Context, t *testing.T, seed demo.Seeding) {
	t.Helper()
	var products, withPhoto int
	err := seed.Pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE f.purpose = 'PRODUCT_PHOTO')
		FROM products p LEFT JOIN files f ON f.id = p.photo_file_id`).Scan(&products, &withPhoto)
	if err != nil {
		t.Fatal(err)
	}
	if products == 0 || withPhoto != products {
		t.Fatalf("products %d with photo %d", products, withPhoto)
	}
}
