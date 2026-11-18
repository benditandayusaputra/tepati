//go:build integration

package demo_test

import (
	"context"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/demo"
	reportstore "github.com/benditandayusaputra/tepati/api/internal/report/adapter/store"
	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
	reportusecase "github.com/benditandayusaputra/tepati/api/internal/report/usecase"
)

func TestBR_RPT_03_DemoSalesReportMatchesDashboard(t *testing.T) {
	ctx := context.Background()
	seed := seeding(t)
	if err := demo.Seed(ctx, seed); err != nil {
		t.Fatalf("seed: %v", err)
	}
	check := dashboardCheck{ctx: ctx, t: t, seed: seed, report: reportusecase.Service{Repository: reportstore.New(seed.Pool), Clock: seed.Clock}}
	for _, email := range []string{"penitip@demo.tepati.id", "toko@demo.tepati.id"} {
		check.reportMatchesDashboard(check.owner(email))
	}
}

func (c dashboardCheck) reportMatchesDashboard(owner demoOwner) {
	c.t.Helper()
	actor, last30 := reportusecase.Actor{UserID: owner.userID}, reportdomain.RangeRequest{Preset: reportdomain.PresetLast30}
	board, err := c.report.Dashboard(c.ctx, actor)
	if err != nil {
		c.t.Fatalf("%s dashboard: %v", owner.email, err)
	}
	sales, err := c.report.SalesReport(c.ctx, actor, last30)
	if err != nil {
		c.t.Fatalf("%s sales report: %v", owner.email, err)
	}
	got, want := sales.Totals, board.Totals
	if got.UnitsSold != want.UnitsSold || got.Gross != want.Gross || got.StoreShare != want.StoreShare || got.ConsignorShare != want.ConsignorShare || got.Gross == 0 {
		c.t.Errorf("%s sales report %+v, dashboard %+v", owner.email, got, want)
	}
	settlements, err := c.report.SettlementReport(c.ctx, actor, last30)
	if err != nil {
		c.t.Fatalf("%s settlement report: %v", owner.email, err)
	}
	if issued := c.issuedInWindow(owner, sales); settlements.Totals.AmountDue != issued || issued == 0 {
		c.t.Errorf("%s settlement report due %d, SQL says %d", owner.email, settlements.Totals.AmountDue, issued)
	}
}

func (c dashboardCheck) issuedInWindow(owner demoOwner, sales reportusecase.SalesReport) int64 {
	c.t.Helper()
	from, to := sales.Period.Bounds(sales.Zone)
	var due int64
	err := c.seed.Pool.QueryRow(c.ctx, `SELECT COALESCE(sum(st.amount_due), 0) FROM settlements st
		JOIN partnerships p ON p.id = st.partnership_id
		WHERE $1 IN (p.consignor_org_id, p.store_org_id) AND st.status NOT IN ('REPLACED', 'VOID')
			AND st.issued_at >= $2 AND st.issued_at < $3`, owner.orgID, from, to).Scan(&due)
	if err != nil {
		c.t.Fatal(err)
	}
	return due
}
