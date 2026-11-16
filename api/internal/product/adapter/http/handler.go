package http

import (
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/product/usecase"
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
	group := router.Group("/products", h.auth.RequireSession)
	group.Get("/", h.list)
	group.Post("/", h.create)
	group.Get("/:id", h.get)
	group.Put("/:id", h.update)
	group.Post("/:id/archive", h.toggle(h.service.Archive))
	group.Post("/:id/restore", h.toggle(h.service.Restore))
	group.Post("/:id/seeking", h.toggle(h.service.StartSeeking))
	group.Delete("/:id/seeking", h.toggle(h.service.StopSeeking))
	group.Get("/:id/qr", h.qr)
	router.Get("/public/products/:slug/:sku", h.public)
}

func actorOf(c fiber.Ctx) usecase.Actor {
	principal, _ := authhttp.PrincipalOf(c)
	return usecase.Actor{UserID: principal.UserID}
}

func idOf(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, kernel.ErrNotFound
	}
	return id, nil
}

func (h *Handler) list(c fiber.Ctx) error {
	filter := usecase.Filter{Query: c.Query("q"), IncludeArchived: c.Query("archived") == "1"}
	records, err := h.service.List(c.Context(), actorOf(c), filter)
	views := make([]productView, 0, len(records))
	for _, record := range records {
		views = append(views, h.viewOf(record))
	}
	return h.responder.Result(c, h.logger, views, err)
}

func (h *Handler) create(c fiber.Ctx) error {
	var request productRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	record, err := h.service.Create(c.Context(), actorOf(c), request.input())
	return h.responder.Result(c, h.logger, h.viewOf(record), err)
}

func (h *Handler) get(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	record, err := h.service.Get(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, h.viewOf(record), err)
}

func (h *Handler) update(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request productRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	record, err := h.service.Update(c.Context(), actorOf(c), id, request.input())
	return h.responder.Result(c, h.logger, h.viewOf(record), err)
}

func (h *Handler) toggle(apply func(ctx context.Context, actor usecase.Actor, productID uuid.UUID) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := idOf(c)
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		return h.responder.Result(c, h.logger, fiber.Map{"id": id}, apply(c.Context(), actorOf(c), id))
	}
}

func (h *Handler) qr(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	png, record, err := h.service.QRCode(c.Context(), actorOf(c), id)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	c.Set(fiber.HeaderContentType, "image/png")
	c.Set(fiber.HeaderContentDisposition, `attachment; filename="qr-`+record.Draft.SKU+`.png"`)
	return c.Send(png)
}

func (h *Handler) public(c fiber.Ctx) error {
	view, err := h.service.Public(c.Context(), c.Params("slug"), c.Params("sku"))
	return h.responder.Result(c, h.logger, h.publicViewOf(view), err)
}
