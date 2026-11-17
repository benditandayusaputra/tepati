package http

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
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
	plans := router.Group("/delivery-plans", h.auth.RequireSession)
	plans.Get("/", h.list)
	plans.Post("/", h.request)
	plans.Get("/:id", h.get)
	plans.Post("/:id/confirm", h.simple(h.service.Confirm))
	plans.Post("/:id/accept-proposal", h.simple(h.service.AcceptProposal))
	plans.Post("/:id/no-show", h.simple(h.service.MarkNoShow))
	plans.Post("/:id/propose", h.propose)
	plans.Post("/:id/decline", h.withReason(h.service.Decline))
	plans.Post("/:id/cancel", h.withReason(h.service.Cancel))
	failed := router.Group("/failed-deliveries", h.auth.RequireSession)
	failed.Post("/", h.recordFailed)
	failed.Get("/:id", h.getFailed)
	failed.Post("/:id/object", h.object)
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
	plans, err := h.service.Upcoming(c.Context(), actorOf(c))
	views := make([]planView, 0, len(plans))
	for _, plan := range plans {
		views = append(views, planViewOf(plan))
	}
	return h.responder.Result(c, h.logger, views, err)
}

func (h *Handler) get(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	plan, err := h.service.Get(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, planViewOf(plan), err)
}

type requestBody struct {
	PartnershipID uuid.UUID `json:"partnership_id"`
	StartLocal    string    `json:"start_local"`
	EndLocal      string    `json:"end_local"`
	ExpectedItems string    `json:"expected_items"`
	Note          string    `json:"note"`
}

func (h *Handler) request(c fiber.Ctx) error {
	var body requestBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	id, err := h.service.Request(c.Context(), actorOf(c), usecase.RequestInput(body))
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) simple(apply func(context.Context, usecase.Actor, uuid.UUID) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := idOf(c)
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		return h.responder.Result(c, h.logger, fiber.Map{"id": id}, apply(c.Context(), actorOf(c), id))
	}
}

type reasonBody struct {
	Reason string `json:"reason"`
}

func (h *Handler) withReason(apply func(context.Context, usecase.Actor, uuid.UUID, string) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := idOf(c)
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		var body reasonBody
		if err := httpx.DecodeStrict(c, &body); err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		return h.responder.Result(c, h.logger, fiber.Map{"id": id}, apply(c.Context(), actorOf(c), id, body.Reason))
	}
}

type proposeBody struct {
	StartLocal string `json:"start_local"`
	EndLocal   string `json:"end_local"`
}

func (h *Handler) propose(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body proposeBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Propose(c.Context(), actorOf(c), id, usecase.ProposalInput(body)))
}

type failedBody struct {
	PartnershipID uuid.UUID  `json:"partnership_id"`
	PlanID        *uuid.UUID `json:"plan_id"`
	Reason        string     `json:"reason"`
	PhotoFileID   uuid.UUID  `json:"photo_file_id"`
	Latitude      *float64   `json:"latitude"`
	Longitude     *float64   `json:"longitude"`
}

