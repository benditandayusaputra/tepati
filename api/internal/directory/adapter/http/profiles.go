package http

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type ProfileHandler struct {
	profiles  *usecase.Profiles
	responder httpx.Responder
	logger    *slog.Logger
}

func NewProfileHandler(profiles *usecase.Profiles, responder httpx.Responder, logger *slog.Logger) *ProfileHandler {
	return &ProfileHandler{profiles: profiles, responder: responder, logger: logger}
}

func (h *ProfileHandler) Register(router fiber.Router) {
	router.Get("/public/stores/:slug", h.store)
	router.Get("/public/consignors/:slug", h.consignor)
}

type showcaseView struct {
	WhatsApp     string      `json:"whatsapp"`
	LogoFileID   *uuid.UUID  `json:"logo_file_id"`
	PhotoFileIDs []uuid.UUID `json:"photo_file_ids"`
	Location     *pointView  `json:"location"`
	JoinedAt     time.Time   `json:"joined_at"`
	PartnerCount int         `json:"partner_count"`
}

func showcaseViewOf(showcase usecase.Showcase) showcaseView {
	return showcaseView{
		WhatsApp: showcase.WhatsApp, LogoFileID: showcase.LogoFileID, PhotoFileIDs: showcase.PhotoFileIDs,
		Location: pointViewOf(showcase.Location), JoinedAt: showcase.JoinedAt, PartnerCount: showcase.PartnerCount,
	}
}

type storeProfileView struct {
	showcaseView
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Slug             string    `json:"slug"`
	Description      string    `json:"description"`
	Address          string    `json:"address"`
	District         string    `json:"district"`
	CityName         string    `json:"city_name"`
	StoreKind        string    `json:"store_kind"`
	CommissionMinBPS *int      `json:"commission_min_bps"`
	CommissionMaxBPS *int      `json:"commission_max_bps"`
	AcceptedModels   []string  `json:"accepted_models"`
	Requirements     string    `json:"requirements"`
	Categories       []string  `json:"categories"`
}

func (h *ProfileHandler) store(c fiber.Ctx) error {
	profile, err := h.profiles.Store(c.Context(), c.Params("slug"))
	return h.responder.Result(c, h.logger, storeProfileView{
		showcaseView: showcaseViewOf(profile.Showcase), ID: profile.ID, Name: profile.Name, Slug: profile.Slug,
		Description: profile.Description, Address: profile.Address, District: profile.District, CityName: profile.CityName,
		StoreKind: profile.StoreKind, CommissionMinBPS: profile.CommissionMinBPS, CommissionMaxBPS: profile.CommissionMaxBPS,
		AcceptedModels: profile.AcceptedModels, Requirements: profile.Requirements, Categories: profile.Categories,
	}, err)
}

type publicProductView struct {
	Name         string     `json:"name"`
	SKU          string     `json:"sku"`
	Unit         string     `json:"unit"`
	Description  string     `json:"description"`
	RetailPrice  *int64     `json:"retail_price"`
	PhotoFileID  *uuid.UUID `json:"photo_file_id"`
	CategoryName string     `json:"category_name"`
}

type consignorProfileView struct {
	showcaseView
	Name                  string              `json:"name"`
	Slug                  string              `json:"slug"`
	Description           string              `json:"description"`
	District              string              `json:"district"`
	CityName              string              `json:"city_name"`
	HasNIB                bool                `json:"has_nib"`
	HasDistributionPermit bool                `json:"has_distribution_permit"`
	HasHalalCertificate   bool                `json:"has_halal_certificate"`
	CanSendSamples        bool                `json:"can_send_samples"`
	DeliveryRadiusKm      int                 `json:"delivery_radius_km"`
	Categories            []string            `json:"categories"`
	Products              []publicProductView `json:"products"`
}

func (h *ProfileHandler) consignor(c fiber.Ctx) error {
	profile, err := h.profiles.Consignor(c.Context(), c.Params("slug"))
	products := make([]publicProductView, 0, len(profile.Products))
	for _, product := range profile.Products {
		products = append(products, publicProductView(product))
	}
	return h.responder.Result(c, h.logger, consignorProfileView{
		showcaseView: showcaseViewOf(profile.Showcase), Name: profile.Name, Slug: profile.Slug,
		Description: profile.Description, District: profile.District, CityName: profile.CityName, HasNIB: profile.HasNIB,
		HasDistributionPermit: profile.HasDistributionPermit, HasHalalCertificate: profile.HasHalalCertificate,
		CanSendSamples: profile.CanSendSamples, DeliveryRadiusKm: profile.DeliveryRadiusKm, Categories: profile.Categories,
		Products: products,
	}, err)
}
