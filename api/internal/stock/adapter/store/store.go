package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/stock/adapter/store/stockdb"
	"github.com/benditandayusaputra/tepati/api/internal/stock/usecase"
)

type Repository struct {
	queries *stockdb.Queries
}

func New(pool *pgxpool.Pool) Repository {
	return Repository{queries: stockdb.New(pool)}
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
	if err != nil {
		return usecase.Organization{}, fmt.Errorf("load zone: %w", err)
	}
	return usecase.Organization{ID: row.ID, Type: row.Type, Zone: zone}, nil
}

func (r Repository) Batches(ctx context.Context, partnershipID, orgID uuid.UUID) ([]usecase.Batch, error) {
	rows, err := r.queries.PartnershipBatches(ctx, stockdb.PartnershipBatchesParams{PartnershipID: partnershipID, OrgID: orgID})
	if err != nil {
		return nil, fmt.Errorf("list partnership batches: %w", err)
	}
	batches := make([]usecase.Batch, 0, len(rows))
	for _, row := range rows {
		batch := usecase.Batch{
			ID: row.ID, ProductID: row.ProductID, ProductName: row.ProductName, SKU: row.Sku, Unit: row.Unit,
			ShelfLifeDays: database.OptionalInt(row.ShelfLifeDays), ExpiresOn: row.ExpiryDate, DropID: row.DropID,
			DropNumber: row.DropNumber, Remaining: int(row.Remaining),
		}
		if row.StockedAt != nil {
			batch.StockedAt = *row.StockedAt
		}
		batches = append(batches, batch)
	}
	return batches, nil
}

func (r Repository) Combined(ctx context.Context, orgID uuid.UUID) ([]usecase.Holding, error) {
	rows, err := r.queries.CombinedStock(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("combined stock: %w", err)
	}
	holdings := make([]usecase.Holding, 0, len(rows))
	for _, row := range rows {
		nearest, err := nearestExpiryOf(row.NearestExpiry)
		if err != nil {
			return nil, err
		}
		holdings = append(holdings, usecase.Holding{
			ProductID: row.ProductID, ProductName: row.ProductName, Unit: row.Unit, PhotoFileID: row.PhotoFileID, PartnershipID: row.PartnershipID,
			PartnerName: row.PartnerName, Units: int(row.Units), ShelfLifeDays: database.OptionalInt(row.ShelfLifeDays),
			NearestExpiry: nearest,
		})
	}
	return holdings, nil
}

func nearestExpiryOf(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return nil, fmt.Errorf("parse nearest expiry: %w", err)
	}
	return &date, nil
}

func (r Repository) Card(ctx context.Context, request usecase.CardRequest) ([]usecase.Movement, error) {
	rows, err := r.queries.StockCard(ctx, stockdb.StockCardParams{PartnershipID: request.PartnershipID, ProductID: request.ProductID, OrgID: request.OrgID})
	if err != nil {
		return nil, fmt.Errorf("stock card: %w", err)
	}
	movements := make([]usecase.Movement, 0, len(rows))
	for _, row := range rows {
		movements = append(movements, usecase.Movement{
			Type: row.Type, Qty: int(row.Qty), OccurredAt: row.OccurredAt, SourceType: row.SourceType, SourceID: row.SourceID,
			SourceNumber: row.SourceNumber,
		})
	}
	return movements, nil
}

func (r Repository) IsParty(ctx context.Context, partnershipID, orgID uuid.UUID) (bool, error) {
	isParty, err := r.queries.IsPartnershipParty(ctx, stockdb.IsPartnershipPartyParams{PartnershipID: partnershipID, OrgID: orgID})
	if err != nil {
		return false, fmt.Errorf("check partnership party: %w", err)
	}
	return isParty, nil
}
