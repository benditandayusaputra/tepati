package http

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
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
	group := router.Group("/disputes", h.auth.RequireSession)
	group.Get("/", h.list)
	group.Get("/:id", h.get)
	group.Post("/:id/propose", h.propose)
	group.Post("/:id/accept", h.accept)
	group.Post("/:id/maintain", h.maintain)
	group.Post("/:id/withdraw", h.withdraw)
}

func (h *Handler) actorOf(c fiber.Ctx) usecase.Actor {
	principal, _ := authhttp.PrincipalOf(c)
	return usecase.Actor{UserID: principal.UserID, IsVerified: principal.IsVerified, HasFreshStepUp: h.auth.HasFreshStepUp(principal)}
}

func idOf(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, kernel.ErrNotFound
	}
	return id, nil
}

func optionalID(value string) *uuid.UUID {
	id, err := uuid.Parse(value)
	if err != nil {
		return nil
	}
	return &id
}

func (h *Handler) list(c fiber.Ctx) error {
	filter := usecase.Filter{PartnershipID: optionalID(c.Query("mitra")), SubjectID: optionalID(c.Query("subjek"))}
	records, orgID, err := h.service.List(c.Context(), h.actorOf(c), filter)
	views := make([]summaryView, 0, len(records))
	for _, record := range records {
		views = append(views, summaryViewOf(record, orgID))
	}
	return h.responder.Result(c, h.logger, views, err)
}

func (h *Handler) get(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	detail, err := h.service.Get(c.Context(), h.actorOf(c), id)
	return h.responder.Result(c, h.logger, detailViewOf(detail), err)
}

type proposeRequest struct {
	Proposal        map[string]int64 `json:"proposal"`
	Note            string           `json:"note"`
	EvidenceFileIDs []uuid.UUID      `json:"evidence_file_ids"`
}

func (h *Handler) propose(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request proposeRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	err = h.service.Propose(c.Context(), h.actorOf(c), id, usecase.ProposalInput(request))
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) accept(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Accept(c.Context(), h.actorOf(c), id))
}

type maintainRequest struct {
	Note string `json:"note"`
}

func (h *Handler) maintain(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request maintainRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Maintain(c.Context(), h.actorOf(c), id, request.Note))
}

func (h *Handler) withdraw(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Withdraw(c.Context(), h.actorOf(c), id))
}
