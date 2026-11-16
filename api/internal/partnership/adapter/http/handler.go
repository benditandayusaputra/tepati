package http

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

const dateLayout = "2006-01-02"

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
	group := router.Group("/partnerships", h.auth.RequireSession)
	group.Get("/", h.list)
	group.Get("/:id", h.get)
	group.Post("/:id/public", h.change(h.service.ShowOnPublic))
	group.Delete("/:id/public", h.change(h.service.HideFromPublic))
	group.Post("/:id/ending", h.requestEnding)
	group.Delete("/:id/ending", h.change(h.service.WithdrawEnding))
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
	summaries, err := h.service.List(c.Context(), actorOf(c))
	views := make([]summaryView, 0, len(summaries))
	for _, summary := range summaries {
		views = append(views, summaryViewOf(summary))
	}
	return h.responder.Result(c, h.logger, views, err)
}

func (h *Handler) get(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	detail, err := h.service.Get(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, detailViewOf(detail), err)
}

func (h *Handler) change(apply func(context.Context, usecase.Actor, uuid.UUID) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := idOf(c)
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		return h.responder.Result(c, h.logger, fiber.Map{"id": id}, apply(c.Context(), actorOf(c), id))
	}
}

type endingRequest struct {
	EffectiveOn string `json:"effective_on"`
	Reason      string `json:"reason"`
}

func (h *Handler) requestEnding(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request endingRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	effectiveOn, err := time.Parse(dateLayout, request.EffectiveOn)
	if err != nil {
		return h.responder.Error(c, h.logger, kernel.Invalid("effective_on", "REQUIRED"))
	}
	err = h.service.RequestEnding(c.Context(), actorOf(c), id, domain.EndingRequest{EffectiveOn: effectiveOn, Reason: request.Reason})
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}
