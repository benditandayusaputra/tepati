package http

import (
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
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
	group := router.Group("/drops", h.auth.RequireSession)
	group.Get("/", h.list)
	group.Get("/form/:id", h.form)
	group.Post("/", h.recordByStore)
	group.Post("/waybills", h.createWaybill)
	group.Get("/:id", h.get)
	group.Post("/:id/confirm", h.action(h.service.ConfirmByConsignor))
	group.Post("/:id/cancel", h.action(h.service.CancelByStore))
	group.Post("/:id/cancel-waybill", h.action(h.service.CancelWaybill))
	group.Post("/:id/open-receipt", h.action(h.service.OpenReceipt))
	group.Post("/:id/reject", h.reject)
	group.Post("/:id/arrive", h.arrive)
	group.Post("/:id/receipt", h.receipt)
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
	filter := usecase.Filter{PartnershipID: httpx.OptionalID(c.Query("mitra")), Status: c.Query("status"), List: listFilter}
	page, orgID, err := h.service.List(c.Context(), actorOf(c), filter)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	views := make([]summaryView, 0, len(page.Items))
	for _, drop := range page.Items {
		views = append(views, summaryViewOf(drop, orgID))
	}
	return h.responder.Page(c, views, page.Next)
}

func (h *Handler) form(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	sheet, err := h.service.Form(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, formViewOf(sheet), err)
}

func (h *Handler) recordByStore(c fiber.Ctx) error {
	var request recordRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input, err := request.input()
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	id, err := h.service.RecordByStore(c.Context(), actorOf(c), input)
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) createWaybill(c fiber.Ctx) error {
	var request waybillRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input, err := request.input()
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	result, err := h.service.CreateWaybill(c.Context(), actorOf(c), input)
	view := fiber.Map{"id": result.DropID, "is_outside_receiving": result.IsOutsideReceiving, "receiving_start": result.ReceivingStartLabel}
	return h.responder.Result(c, h.logger, view, err)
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

type rejectRequest struct {
	Reason          string           `json:"reason"`
	Note            string           `json:"note"`
	Proposal        map[string]int64 `json:"proposal"`
	EvidenceFileIDs []uuid.UUID      `json:"evidence_file_ids"`
}

func (h *Handler) reject(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request rejectRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.RejectInput{Rejection: domain.Rejection{Reason: request.Reason, Note: request.Note}, Proposal: request.Proposal, EvidenceFileIDs: request.EvidenceFileIDs}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.RejectByConsignor(c.Context(), actorOf(c), id, input))
}

type arriveRequest struct {
	PhotoFileID uuid.UUID `json:"photo_file_id"`
	IsByCourier bool      `json:"by_courier"`
	Latitude    *float64  `json:"latitude"`
	Longitude   *float64  `json:"longitude"`
}

func (h *Handler) arrive(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request arriveRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.ArrivalInput{PhotoFileID: request.PhotoFileID, IsByCourier: request.IsByCourier}
	if request.Latitude != nil && request.Longitude != nil {
		input.Location = &usecase.Point{Latitude: *request.Latitude, Longitude: *request.Longitude}
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.MarkArrived(c.Context(), actorOf(c), id, input))
}

type receiptLineRequest struct {
	ProductID   uuid.UUID `json:"product_id"`
	QtyReceived int       `json:"qty_received"`
	Condition   string    `json:"condition"`
}

type receiptRequest struct {
	Lines        []receiptLineRequest `json:"lines"`
	PhotoFileIDs []uuid.UUID          `json:"photo_file_ids"`
	IsInPerson   bool                 `json:"in_person"`
}

func (h *Handler) receipt(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var request receiptRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	lines := make([]usecase.ReceiptLine, 0, len(request.Lines))
	for _, line := range request.Lines {
		lines = append(lines, usecase.ReceiptLine(line))
	}
	input := usecase.ReceiptInput{Lines: lines, PhotoFileIDs: request.PhotoFileIDs, IsInPerson: request.IsInPerson}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.SubmitReceipt(c.Context(), actorOf(c), id, input))
}
