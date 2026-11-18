package http

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
	"github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
)

const pdfCacheControl = "private, no-store"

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
	group := router.Group("/documents")
	group.Get("", h.auth.RequireSession, h.list)
	group.Get("/:id", h.auth.RequireSession, h.detail)
	group.Post("/:id/accept", h.auth.RequireSession, h.accept)
	group.Get("/:id/pdf", h.auth.RequireSession, h.pdf)
	router.Get("/public/documents/:code", h.check)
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

func (h *Handler) list(c fiber.Ctx) error {
	listFilter, err := httpx.ListFilterOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	page, err := h.service.List(c.Context(), h.actor(c), usecase.Filter{Status: c.Query("status"), List: listFilter})
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.Page(c, summariesOf(page.Items), page.Next)
}

func (h *Handler) detail(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	view, err := h.service.Get(c.Context(), h.actor(c), id)
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, detailOf(view))
}

func (h *Handler) accept(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	var request acceptRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	if err := h.service.Accept(c.Context(), h.actor(c), id, request.IsStatementAccepted); err != nil {
		return h.fail(c, err)
	}
	return h.detail(c)
}

func (h *Handler) pdf(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	content, err := h.service.PDF(c.Context(), h.actor(c), id)
	if err != nil {
		return h.fail(c, err)
	}
	c.Set(fiber.HeaderContentType, "application/pdf")
	c.Set(fiber.HeaderContentDisposition, `attachment; filename="`+content.Number+`.pdf"`)
	c.Set(fiber.HeaderCacheControl, pdfCacheControl)
	c.Set("X-Content-Type-Options", "nosniff")
	return c.Send(content.Bytes)
}

func (h *Handler) check(c fiber.Ctx) error {
	view, err := h.service.Check(c.Context(), c.Params("code"))
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, checkOf(view))
}

type failureRule struct {
	target error
	status int
	code   string
}

var failureRules = []failureRule{
	{domain.ErrNotFound, http.StatusNotFound, httpx.CodeNotFound},
	{domain.ErrNotOpen, http.StatusConflict, httpx.CodeDocumentNotOpen},
	{domain.ErrStepUpRequired, http.StatusForbidden, httpx.CodeStepUpRequired},
	{domain.ErrEmailNotVerified, http.StatusForbidden, httpx.CodeEmailNotVerified},
	{httpx.ErrMalformedBody, http.StatusBadRequest, httpx.CodeValidationFailed},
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
	for _, rule := range failureRules {
		if errors.Is(err, rule.target) {
			return h.responder.Fail(c, httpx.Failure{Status: rule.status, Code: rule.code})
		}
	}
	h.logger.Error("document request failed", slog.String("request_id", httpx.RequestID(c)), slog.String("error", err.Error()))
	return h.responder.Fail(c, httpx.Failure{Status: http.StatusInternalServerError, Code: httpx.CodeInternal})
}
