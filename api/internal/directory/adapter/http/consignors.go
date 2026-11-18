package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/directory/domain"
	"github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
)

const approximatePrefix = "± "

type pointView struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type consignorView struct {
	ID                    uuid.UUID   `json:"id"`
	Name                  string      `json:"name"`
	Slug                  string      `json:"slug"`
	WhatsApp              string      `json:"whatsapp"`
	Description           string      `json:"description"`
	CityName              string      `json:"city_name"`
	LogoFileID            *uuid.UUID  `json:"logo_file_id"`
	PhotoFileIDs          []uuid.UUID `json:"photo_file_ids"`
	Location              *pointView  `json:"location"`
	HasDistributionPermit bool        `json:"has_distribution_permit"`
	HasHalalCertificate   bool        `json:"has_halal_certificate"`
	CanSendSamples        bool        `json:"can_send_samples"`
	Categories            []string    `json:"categories"`
	ProductNames          []string    `json:"product_names"`
	ProductCount          int         `json:"product_count"`
	PriceMin              int64       `json:"price_min"`
	PriceMax              int64       `json:"price_max"`
	DistanceKm            *float64    `json:"distance_km"`
	DistanceLabel         string      `json:"distance_label"`
	IsOwn                 bool        `json:"is_own"`
	IsPartner             bool        `json:"is_partner"`
}

type consignorResultView struct {
	Consignors    []consignorView `json:"consignors"`
	RadiusKm      int             `json:"radius_km"`
	IsRadiusWider bool            `json:"is_radius_wider"`
	NeedsOrigin   bool            `json:"needs_origin"`
	NextCursor    string          `json:"next_cursor"`
}

func (h *Handler) consignors(c fiber.Ctx) error {
	result, err := h.service.SearchConsignors(c.Context(), queryOf(c))
	return h.responder.Result(c, h.logger, consignorResultViewOf(result), err)
}

func consignorResultViewOf(result usecase.ConsignorResult) consignorResultView {
	views := make([]consignorView, 0, len(result.Consignors))
	for _, row := range result.Consignors {
		views = append(views, consignorViewOf(row))
	}
	return consignorResultView{
		Consignors: views, RadiusKm: result.RadiusKm, IsRadiusWider: result.IsRadiusWider,
		NeedsOrigin: result.NeedsOrigin, NextCursor: result.NextCursor,
	}
}

func consignorViewOf(row usecase.ConsignorRow) consignorView {
	view := consignorView{
		ID: row.ID, Name: row.Name, Slug: row.Slug, WhatsApp: row.WhatsApp, Description: row.Description,
		CityName: row.CityName, LogoFileID: row.LogoFileID, PhotoFileIDs: row.PhotoFileIDs, Location: pointViewOf(row.Location),
		HasDistributionPermit: row.HasDistributionPermit, HasHalalCertificate: row.HasHalalCertificate,
		CanSendSamples: row.CanSendSamples, Categories: row.Categories, ProductNames: row.ProductNames,
		ProductCount: row.ProductCount, PriceMin: row.PriceMin, PriceMax: row.PriceMax,
		IsOwn: row.IsOwn, IsPartner: row.IsPartner,
	}
	view.DistanceKm, view.DistanceLabel = distanceViewOf(row.DistanceMeters, approximatePrefix)
	return view
}

func pointViewOf(point *usecase.Point) *pointView {
	if point == nil {
		return nil
	}
	return &pointView{Latitude: point.Latitude, Longitude: point.Longitude}
}

func distanceViewOf(meters *float64, prefix string) (*float64, string) {
	if meters == nil {
		return nil, ""
	}
	km := domain.KmOf(*meters)
	return &km, prefix + domain.FormatKm(km)
}
