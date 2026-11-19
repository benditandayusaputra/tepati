//go:build integration

package demo_test

import (
	"context"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/demo"
)

const (
	demoBusinessesPerType = 6
	minimumConsignorGoods = 3
)

const rosterQuery = `SELECT o.type, count(*),
	count(*) FILTER (WHERE o.is_listed AND u.is_demo AND u.status = 'ACTIVE' AND u.email_verified_at IS NOT NULL
		AND u.password_hash = $1),
	count(*) FILTER (WHERE o.type <> 'JASTIPER' OR EXISTS (SELECT 1 FROM jastip_sessions s
		WHERE s.jastiper_org_id = o.id AND s.status = 'OPEN'
		AND EXISTS (SELECT 1 FROM jastip_catalog_items i WHERE i.session_id = s.id))),
	count(*) FILTER (WHERE o.type <> 'CONSIGNOR' OR (SELECT count(*) FROM products p JOIN files f ON f.id = p.photo_file_id
		WHERE p.consignor_org_id = o.id AND f.purpose = 'PRODUCT_PHOTO' AND p.suggested_retail_price > 0) >= $2),
	count(*) FILTER (WHERE o.type <> 'STORE' OR EXISTS (SELECT 1 FROM partnerships p WHERE p.store_org_id = o.id
		AND (SELECT COALESCE(sum(m.qty), 0) FROM stock_movements m WHERE m.partnership_id = p.id) > 0))
	FROM organizations o
	JOIN memberships m ON m.organization_id = o.id AND m.role = 'OWNER'
	JOIN users u ON u.id = m.user_id
	WHERE o.is_demo GROUP BY o.type ORDER BY o.type`

type rosterRow struct {
	total, owners, openSessions, stockedGoods, stockedShelves int
}

func TestSpec30_1_DemoHasSixBusinessesPerRoleEachWithItsOwnAccount(t *testing.T) {
	ctx := context.Background()
	seed := seeding(t)
	if err := demo.Seed(ctx, seed); err != nil {
		t.Fatalf("seed: %v", err)
	}
	rows, err := seed.Pool.Query(ctx, rosterQuery, "demo:"+demo.Password, minimumConsignorGoods)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	kinds := map[string]bool{}
	for rows.Next() {
		var kind string
		var row rosterRow
		if err := rows.Scan(&kind, &row.total, &row.owners, &row.openSessions, &row.stockedGoods, &row.stockedShelves); err != nil {
			t.Fatal(err)
		}
		kinds[kind] = true
		assertRoster(t, kind, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(kinds) != 3 {
		t.Fatalf("business types %v, want STORE, CONSIGNOR, JASTIPER", kinds)
	}
}

func assertRoster(t *testing.T, kind string, row rosterRow) {
	t.Helper()
	if row.total != demoBusinessesPerType {
		t.Errorf("%s businesses %d, want %d", kind, row.total, demoBusinessesPerType)
	}
	checks := map[string]int{
		"listed with demo owner who can sign in": row.owners, "open jastip session with catalog": row.openSessions,
		"three priced products with photos": row.stockedGoods, "consigned stock on the shelf": row.stockedShelves,
	}
	for name, passed := range checks {
		if passed != row.total {
			t.Errorf("%s: %d of %d have %s", kind, passed, row.total, name)
		}
	}
}
