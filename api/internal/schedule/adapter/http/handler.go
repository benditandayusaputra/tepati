package http

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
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
	group := router.Group("/schedule")
	group.Get("/hours", h.auth.RequireSession, h.weeklyHours)
	group.Put("/hours", h.auth.RequireSession, h.setWeeklyHours)
	group.Get("/closures", h.auth.RequireSession, h.closures)
	group.Post("/closures", h.auth.RequireSession, h.announce)
	group.Put("/closures/:id", h.auth.RequireSession, h.change)
	group.Delete("/closures/:id", h.auth.RequireSession, h.cancel)
	group.Get("/stores/:id/calendar", h.auth.RequireSession, h.calendar)
	router.Get("/public/stores/:slug/status", h.publicStatus)
}

func (h *Handler) actor(c fiber.Ctx) usecase.Actor {
	principal, _ := authhttp.PrincipalOf(c)
	return usecase.Actor{UserID: principal.UserID, IP: proxysign.ClientIP(c)}
}

func (h *Handler) weeklyHours(c fiber.Ctx) error {
	view, err := h.service.WeeklyHours(c.Context(), h.actor(c))
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, weeklyHoursViewOf(view))
}

func (h *Handler) setWeeklyHours(c fiber.Ctx) error {
	var request hoursRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.SetWeeklyHours(c.Context(), h.actor(c), request.days()))
}

func (h *Handler) closures(c fiber.Ctx) error {
	results, err := h.service.UpcomingClosures(c.Context(), h.actor(c))
	views := make([]closureView, 0, len(results))
	for _, result := range results {
		views = append(views, closureViewOf(result))
	}
	return h.respond(c, views, err)
}

func (h *Handler) announce(c fiber.Ctx) error {
	var request closureRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	result, err := h.service.AnnounceClosure(c.Context(), h.actor(c), usecase.ClosureRequest(request))
	return h.respond(c, closureViewOf(result), err)
}

func (h *Handler) change(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	var request closureRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	result, err := h.service.ChangeClosure(c.Context(), h.actor(c), id, usecase.ClosureRequest(request))
	return h.respond(c, closureViewOf(result), err)
}

func (h *Handler) cancel(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	record, err := h.service.CancelClosure(c.Context(), h.actor(c), id)
	return h.respond(c, closureViewOf(usecase.ClosureResult{Closure: record, Statuses: []usecase.PartnerTimeliness{}}), err)
}

func (h *Handler) calendar(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	calendar, err := h.service.Calendar(c.Context(), h.actor(c), id)
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, calendarViewOf(calendar))
}

func (h *Handler) publicStatus(c fiber.Ctx) error {
	store, err := h.service.PublicStatus(c.Context(), c.Params("slug"))
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, publicStatusViewOf(store))
}

func (h *Handler) respond(c fiber.Ctx, data any, err error) error {
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, data)
}

func (h *Handler) fail(c fiber.Ctx, err error) error {
	var validation domain.ValidationError
	if errors.As(err, &validation) {
		fields := make([]httpx.FieldError, 0, len(validation.Fields))
		for _, field := range validation.Fields {
			fields = append(fields, httpx.FieldError{Field: field.Field, Code: field.Code, Message: httpx.FieldMessage(field.Code)})
		}
		return h.responder.Fail(c, httpx.Failure{Status: http.StatusUnprocessableEntity, Code: httpx.CodeValidationFailed, Fields: fields})
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return h.responder.Fail(c, httpx.Failure{Status: http.StatusNotFound, Code: httpx.CodeNotFound})
	case errors.Is(err, domain.ErrNotStore):
		return h.responder.Fail(c, httpx.Failure{Status: http.StatusForbidden, Code: httpx.CodeForbidden})
	case errors.Is(err, domain.ErrClosureStarted):
		return h.responder.Fail(c, httpx.Failure{Status: http.StatusConflict, Code: httpx.CodeClosureStarted})
	case errors.Is(err, httpx.ErrMalformedBody):
		return h.responder.Fail(c, httpx.Failure{Status: http.StatusBadRequest, Code: httpx.CodeValidationFailed})
	}
	h.logger.Error("schedule request failed", slog.String("request_id", httpx.RequestID(c)), slog.String("error", err.Error()))
	return h.responder.Fail(c, httpx.Failure{Status: http.StatusInternalServerError, Code: httpx.CodeInternal})
}
