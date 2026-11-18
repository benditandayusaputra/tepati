package usecase

import (
	"context"

	"github.com/google/uuid"
)

type ConsignorRow struct {
	ID                    uuid.UUID
	Name                  string
	Slug                  string
	WhatsApp              string
	Description           string
	CityName              string
	LogoFileID            *uuid.UUID
	PhotoFileIDs          []uuid.UUID
	Location              *Point
	HasDistributionPermit bool
	HasHalalCertificate   bool
	CanSendSamples        bool
	Categories            []string
	ProductNames          []string
	ProductCount          int
	PriceMin              int64
	PriceMax              int64
	DistanceMeters        *float64
	IsOwn                 bool
	IsPartner             bool
}

type ConsignorResult struct {
	Consignors    []ConsignorRow
	RadiusKm      int
	IsRadiusWider bool
	NeedsOrigin   bool
	NextCursor    string
}

func (s *Service) SearchConsignors(ctx context.Context, query Query) (ConsignorResult, error) {
	_, search, err := s.searchOf(ctx, query)
	if err != nil {
		return ConsignorResult{}, err
	}
	rows, widened, isWider, err := widen(ctx, search, s.Repository.SearchConsignors)
	if err != nil {
		return ConsignorResult{}, err
	}
	page, nextCursor := pageOf(rows, widened.Offset)
	return ConsignorResult{
		Consignors: append([]ConsignorRow{}, page...), RadiusKm: widened.RadiusKm, IsRadiusWider: isWider,
		NeedsOrigin: widened.Origin == nil, NextCursor: nextCursor,
	}, nil
}
