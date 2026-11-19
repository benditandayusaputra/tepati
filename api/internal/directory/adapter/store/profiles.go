package store

import (
	"context"
	"fmt"
	"time"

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
		Showcase: showcaseOf(showcaseRow{
			whatsapp: row.Whatsapp, logo: row.LogoFileID, photos: row.PhotoFileIds, joinedAt: row.CreatedAt,
			location: pointOf(row.HasLocation, row.Latitude, row.Longitude), partners: row.PartnerCount,
		}),
		ID: row.ID, Name: row.Name, Slug: row.Slug, Description: row.Description, Address: row.Address, District: row.District,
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
		Showcase: showcaseOf(showcaseRow{
			whatsapp: row.Whatsapp, logo: row.LogoFileID, photos: row.PhotoFileIds, joinedAt: row.CreatedAt,
			location: pointOf(row.HasLocation, row.Latitude, row.Longitude), partners: row.PartnerCount,
		}),
		ID: row.ID, Name: row.Name, Slug: row.Slug, Description: row.Description, District: row.District, CityName: row.CityName,
		HasNIB: row.HasNib, HasDistributionPermit: row.HasDistributionPermit, HasHalalCertificate: row.HasHalalCertificate,
		CanSendSamples: row.CanSendSamples, DeliveryRadiusKm: int(row.DeliveryRadiusKm), Categories: row.Categories,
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
			PhotoFileID: row.PhotoFileID, CategoryName: row.CategoryName,
		})
	}
	return products, nil
}

type showcaseRow struct {
	whatsapp string
	logo     *uuid.UUID
	photos   []uuid.UUID
	joinedAt time.Time
	location *usecase.Point
	partners int32
}

func showcaseOf(row showcaseRow) usecase.Showcase {
	return usecase.Showcase{
		WhatsApp: row.whatsapp, LogoFileID: row.logo, PhotoFileIDs: row.photos, JoinedAt: row.joinedAt,
		Location: row.location, PartnerCount: int(row.partners),
	}
}
