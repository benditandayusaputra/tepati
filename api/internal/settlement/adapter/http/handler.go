package http

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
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
	group := router.Group("/settlements", h.auth.RequireSession)
	group.Get("/", h.list)
	group.Get("/:id", h.get)
	group.Post("/:id/payments", h.recordPayment)
	group.Post("/:id/cash", h.receiveCash)
	group.Post("/:id/write-off", h.action(h.service.WriteOff))
	group.Post("/:id/disputes", h.dispute)
	payments := router.Group("/payments", h.auth.RequireSession)
	payments.Post("/:id/confirm", h.action(h.service.ConfirmPayment))
	payments.Post("/:id/reject", h.rejectPayment)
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
	listFilter, err := httpx.ListFilterOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	filter := usecase.Filter{
		PartnershipID: httpx.OptionalID(c.Query("mitra")), Status: c.Query("status"), Age: c.Query("umur"), List: listFilter,
	}
	page, err := h.service.List(c.Context(), actorOf(c), filter)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	views := make([]summaryView, 0, len(page.Items))
	for _, summary := range page.Items {
		views = append(views, summaryViewOf(summary))
	}
	return h.responder.Page(c, views, page.Next)
}

func (h *Handler) get(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	detail, err := h.service.Get(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, detailViewOf(detail), err)
}

func (h *Handler) action(apply func(context.Context, usecase.Actor, uuid.UUID) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := idOf(c)
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		return h.responder.Result(c, h.logger, fiber.Map{"id": id}, apply(c.Context(), actorOf(c), id))
	}
}

type paymentRequest struct {
	Amount         int64      `json:"amount"`
	Method         string     `json:"method"`
	PaidOn         string     `json:"paid_on"`
	ProofFileID    *uuid.UUID `json:"proof_file_id"`
	IsCoolingAcked bool       `json:"cooling_ack"`
	IdempotencyKey string     `json:"idempotency_key"`
}

func (r paymentRequest) input() usecase.PaymentInput {
	input := usecase.PaymentInput{
		Amount: r.Amount, Method: r.Method, ProofFileID: r.ProofFileID, IsCoolingAcked: r.IsCoolingAcked, IdempotencyKey: r.IdempotencyKey,
	}
	if paidOn, err := time.Parse(dateLayout, r.PaidOn); err == nil {
		input.PaidOn = paidOn
	}
	return input
}

func (h *Handler) recordPayment(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request paymentRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	paymentID, err := h.service.RecordPayment(c.Context(), actorOf(c), id, request.input())
	return h.responder.Result(c, h.logger, fiber.Map{"id": paymentID}, err)
}

func (h *Handler) receiveCash(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request paymentRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	paymentID, err := h.service.ReceiveCash(c.Context(), actorOf(c), id, request.input())
	return h.responder.Result(c, h.logger, fiber.Map{"id": paymentID}, err)
}

type rejectRequest struct {
	Reason string `json:"reason"`
	Note   string `json:"note"`
}

func (h *Handler) rejectPayment(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request rejectRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.RejectPayment(c.Context(), actorOf(c), id, request.Reason, request.Note))
}

type disputeRequest struct {
	Reason          string      `json:"reason"`
	Note            string      `json:"note"`
	Amount          int64       `json:"amount"`
	EvidenceFileIDs []uuid.UUID `json:"evidence_file_ids"`
}

func (h *Handler) dispute(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.responder.Error(c, h.logger, kernel.ErrNotFound)
	}
	var request disputeRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	disputeID, err := h.service.DisputeValue(c.Context(), actorOf(c), id, usecase.ValueDisputeInput(request))
	return h.responder.Result(c, h.logger, fiber.Map{"id": disputeID}, err)
}
