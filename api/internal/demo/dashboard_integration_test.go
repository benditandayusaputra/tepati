//go:build integration

package demo_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/demo"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	reportstore "github.com/benditandayusaputra/tepati/api/internal/report/adapter/store"
	reportusecase "github.com/benditandayusaputra/tepati/api/internal/report/usecase"
	settlementdomain "github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

var openSettlementStatuses = map[string]bool{
	settlementdomain.StatusIssued: true, settlementdomain.StatusPartiallyPaid: true, settlementdomain.StatusDisputed: true,
}

type demoOwner struct {
	email  string
	userID uuid.UUID
	orgID  uuid.UUID
}

type dashboardCheck struct {
	ctx    context.Context
	t      *testing.T
	seed   demo.Seeding
	report reportusecase.Service
}

func TestBR_RPT_03_DemoDashboardMatchesSettlementsAndJournal(t *testing.T) {
	ctx := context.Background()
	seed := seeding(t)
	if err := demo.Seed(ctx, seed); err != nil {
		t.Fatalf("seed: %v", err)
	}
	check := dashboardCheck{ctx: ctx, t: t, seed: seed, report: reportusecase.Service{Repository: reportstore.New(seed.Pool), Clock: seed.Clock}}
	for _, email := range []string{"penitip@demo.tepati.id", "toko@demo.tepati.id"} {
		check.matchesBooks(check.owner(email))
	}
}

func (c dashboardCheck) owner(email string) demoOwner {
	c.t.Helper()
	owner := demoOwner{email: email}
	err := c.seed.Pool.QueryRow(c.ctx, `SELECT u.id, m.organization_id FROM users u
		JOIN memberships m ON m.user_id = u.id AND m.role = 'OWNER' WHERE u.email = $1`, email).Scan(&owner.userID, &owner.orgID)
	if err != nil {
		c.t.Fatal(err)
	}
	return owner
}

func (c dashboardCheck) matchesBooks(owner demoOwner) {
	c.t.Helper()
	board, err := c.report.Dashboard(c.ctx, reportusecase.Actor{UserID: owner.userID})
	if err != nil {
		c.t.Fatalf("%s dashboard: %v", owner.email, err)
	}
	if unpaid := c.openSettlementsRemaining(owner); board.Aging.Unpaid.Amount != unpaid || unpaid == 0 {
		c.t.Errorf("%s unpaid = %d, settlements say %d", owner.email, board.Aging.Unpaid.Amount, unpaid)
	}
	if share := c.consignorShareInWindow(owner, board); board.Totals.ConsignorShare != share || share == 0 {
		c.t.Errorf("%s consignor share = %d, allocations say %d", owner.email, board.Totals.ConsignorShare, share)
	}
	period := ledgerusecase.Period{From: board.Period.From, To: board.Period.To}
	statements, err := c.seed.Services.Ledger.Statements(c.ctx, ledgerusecase.Actor{UserID: owner.userID}, period)
	if err != nil {
		c.t.Fatalf("%s statements: %v", owner.email, err)
	}
	if board.NetProfit == nil || *board.NetProfit != statements.Income.NetProfit {
		c.t.Errorf("%s net profit = %v, journal says %d", owner.email, board.NetProfit, statements.Income.NetProfit)
	}
}

func (c dashboardCheck) openSettlementsRemaining(owner demoOwner) int64 {
	c.t.Helper()
	page, err := c.seed.Services.Settlements.List(c.ctx, settlementusecase.Actor{UserID: owner.userID}, settlementusecase.Filter{})
	summaries := page.Items
	if err != nil {
		c.t.Fatal(err)
	}
	remaining := int64(0)
	for _, summary := range summaries {
		if openSettlementStatuses[summary.Status] {
			remaining += summary.Remaining()
		}
	}
	return remaining
}

func (c dashboardCheck) consignorShareInWindow(owner demoOwner, board reportusecase.Dashboard) int64 {
	c.t.Helper()
	from, to := board.Period.Bounds(board.Zone)
	var share int64
	err := c.seed.Pool.QueryRow(c.ctx, `SELECT COALESCE(sum(sa.consignor_share_amount), 0) FROM sale_allocations sa
		JOIN partnerships p ON p.id = sa.partnership_id
		WHERE $1 IN (p.consignor_org_id, p.store_org_id) AND sa.occurred_at >= $2 AND sa.occurred_at < $3`, owner.orgID, from, to).Scan(&share)
	if err != nil {
		c.t.Fatal(err)
	}
	return share
}