func (h *Handler) recordFailed(c fiber.Ctx) error {
	var body failedBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.FailedInput{PartnershipID: body.PartnershipID, PlanID: body.PlanID, Reason: body.Reason, PhotoFileID: body.PhotoFileID}
	if body.Latitude != nil && body.Longitude != nil {
		input.Location = &kernel.Point{Latitude: *body.Latitude, Longitude: *body.Longitude}
	}
	id, err := h.service.RecordFailed(c.Context(), actorOf(c), input)
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

type objectionBody struct {
	Reason          string      `json:"reason"`
	Note            string      `json:"note"`
	EvidenceFileIDs []uuid.UUID `json:"evidence_file_ids"`
}

func (h *Handler) object(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body objectionBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	disputeID, err := h.service.Object(c.Context(), actorOf(c), id, usecase.ObjectionInput(body))
	return h.responder.Result(c, h.logger, fiber.Map{"id": disputeID}, err)
}

type planView struct {
	ID            uuid.UUID  `json:"id"`
	Number        string     `json:"number"`
	PartnershipID uuid.UUID  `json:"partnership_id"`
	MySide        string     `json:"my_side"`
	StoreName     string     `json:"store_name"`
	ConsignorName string     `json:"consignor_name"`
	StoreTimezone string     `json:"store_timezone"`
	Source        string     `json:"source"`
	Status        string     `json:"status"`
	WindowStart   time.Time  `json:"window_start"`
	WindowEnd     time.Time  `json:"window_end"`
	ProposedStart *time.Time `json:"proposed_start"`
	ProposedEnd   *time.Time `json:"proposed_end"`
	ExpectedItems string     `json:"expected_items"`
	Note          string     `json:"note"`
	AnswerBy      *time.Time `json:"answer_by"`
	DeclineReason string     `json:"decline_reason"`
	CancelReason  string     `json:"cancel_reason"`
	IsShortNotice bool       `json:"is_short_notice"`
	IsLate        bool       `json:"is_late"`
	DropID        *uuid.UUID `json:"drop_id"`
	CanConfirm    bool       `json:"can_confirm"`
	CanAccept     bool       `json:"can_accept"`
	CanCancel     bool       `json:"can_cancel"`
	CanNoShow     bool       `json:"can_no_show"`
	CanFail       bool       `json:"can_fail"`
}

func planViewOf(plan usecase.PlanView) planView {
	view := planView{
		ID: plan.ID, Number: plan.Number, PartnershipID: plan.PartnershipID, MySide: plan.MySide, StoreName: plan.StoreName,
		ConsignorName: plan.ConsignorName, Source: plan.Source, Status: plan.Status, WindowStart: plan.Window.Start,
		WindowEnd: plan.Window.End, ExpectedItems: plan.ExpectedItems, Note: plan.Note, AnswerBy: plan.AnswerBy,
		DeclineReason: plan.DeclineReason, CancelReason: plan.CancelReason, IsShortNotice: plan.IsShortNotice, IsLate: plan.IsLate,
		DropID: plan.DropID, CanConfirm: plan.CanConfirm, CanAccept: plan.CanAccept, CanCancel: plan.CanCancel,
		CanNoShow: plan.CanNoShow, CanFail: plan.CanFail,
	}
	if plan.Zone != nil {
		view.StoreTimezone = plan.Zone.String()
	}
	if plan.Proposed != nil {
		view.ProposedStart, view.ProposedEnd = &plan.Proposed.Start, &plan.Proposed.End
	}
	return view
}

type failedView struct {
	ID             uuid.UUID  `json:"id"`
	PlanID         *uuid.UUID `json:"plan_id"`
	PartnershipID  uuid.UUID  `json:"partnership_id"`
	Reason         string     `json:"reason"`
	PhotoFileID    uuid.UUID  `json:"photo_file_id"`
	DistanceBucket string     `json:"distance_bucket"`
	Status         string     `json:"status"`
	Fee            int64      `json:"fee_amount"`
	RecordedAt     time.Time  `json:"recorded_at"`
	StoreName      string     `json:"store_name"`
	ConsignorName  string     `json:"consignor_name"`
	StoreTimezone  string     `json:"store_timezone"`
	MySide         string     `json:"my_side"`
	CanObject      bool       `json:"can_object"`
}

func (h *Handler) getFailed(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	view, err := h.service.GetFailed(c.Context(), actorOf(c), id)
	result := failedView{
		ID: view.ID, PlanID: view.PlanID, PartnershipID: view.PartnershipID, Reason: view.Reason, PhotoFileID: view.PhotoFileID,
		DistanceBucket: view.DistanceBucket, Status: view.Status, Fee: view.Fee, RecordedAt: view.RecordedAt, StoreName: view.StoreName,
		ConsignorName: view.ConsignorName, MySide: view.MySide, CanObject: view.CanObject,
	}
	if view.Zone != nil {
		result.StoreTimezone = view.Zone.String()
	}
	return h.responder.Result(c, h.logger, result, err)
}
