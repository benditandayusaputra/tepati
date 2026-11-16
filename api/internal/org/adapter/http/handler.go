package http

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
	"github.com/benditandayusaputra/tepati/api/internal/org/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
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
	router.Get("/regions/provinces", h.provinces)
	router.Get("/regions/provinces/:code/cities", h.cities)
	router.Get("/categories", h.categories)
	mine := router.Group("/orgs")
	mine.Post("", h.auth.RequireSession, h.create)
	mine.Get("/mine", h.auth.RequireSession, h.mine)
	mine.Patch("/mine", h.auth.RequireSession, h.updateBase)
	mine.Put("/mine/location", h.auth.RequireSession, h.setLocation)
	mine.Put("/mine/logo", h.auth.RequireSession, h.setLogo)
	mine.Put("/mine/listing", h.auth.RequireSession, h.setListed)
	mine.Put("/mine/store-profile", h.auth.RequireSession, h.saveStoreProfile)
	mine.Put("/mine/consignor-profile", h.auth.RequireSession, h.saveConsignorProfile)
	mine.Put("/mine/jastiper-profile", h.auth.RequireSession, h.saveJastiperProfile)
	mine.Post("/mine/photos", h.auth.RequireSession, h.addPhoto)
	mine.Delete("/mine/photos/:fileID", h.auth.RequireSession, h.removePhoto)
	mine.Get("/mine/payment-methods", h.auth.RequireSession, h.paymentMethods)
	mine.Post("/mine/payment-methods", h.auth.RequireSession, h.addPaymentMethod)
	mine.Delete("/mine/payment-methods/:id", h.auth.RequireSession, h.removePaymentMethod)
}

func (h *Handler) actor(c fiber.Ctx) usecase.Actor {
	principal, _ := authhttp.PrincipalOf(c)
	return usecase.Actor{
		UserID: principal.UserID, IsVerified: principal.IsVerified,
		HasFreshStepUp: h.auth.HasFreshStepUp(principal), IP: proxysign.ClientIP(c),
	}
}

func (h *Handler) respond(c fiber.Ctx, data any, err error) error {
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, data)
}

type failureRule struct {
	target error
	status int
	code   string
}

var failureRules = []failureRule{
	{domain.ErrNotFound, http.StatusNotFound, httpx.CodeNotFound},
	{domain.ErrAlreadyOwnsBusiness, http.StatusConflict, httpx.CodeAlreadyOwnsBusiness},
	{domain.ErrTypeMismatch, http.StatusForbidden, httpx.CodeForbidden},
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
	var incomplete domain.ProfileIncompleteError
	if errors.As(err, &incomplete) {
		params := map[string]string{"daftar": strings.Join(incomplete.Missing, ", ")}
		return h.responder.Fail(c, httpx.Failure{Status: http.StatusConflict, Code: httpx.CodeProfileIncomplete, Params: params})
	}
	for _, rule := range failureRules {
		if errors.Is(err, rule.target) {
			return h.responder.Fail(c, httpx.Failure{Status: rule.status, Code: rule.code})
		}
	}
	h.logger.Error("org request failed", slog.String("request_id", httpx.RequestID(c)), slog.String("error", err.Error()))
	return h.responder.Fail(c, httpx.Failure{Status: http.StatusInternalServerError, Code: httpx.CodeInternal})
}

func parseID(c fiber.Ctx, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(name))
	if err != nil {
		return uuid.Nil, domain.ErrNotFound
	}
	return id, nil
}
