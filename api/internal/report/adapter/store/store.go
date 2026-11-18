package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/report/adapter/store/reportdb"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
)

type Repository struct {
	queries *reportdb.Queries
}

func New(pool *pgxpool.Pool) Repository {
	return Repository{queries: reportdb.New(pool)}
}

func wrap(err error, action string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

func (r Repository) OwnedOrganization(ctx context.Context, userID uuid.UUID) (usecase.Organization, error) {
	row, err := r.queries.GetOwnedOrganization(ctx, userID)
	if database.IsNoRows(err) {
		return usecase.Organization{}, kernel.ErrNotFound
	}
	if err != nil {
		return usecase.Organization{}, fmt.Errorf("get owned organization: %w", err)
	}
	zone, err := time.LoadLocation(row.Timezone)
	return usecase.Organization{ID: row.ID, Type: row.Type, Zone: zone}, wrap(err, "load organization zone")
}

func (r Repository) SalesTotals(ctx context.Context, scope usecase.Scope) (usecase.SalesTotals, error) {
	from, to := scope.Period.Bounds(scope.Zone)
	row, err := r.queries.SalesTotals(ctx, reportdb.SalesTotalsParams{OrgID: scope.OrgID, FromAt: from, ToAt: to})
	return usecase.SalesTotals{
		UnitsSold: row.UnitsSold, Gross: row.GrossAmount, StoreShare: row.StoreShareAmount, ConsignorShare: row.ConsignorShareAmount,
	}, wrap(err, "sales totals")
}

func (r Repository) DailySales(ctx context.Context, scope usecase.Scope) ([]usecase.DailySale, error) {
	from, to := scope.Period.Bounds(scope.Zone)
	rows, err := r.queries.DailySales(ctx, reportdb.DailySalesParams{Timezone: scope.Zone.String(), OrgID: scope.OrgID, FromAt: from, ToAt: to})
	sales := make([]usecase.DailySale, 0, len(rows))
	for _, row := range rows {
		sales = append(sales, usecase.DailySale{Date: row.Day, UnitsSold: row.UnitsSold, Gross: row.GrossAmount, OwnShare: row.OwnShareAmount})
	}
	return sales, wrap(err, "daily sales")
}

func (r Repository) TopSales(ctx context.Context, scope usecase.Scope, limit int32) (usecase.TopSales, error) {
	from, to := scope.Period.Bounds(scope.Zone)
	productRows, err := r.queries.TopProducts(ctx, reportdb.TopProductsParams{OrgID: scope.OrgID, FromAt: from, ToAt: to, RowLimit: limit})
	if err != nil {
		return usecase.TopSales{}, fmt.Errorf("top products: %w", err)
	}
	partnerRows, err := r.queries.TopPartners(ctx, reportdb.TopPartnersParams{OrgID: scope.OrgID, FromAt: from, ToAt: to, RowLimit: limit})
	top := usecase.TopSales{
		Products: make([]usecase.ProductRank, 0, len(productRows)),
		Partners: make([]usecase.PartnerRank, 0, len(partnerRows)),
	}
	for _, row := range productRows {
		top.Products = append(top.Products, usecase.ProductRank{
			ProductID: row.ProductID, ProductName: row.ProductName,
			UnitsSold: row.UnitsSold, Gross: row.GrossAmount, OwnShare: row.OwnShareAmount,
		})
	}
	for _, row := range partnerRows {
		top.Partners = append(top.Partners, usecase.PartnerRank{
			PartnerOrgID: row.PartnerOrgID, PartnerName: row.PartnerName,
			UnitsSold: row.UnitsSold, Gross: row.GrossAmount, OwnShare: row.OwnShareAmount,
		})
	}
	return top, wrap(err, "top partners")
}
