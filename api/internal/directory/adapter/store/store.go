package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/directory/adapter/store/directorydb"
	"github.com/benditandayusaputra/tepati/api/internal/directory/domain"
	"github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

type Repository struct {
	queries *directorydb.Queries
}

func New(pool *pgxpool.Pool) Repository {
	return Repository{queries: directorydb.New(pool)}
}

func (r Repository) Viewer(ctx context.Context, userID uuid.UUID) (usecase.Viewer, error) {
	row, err := r.queries.GetViewer(ctx, userID)
	if database.IsNoRows(err) {
		return usecase.Viewer{}, kernel.ErrNotFound
	}
	if err != nil {
		return usecase.Viewer{}, fmt.Errorf("get directory viewer: %w", err)
	}
	viewer := usecase.Viewer{
		OrgID: row.ID, Type: row.Type, ReachKm: int(row.DeliveryRadiusKm), TargetKinds: row.TargetStoreKinds,
		ProductCategories: row.ProductCategories,
	}
	if row.HasLocation {
		viewer.Location = &usecase.Point{Latitude: row.Latitude, Longitude: row.Longitude}
	}
	return viewer, nil
}

func (r Repository) CityCenter(ctx context.Context, code string) (usecase.Point, error) {
	row, err := r.queries.GetCityCenter(ctx, code)
	if database.IsNoRows(err) {
		return usecase.Point{}, kernel.ErrNotFound
	}
	if err != nil {
		return usecase.Point{}, fmt.Errorf("get city center: %w", err)
	}
	return usecase.Point(row), nil
}

func (r Repository) SearchStores(ctx context.Context, search usecase.Search) ([]usecase.StoreRow, error) {
	offset, offsetErr := database.Int32(search.Offset)
	limit, limitErr := database.Int32(search.Limit)
	if offsetErr != nil || limitErr != nil {
		return nil, kernel.Invalid("cursor", "NUMBER_RANGE")
	}
	params := directorydb.SearchStoresParams{
		RadiusM: domain.MetersOf(search.RadiusKm), PageOffset: offset, PageSize: limit,
		ViewerOrgID: search.ViewerOrg, Query: search.Text, Category: search.Category,
	}
	if search.Origin != nil {
		params.HasOrigin, params.OriginLatitude, params.OriginLongitude = true, search.Origin.Latitude, search.Origin.Longitude
	}
	rows, err := r.queries.SearchStores(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("search stores: %w", err)
	}
	stores := make([]usecase.StoreRow, 0, len(rows))
	for _, row := range rows {
		stores = append(stores, storeOf(row))
	}
	return stores, nil
}

func storeOf(row directorydb.SearchStoresRow) usecase.StoreRow {
	store := usecase.StoreRow{
		ID: row.ID, Name: row.Name, Slug: row.Slug, WhatsApp: row.Whatsapp, CityName: row.CityName, LogoFileID: row.LogoFileID,
		StoreKind: row.StoreKind, AcceptedModels: row.AcceptedModels, Categories: row.Categories,
		LastActiveAt: row.LastActiveAt, IsOwn: row.IsOwn, IsPartner: row.IsPartner,
		CommissionMinBPS: intOf(row.CommissionMinBps), CommissionMaxBPS: intOf(row.CommissionMaxBps),
	}
	if row.DistanceM >= 0 {
		distance := row.DistanceM
		store.DistanceMeters = &distance
	}
	return store
}

func intOf(value *int32) *int {
	if value == nil {
		return nil
	}
	converted := int(*value)
	return &converted
}
