package http

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type Handler struct {
	service   *usecase.Service
	responder httpx.Responder
	cookies   CookiePolicy
	logger    *slog.Logger
}

func NewHandler(service *usecase.Service, responder httpx.Responder, cookies CookiePolicy, logger *slog.Logger) *Handler {
	return &Handler{service: service, responder: responder, cookies: cookies, logger: logger}
}

func (h *Handler) Register(router fiber.Router) {
	auth := router.Group("/auth")
	auth.Post("/register", h.register)
	auth.Post("/login", h.login)
	auth.Post("/refresh", h.refresh)
	auth.Post("/verify-email", h.verifyEmail)
	auth.Post("/password-reset", h.requestPasswordReset)
	auth.Post("/password-reset/confirm", h.resetPassword)
	auth.Post("/passkeys/login/options", h.beginPasskeyLogin)
	auth.Post("/passkeys/login", h.finishPasskeyLogin)
	auth.Post("/email-change/confirm", h.confirmEmailChange)

	auth.Get("/me", h.RequireSession, h.me)
	auth.Patch("/me", h.RequireSession, h.updateProfile)
	auth.Put("/me/avatar", h.RequireSession, h.setAvatar)
	auth.Get("/me/addresses", h.RequireSession, h.listAddresses)
	auth.Post("/me/addresses", h.RequireSession, h.addAddress)
	auth.Delete("/me/addresses/:id", h.RequireSession, h.removeAddress)
	auth.Post("/password", h.RequireSession, h.changePassword)
	auth.Post("/email-change", h.RequireSession, h.requestEmailChange)
	auth.Post("/logout", h.RequireSession, h.logout)
	auth.Post("/logout-all", h.RequireSession, h.logoutEverywhere)
	auth.Post("/verify-email/resend", h.RequireSession, h.resendVerification)
	auth.Post("/passkey-prompt/snooze", h.RequireSession, h.snoozePasskeyPrompt)
	auth.Post("/step-up/password", h.RequireSession, h.stepUpWithPassword)
	auth.Post("/step-up/passkey/options", h.RequireSession, h.beginPasskeyStepUp)
	auth.Post("/step-up/passkey", h.RequireSession, h.finishPasskeyStepUp)
	auth.Get("/passkeys", h.RequireSession, h.listPasskeys)
	auth.Post("/passkeys/options", h.RequireSession, h.beginPasskeyRegistration)
	auth.Post("/passkeys", h.RequireSession, h.finishPasskeyRegistration)
	auth.Patch("/passkeys/:id", h.RequireSession, h.renamePasskey)
	auth.Delete("/passkeys/:id", h.RequireSession, h.deletePasskey)
}

type failureRule struct {
	target error
	status int
	code   string
}

var failureRules = []failureRule{
	{domain.ErrInvalidCredentials, http.StatusUnauthorized, httpx.CodeInvalidCredentials},
	{domain.ErrWrongPassword, http.StatusUnauthorized, httpx.CodeWrongPassword},
	{domain.ErrEmailTaken, http.StatusConflict, httpx.CodeEmailTaken},
	{domain.ErrLinkInvalid, http.StatusGone, httpx.CodeLinkInvalid},
	{domain.ErrCaptchaFailed, http.StatusBadRequest, httpx.CodeCaptchaFailed},
	{domain.ErrSessionExpired, http.StatusUnauthorized, httpx.CodeSessionExpired},
	{domain.ErrStepUpRequired, http.StatusForbidden, httpx.CodeStepUpRequired},
	{domain.ErrEmailNotVerified, http.StatusForbidden, httpx.CodeEmailNotVerified},
	{domain.ErrAlreadyVerified, http.StatusConflict, httpx.CodeAlreadyVerified},
	{domain.ErrPasskeyLimitReached, http.StatusConflict, httpx.CodePasskeyLimitReached},
	{domain.ErrPasskeyCloned, http.StatusForbidden, httpx.CodePasskeyCloned},
	{domain.ErrPasskeyFailed, http.StatusBadRequest, httpx.CodePasskeyFailed},
	{domain.ErrNotFound, http.StatusNotFound, httpx.CodeNotFound},
	{domain.ErrDemoAccountProtected, http.StatusForbidden, httpx.CodeDemoAccountProtected},
	{domain.ErrAddressLimitReached, http.StatusConflict, httpx.CodeAddressLimitReached},
	{httpx.ErrMalformedBody, http.StatusBadRequest, httpx.CodeValidationFailed},
}

func (h *Handler) fail(c fiber.Ctx, err error) error {
	var validation domain.ValidationError
	if errors.As(err, &validation) {
		return h.responder.Fail(c, httpx.Failure{Status: http.StatusUnprocessableEntity, Code: httpx.CodeValidationFailed, Fields: fieldErrors(validation)})
	}
	var limited domain.RateLimitedError
	if errors.As(err, &limited) {
		minutes := domain.RetryMinutes(limited.RetryAfter)
		c.Set("Retry-After", strconv.Itoa(minutes*60))
		return h.responder.Fail(c, httpx.Failure{Status: http.StatusTooManyRequests, Code: httpx.CodeRateLimited, Params: map[string]string{"n": strconv.Itoa(minutes)}})
	}
	for _, rule := range failureRules {
		if errors.Is(err, rule.target) {
			return h.responder.Fail(c, httpx.Failure{Status: rule.status, Code: rule.code})
		}
	}
	h.logger.Error("auth request failed", slog.String("request_id", httpx.RequestID(c)), slog.String("error", err.Error()))
	return h.responder.Fail(c, httpx.Failure{Status: http.StatusInternalServerError, Code: httpx.CodeInternal})
}

func fieldErrors(validation domain.ValidationError) []httpx.FieldError {
	fields := make([]httpx.FieldError, 0, len(validation.Fields))
	for _, field := range validation.Fields {
		fields = append(fields, httpx.FieldError{Field: field.Field, Code: field.Code, Message: httpx.FieldMessage(field.Code)})
	}
	return fields
}

func (h *Handler) respond(c fiber.Ctx, data any, err error) error {
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, data)
}
