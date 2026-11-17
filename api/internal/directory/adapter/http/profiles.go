package http

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"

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

type storeProfileView struct {
	Name             string   `json:"name"`
	Slug             string   `json:"slug"`
	Description      string   `json:"description"`
	Address          string   `json:"address"`
	District         string   `json:"district"`
	CityName         string   `json:"city_name"`
	StoreKind        string   `json:"store_kind"`
	CommissionMinBPS *int     `json:"commission_min_bps"`
	CommissionMaxBPS *int     `json:"commission_max_bps"`
	AcceptedModels   []string `json:"accepted_models"`
	Requirements     string   `json:"requirements"`
	Categories       []string `json:"categories"`
}

func (h *ProfileHandler) store(c fiber.Ctx) error {
	profile, err := h.profiles.Store(c.Context(), c.Params("slug"))
	return h.responder.Result(c, h.logger, storeProfileView(profile), err)
}

type publicProductView struct {
	Name        string `json:"name"`
	SKU         string `json:"sku"`
	Unit        string `json:"unit"`
	Description string `json:"description"`
	RetailPrice *int64 `json:"retail_price"`
}

type consignorProfileView struct {
	Name                  string              `json:"name"`
	Slug                  string              `json:"slug"`
	Description           string              `json:"description"`
	District              string              `json:"district"`
	CityName              string              `json:"city_name"`
	HasNIB                bool                `json:"has_nib"`
	HasDistributionPermit bool                `json:"has_distribution_permit"`
	HasHalalCertificate   bool                `json:"has_halal_certificate"`
	PartnerCount          int                 `json:"partner_count"`
	Products              []publicProductView `json:"products"`
}

func (h *ProfileHandler) consignor(c fiber.Ctx) error {
	profile, err := h.profiles.Consignor(c.Context(), c.Params("slug"))
	products := make([]publicProductView, 0, len(profile.Products))
	for _, product := range profile.Products {
		products = append(products, publicProductView(product))
	}
	return h.responder.Result(c, h.logger, consignorProfileView{
		Name: profile.Name, Slug: profile.Slug, Description: profile.Description, District: profile.District,
		CityName: profile.CityName, HasNIB: profile.HasNIB, HasDistributionPermit: profile.HasDistributionPermit,
		HasHalalCertificate: profile.HasHalalCertificate, PartnerCount: profile.PartnerCount, Products: products,
	}, err)
}
