package http

import (
	"log/slog"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/directory/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type Handler struct {
	service   *usecase.Service
	auth      *authhttp.Handler
	responder httpx.Responder
	logger    *slog.Logger
}

func NewHandler(service *usecase.Service, auth *authhttp.Handler, responder httpx.Responder, logger *slog.Logger) *Handler {
	return &Handler{service: service, auth: auth, responder: responder, logger: logger}
}

func (h *Handler) Register(router fiber.Router) {
	router.Get("/public/directory/stores", h.auth.OptionalSession, h.stores)
	router.Get("/public/directory/consignors", h.auth.OptionalSession, h.consignors)
}

func (h *Handler) stores(c fiber.Ctx) error {
	result, err := h.service.SearchStores(c.Context(), queryOf(c))
	return h.responder.Result(c, h.logger, resultViewOf(result), err)
}

const enabledFlag = "1"

func queryOf(c fiber.Ctx) usecase.Query {
	radius, _ := strconv.Atoi(c.Query("radius", "0"))
	query := usecase.Query{
		Text: c.Query("q"), Category: c.Query("kategori"), StoreKind: c.Query("jenis"), Model: c.Query("model"),
		IsHalalOnly: c.Query("halal") == enabledFlag, IsPermitOnly: c.Query("izin_edar") == enabledFlag,
		Origin: c.Query("asal"), CityCode: c.Query("kota"), RadiusKm: radius, Cursor: c.Query("cursor"),
	}
	latitude, latErr := strconv.ParseFloat(c.Query("lat"), 64)
	longitude, lngErr := strconv.ParseFloat(c.Query("lng"), 64)
	if latErr == nil && lngErr == nil {
		query.Device = &usecase.Point{Latitude: latitude, Longitude: longitude}
	}
	if principal, isSignedIn := authhttp.PrincipalOf(c); isSignedIn {
		query.ViewerID = &principal.UserID
	}
	return query
}

type matchView struct {
	Score   int      `json:"score"`
	Label   string   `json:"label"`
	Reasons []string `json:"reasons"`
}

type storeView struct {
	ID               uuid.UUID   `json:"id"`
	Name             string      `json:"name"`
	Slug             string      `json:"slug"`
	WhatsApp         string      `json:"whatsapp"`
	Description      string      `json:"description"`
	CityName         string      `json:"city_name"`
	LogoFileID       *uuid.UUID  `json:"logo_file_id"`
	PhotoFileIDs     []uuid.UUID `json:"photo_file_ids"`
	Location         *pointView  `json:"location"`
	StoreKind        string      `json:"store_kind"`
	CommissionMinBPS *int        `json:"commission_min_bps"`
	CommissionMaxBPS *int        `json:"commission_max_bps"`
	AcceptedModels   []string    `json:"accepted_models"`
	Categories       []string    `json:"categories"`
	DistanceKm       *float64    `json:"distance_km"`
	DistanceLabel    string      `json:"distance_label"`
	IsOwn            bool        `json:"is_own"`
	IsPartner        bool        `json:"is_partner"`
	ReputationLabel  string      `json:"reputation_label"`
	Match            *matchView  `json:"match"`
}

type resultView struct {
	Stores        []storeView `json:"stores"`
	RadiusKm      int         `json:"radius_km"`
	IsRadiusWider bool        `json:"is_radius_wider"`
	NeedsOrigin   bool        `json:"needs_origin"`
	NextCursor    string      `json:"next_cursor"`
}

func resultViewOf(result usecase.Result) resultView {
	stores := make([]storeView, 0, len(result.Stores))
	for _, card := range result.Stores {
		stores = append(stores, storeViewOf(card))
	}
	return resultView{
		Stores: stores, RadiusKm: result.RadiusKm, IsRadiusWider: result.IsRadiusWider, NeedsOrigin: result.NeedsOrigin,
		NextCursor: result.NextCursor,
	}
}

func storeViewOf(card usecase.StoreCard) storeView {
	view := storeView{
		ID: card.ID, Name: card.Name, Slug: card.Slug, WhatsApp: card.WhatsApp, Description: card.Description,
		CityName: card.CityName, LogoFileID: card.LogoFileID, PhotoFileIDs: card.PhotoFileIDs, Location: pointViewOf(card.Location),
		StoreKind: card.StoreKind, CommissionMinBPS: card.CommissionMinBPS, CommissionMaxBPS: card.CommissionMaxBPS,
		AcceptedModels: card.AcceptedModels, Categories: card.Categories, IsOwn: card.IsOwn, IsPartner: card.IsPartner,
		ReputationLabel: "Baru",
	}
	view.DistanceKm, view.DistanceLabel = distanceViewOf(card.DistanceMeters, "")
	if card.Match != nil {
		view.Match = &matchView{Score: card.Match.Score, Label: card.Match.Label, Reasons: card.Match.Reasons}
	}
	return view
}
