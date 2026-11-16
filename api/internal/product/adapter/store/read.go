package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/product/adapter/store/productdb"
	"github.com/benditandayusaputra/tepati/api/internal/product/domain"
	"github.com/benditandayusaputra/tepati/api/internal/product/usecase"
)

func (r repository) Product(ctx context.Context, consignorID, id uuid.UUID) (usecase.Record, error) {
	row, err := r.queries.GetProduct(ctx, productdb.GetProductParams{ID: id, ConsignorOrgID: consignorID})
	if err != nil {
		return usecase.Record{}, notFoundOr(err, "get product")
	}
	return recordOf(row), nil
}

func (r repository) Products(ctx context.Context, consignorID uuid.UUID, filter usecase.Filter) ([]usecase.Record, error) {
	rows, err := r.queries.ListProducts(ctx, productdb.ListProductsParams{
		ConsignorOrgID: consignorID, IncludeArchived: filter.IncludeArchived, Query: filter.Query,
	})
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	records := make([]usecase.Record, 0, len(rows))
	for _, row := range rows {
		records = append(records, recordOf(productdb.GetProductRow(row)))
	}
	return records, nil
}

func recordOf(row productdb.GetProductRow) usecase.Record {
	var shelfLife *int
	if row.ShelfLifeDays != nil {
		days := int(*row.ShelfLifeDays)
		shelfLife = &days
	}
	return usecase.Record{
		ID: row.ID, ConsignorID: row.ConsignorOrgID, ConsignorSlug: row.ConsignorSlug, CategoryName: row.CategoryName,
		PhotoFileID: row.PhotoFileID, IsPerishable: row.IsPerishable, IsSeeking: row.IsSeekingStores,
		IsArchived: row.IsArchived, UpdatedAt: row.UpdatedAt,
		Draft: domain.Draft{
			SKU: row.Sku, Name: row.Name, CategoryCode: row.CategoryCode, Unit: row.Unit, Description: row.Description,
			Composition: row.Composition, NetContent: row.NetContent, SuggestedRetail: row.SuggestedRetailPrice,
			SuggestedDeposit: row.SuggestedDepositPrice, ShelfLifeDays: shelfLife,
		},
	}
}

func (r repository) PublicProduct(ctx context.Context, slug, sku string) (usecase.PublicRecord, error) {
	row, err := r.queries.GetPublicProduct(ctx, productdb.GetPublicProductParams{Slug: slug, Sku: sku})
	if err != nil {
		return usecase.PublicRecord{}, notFoundOr(err, "get public product")
	}
	product := recordOf(productdb.GetProductRow{
		ID: row.ID, ConsignorOrgID: row.ConsignorOrgID, Sku: row.Sku, Name: row.Name, CategoryCode: row.CategoryCode,
		Unit: row.Unit, Description: row.Description, Composition: row.Composition, NetContent: row.NetContent,
		PhotoFileID: row.PhotoFileID, SuggestedRetailPrice: row.SuggestedRetailPrice, ShelfLifeDays: row.ShelfLifeDays,
		IsPerishable: row.IsPerishable, IsSeekingStores: row.IsSeekingStores, UpdatedAt: row.UpdatedAt,
		CategoryName: row.CategoryName, ConsignorSlug: row.ConsignorSlug,
	})
	return usecase.PublicRecord{
		Product: product, ConsignorName: row.ConsignorName, CityName: row.CityName,
		NIB: valueOf(row.Nib), Permit: valueOf(row.DistributionPermit), Halal: valueOf(row.HalalCertificate),
	}, nil
}

func valueOf(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func (r repository) StoresSelling(ctx context.Context, productID uuid.UUID) ([]usecase.StoreRef, error) {
	rows, err := r.queries.ListStoresSellingProduct(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("list stores selling product: %w", err)
	}
	stores := make([]usecase.StoreRef, 0, len(rows))
	for _, row := range rows {
		stores = append(stores, usecase.StoreRef(row))
	}
	return stores, nil
}
