package http

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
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
	group := router.Group("/proposals", h.auth.RequireSession)
	group.Get("/", h.list)
	group.Post("/", h.submit)
	group.Post("/preview", h.preview)
	group.Get("/:id", h.get)
	group.Post("/:id/counter", h.counter)
	group.Post("/:id/accept", h.accept)
	group.Post("/:id/decline", h.decline)
	group.Post("/:id/withdraw", h.withdraw)
}

func (h *Handler) actor(c fiber.Ctx) usecase.Actor {
	principal, _ := authhttp.PrincipalOf(c)
	actor := usecase.Actor{
		UserID: principal.UserID, IsVerified: principal.IsVerified, HasFreshStepUp: h.auth.HasFreshStepUp(principal),
		IP: proxysign.ClientIP(c), UserAgent: c.Get(fiber.HeaderUserAgent),
	}
	if principal.StepUpMethod != nil {
		actor.StepUpMethod = string(*principal.StepUpMethod)
	}
	return actor
}

func idOf(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, kernel.ErrNotFound
	}
	return id, nil
}

func (h *Handler) list(c fiber.Ctx) error {
	summaries, err := h.service.List(c.Context(), h.actor(c))
	views := make([]summaryView, 0, len(summaries))
	for _, summary := range summaries {
		views = append(views, summaryViewOf(summary))
	}
	return h.responder.Result(c, h.logger, views, err)
}

func (h *Handler) submit(c fiber.Ctx) error {
	var request submitRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	id, err := h.service.Submit(c.Context(), h.actor(c), usecase.SubmitInput{
		TargetOrgID: request.TargetOrgID, Kind: request.Kind, Offer: request.Offer.input(),
	})
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) preview(c fiber.Ctx) error {
	var request submitRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	text, err := h.service.Preview(c.Context(), h.actor(c), usecase.PreviewInput{TargetOrgID: request.TargetOrgID, Offer: request.Offer.input()})
	return h.responder.Result(c, h.logger, textViewOf(text), err)
}

func (h *Handler) get(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	detail, err := h.service.Get(c.Context(), h.actor(c), id)
	return h.responder.Result(c, h.logger, detailViewOf(detail), err)
}

func (h *Handler) counter(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request offerRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Counter(c.Context(), h.actor(c), id, request.input()))
}

type acceptRequest struct {
	StatementAccepted bool `json:"statement_accepted"`
}

func (h *Handler) accept(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request acceptRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	err = h.service.Accept(c.Context(), h.actor(c), id, request.StatementAccepted)
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

type declineRequest struct {
	Reason string `json:"reason"`
}

func (h *Handler) decline(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request declineRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Decline(c.Context(), h.actor(c), id, request.Reason))
}

func (h *Handler) withdraw(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Withdraw(c.Context(), h.actor(c), id))
}
