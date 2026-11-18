//go:build integration

package demo_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/demo"
	taskstore "github.com/benditandayusaputra/tepati/api/internal/task/adapter/store"
	taskusecase "github.com/benditandayusaputra/tepati/api/internal/task/usecase"
)

type screenFact struct {
	name  string
	query string
	least int
}

var screenFacts = []screenFact{
	{"sesi selesai", "SELECT count(*) FROM jastip_sessions WHERE status = 'COMPLETED'", 1},
	{"sesi belanja", "SELECT count(*) FROM jastip_sessions WHERE status = 'SHOPPING'", 1},
	{"sesi terbuka", "SELECT count(*) FROM jastip_sessions WHERE status = 'OPEN'", 1},
	{"pesanan batal", "SELECT count(*) FROM jastip_orders WHERE status = 'CANCELLED'", 1},
	{"Tagihan Akhir ditinjau", "SELECT count(*) FROM jastip_orders WHERE status = 'BILLED'", 1},
	{"pengembalian dana", "SELECT count(*) FROM jastip_payments WHERE kind = 'REFUND' AND status = 'CONFIRMED'", 1},
	{"ulasan berbalas", "SELECT count(*) FROM jastip_reviews WHERE reply <> ''", 1},
	{"sanggahan terbuka", "SELECT count(*) FROM disputes WHERE status = 'OPEN'", 1},
	{"sanggahan selesai", "SELECT count(*) FROM disputes WHERE status <> 'OPEN'", 1},
	{"Setoran sebagian", "SELECT count(*) FROM settlements WHERE status = 'PARTIALLY_PAID'", 1},
	{"Setoran lewat tempo lama", "SELECT count(*) FROM settlements WHERE status = 'ISSUED' AND due_date < $1::date - 7", 1},
	{"ajuan disepakati", "SELECT count(*) FROM proposals WHERE status = 'ACCEPTED'", 1},
	{"ajuan terbuka", "SELECT count(*) FROM proposals WHERE status = 'OPEN'", 1},
	{"rencana antar", "SELECT count(DISTINCT status) FROM delivery_plans", 2},
	{"pengumuman tutup", "SELECT count(*) FROM store_closures", 1},
	{"alamat kirim pemesan", "SELECT count(*) FROM user_addresses a JOIN users u ON u.id = a.user_id WHERE u.email = 'pemesan@demo.tepati.id'", 2},
	{"aset tetap", "SELECT count(*) FROM fixed_assets", 3},
	{"periode ditutup", "SELECT count(*) FROM ledger_periods WHERE reopened_at IS NULL", 2},
	{"PPh final disetor", "SELECT count(*) FROM tax_estimates WHERE paid_on IS NOT NULL", 1},
	{"bulan berjurnal penitip", `SELECT count(DISTINCT date_trunc('month', je.entry_date)) FROM journal_entries je
		JOIN memberships m ON m.organization_id = je.organization_id JOIN users u ON u.id = m.user_id WHERE u.email = 'penitip@demo.tepati.id'`, 3},
	{"jurnal jastiper", `SELECT count(*) FROM journal_entries je JOIN memberships m ON m.organization_id = je.organization_id
		JOIN users u ON u.id = m.user_id WHERE u.email = 'jastiper@demo.tepati.id'`, 5},
	{"dokumen toko", `SELECT count(*) FROM documents d JOIN memberships m ON m.organization_id IN (d.offerer_org_id, d.acceptor_org_id)
		JOIN users u ON u.id = m.user_id WHERE u.email = 'toko@demo.tepati.id'`, 1},
	{"dokumen penitip", `SELECT count(*) FROM documents d JOIN memberships m ON m.organization_id IN (d.offerer_org_id, d.acceptor_org_id)
		JOIN users u ON u.id = m.user_id WHERE u.email = 'penitip@demo.tepati.id'`, 2},
	{"pemberitahuan pemesan", "SELECT count(*) FROM notifications n JOIN users u ON u.id = n.user_id WHERE u.email = 'pemesan@demo.tepati.id'", 3},
}

func TestSpec30_1_DemoFillsEveryMenuScreen(t *testing.T) {
	ctx := context.Background()
	seed := seeding(t)
	if err := demo.Seed(ctx, seed); err != nil {
		t.Fatalf("seed: %v", err)
	}
	for _, fact := range screenFacts {
		var total int
		if err := seed.Pool.QueryRow(ctx, fact.query, optionalToday(fact.query)...).Scan(&total); err != nil {
			t.Fatalf("%s: %v", fact.name, err)
		}
		if total < fact.least {
			t.Errorf("%s = %d, want at least %d", fact.name, total, fact.least)
		}
	}
}

func optionalToday(query string) []any {
	if strings.Contains(query, "$1") {
		return []any{seededAt}
	}
	return []any{}
}

func TestFR_DSH_01_DemoJastipTasksForJastiperAndBuyer(t *testing.T) {
	ctx := context.Background()
	seed := seeding(t)
	if err := demo.Seed(ctx, seed); err != nil {
		t.Fatalf("seed: %v", err)
	}
	inbox := taskusecase.Service{Repository: taskstore.New(seed.Pool), Clock: seed.Clock}
	wants := map[string][]string{
		"jastiper@demo.tepati.id": {"JASTIP_PAYMENT_REVIEW", "JASTIP_LINE_WAITING", "JASTIP_BILL_WAITING"},
		"pemesan@demo.tepati.id":  {"JASTIP_LINE_APPROVAL", "JASTIP_UPFRONT_PAY"},
		"ayu@demo.tepati.id":      {"JASTIP_BILL_REVIEW"},
	}
	for email, kinds := range wants {
		var userID uuid.UUID
		if err := seed.Pool.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", email).Scan(&userID); err != nil {
			t.Fatal(err)
		}
		box, err := inbox.Inbox(ctx, userID)
		if err != nil {
			t.Fatalf("%s inbox: %v", email, err)
		}
		seen := map[string]bool{}
		for _, task := range box.Tasks {
			seen[task.Kind] = true
		}
		for _, kind := range kinds {
			if !seen[kind] {
				t.Errorf("%s misses task %s, has %v", email, kind, seen)
			}
		}
	}
}
