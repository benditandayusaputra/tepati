package store

import (
	"context"
	"fmt"

	"github.com/benditandayusaputra/tepati/api/internal/directory/adapter/store/directorydb"
	"github.com/benditandayusaputra/tepati/api/internal/directory/domain"
	"github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
)

func (r Repository) SearchConsignors(ctx context.Context, search usecase.Search) ([]usecase.ConsignorRow, error) {
	offset, limit, err := pageBounds(search)
	if err != nil {
		return nil, err
	}
	params := directorydb.SearchConsignorsParams{
		RadiusM: domain.MetersOf(search.RadiusKm), PageOffset: offset, PageSize: limit,
		ViewerOrgID: search.ViewerOrg, Query: search.Text, Category: search.Category,
		HalalOnly: search.IsHalalOnly, PermitOnly: search.IsPermitOnly,
	}
	if search.Origin != nil {
		params.HasOrigin, params.OriginLatitude, params.OriginLongitude = true, search.Origin.Latitude, search.Origin.Longitude
	}
	rows, err := r.queries.SearchConsignors(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("search consignors: %w", err)
	}
	consignors := make([]usecase.ConsignorRow, 0, len(rows))
	for _, row := range rows {
		consignors = append(consignors, consignorOf(row))
	}
	return consignors, nil
}

func consignorOf(row directorydb.SearchConsignorsRow) usecase.ConsignorRow {
	return usecase.ConsignorRow{
		ID: row.ID, Name: row.Name, Slug: row.Slug, WhatsApp: row.Whatsapp, Description: row.Description,
		CityName: row.CityName, LogoFileID: row.LogoFileID, PhotoFileIDs: row.PhotoFileIds,
		Location:              pointOf(row.HasLocation, row.Latitude, row.Longitude),
		HasDistributionPermit: row.HasDistributionPermit, HasHalalCertificate: row.HasHalalCertificate,
		CanSendSamples: row.CanSendSamples, Categories: row.Categories, ProductNames: row.ProductNames,
		ProductCount: int(row.ProductCount), PriceMin: row.PriceMin, PriceMax: row.PriceMax,
		DistanceMeters: distanceOf(row.DistanceM), IsOwn: row.IsOwn, IsPartner: row.IsPartner,
	}
}
