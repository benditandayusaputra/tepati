package http

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/stock/usecase"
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
	group := router.Group("/stock", h.auth.RequireSession)
	group.Get("/", h.combined)
	group.Get("/partnerships/:id", h.partnership)
	group.Get("/partnerships/:id/products/:product", h.card)
}

func actorOf(c fiber.Ctx) usecase.Actor {
	principal, _ := authhttp.PrincipalOf(c)
	return usecase.Actor{UserID: principal.UserID}
}

func uuidParam(c fiber.Ctx, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(name))
	if err != nil {
		return uuid.Nil, kernel.ErrNotFound
	}
	return id, nil
}

type holdingView struct {
	ProductID     uuid.UUID  `json:"product_id"`
	ProductName   string     `json:"product_name"`
	Unit          string     `json:"unit"`
	PhotoFileID   *uuid.UUID `json:"photo_file_id"`
	PartnershipID uuid.UUID  `json:"partnership_id"`
	PartnerName   string     `json:"partner_name"`
	Units         int        `json:"units"`
	ShelfLifeDays *int       `json:"shelf_life_days"`
	NearestExpiry *time.Time `json:"nearest_expiry"`
	Status        string     `json:"status"`
}

func (h *Handler) combined(c fiber.Ctx) error {
	holdings, err := h.service.Combined(c.Context(), actorOf(c))
	views := make([]holdingView, 0, len(holdings))
	for _, holding := range holdings {
		views = append(views, holdingView(holding))
	}
	return h.responder.Result(c, h.logger, views, err)
}

type batchView struct {
	ID          uuid.UUID  `json:"id"`
	ProductID   uuid.UUID  `json:"product_id"`
	ProductName string     `json:"product_name"`
	SKU         string     `json:"sku"`
	Unit        string     `json:"unit"`
	ExpiresOn   *time.Time `json:"expiry_date"`
	StockedAt   time.Time  `json:"stocked_at"`
	DropID      uuid.UUID  `json:"drop_id"`
	DropNumber  string     `json:"drop_number"`
	Remaining   int        `json:"remaining"`
	Status      string     `json:"status"`
	AgeDays     int        `json:"age_days"`
}

func (h *Handler) partnership(c fiber.Ctx) error {
	id, err := uuidParam(c, "id")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	batches, err := h.service.PartnershipStock(c.Context(), actorOf(c), id)
	views := make([]batchView, 0, len(batches))
	for _, batch := range batches {
		views = append(views, batchView{
			ID: batch.ID, ProductID: batch.ProductID, ProductName: batch.ProductName, SKU: batch.SKU, Unit: batch.Unit,
			ExpiresOn: batch.ExpiresOn, StockedAt: batch.StockedAt, DropID: batch.DropID, DropNumber: batch.DropNumber,
			Remaining: batch.Remaining, Status: batch.Status, AgeDays: batch.AgeDays,
		})
	}
	return h.responder.Result(c, h.logger, views, err)
}

type movementView struct {
	Type         string    `json:"type"`
	Qty          int       `json:"qty"`
	OccurredAt   time.Time `json:"occurred_at"`
	SourceType   string    `json:"source_type"`
	SourceID     uuid.UUID `json:"source_id"`
	SourceNumber string    `json:"source_number"`
}

func (h *Handler) card(c fiber.Ctx) error {
	partnershipID, err := uuidParam(c, "id")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	productID, err := uuidParam(c, "product")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	movements, err := h.service.Card(c.Context(), actorOf(c), partnershipID, productID)
	views := make([]movementView, 0, len(movements))
	for _, movement := range movements {
		views = append(views, movementView(movement))
	}
	return h.responder.Result(c, h.logger, views, err)
}
