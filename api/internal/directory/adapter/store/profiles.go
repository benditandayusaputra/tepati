package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return kernel.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func (r Repository) PublicStore(ctx context.Context, slug string) (usecase.StoreProfile, error) {
	row, err := r.queries.PublicStore(ctx, slug)
	if err != nil {
		return usecase.StoreProfile{}, notFoundOr(err, "get public store")
	}
	return usecase.StoreProfile{
		Name: row.Name, Slug: row.Slug, Description: row.Description, Address: row.Address, District: row.District,
		CityName: row.CityName, StoreKind: row.StoreKind, CommissionMinBPS: intOf(row.CommissionMinBps),
		CommissionMaxBPS: intOf(row.CommissionMaxBps), AcceptedModels: row.AcceptedModels,
		Requirements: row.ConsignorRequirements, Categories: row.Categories,
	}, nil
}

func (r Repository) PublicConsignor(ctx context.Context, slug string) (usecase.ConsignorProfile, error) {
	row, err := r.queries.PublicConsignor(ctx, slug)
	if err != nil {
		return usecase.ConsignorProfile{}, notFoundOr(err, "get public consignor")
	}
	return usecase.ConsignorProfile{
		ID: row.ID, Name: row.Name, Slug: row.Slug, Description: row.Description, District: row.District, CityName: row.CityName,
		HasNIB: row.HasNib, HasDistributionPermit: row.HasDistributionPermit, HasHalalCertificate: row.HasHalalCertificate,
		PartnerCount: int(row.PartnerCount),
	}, nil
}

func (r Repository) PublicProducts(ctx context.Context, consignorID uuid.UUID) ([]usecase.PublicProduct, error) {
	rows, err := r.queries.PublicProductsOf(ctx, consignorID)
	if err != nil {
		return nil, fmt.Errorf("list public products: %w", err)
	}
	products := make([]usecase.PublicProduct, 0, len(rows))
	for _, row := range rows {
		products = append(products, usecase.PublicProduct{
			Name: row.Name, SKU: row.Sku, Unit: row.Unit, Description: row.Description, RetailPrice: row.SuggestedRetailPrice,
		})
	}
	return products, nil
}
