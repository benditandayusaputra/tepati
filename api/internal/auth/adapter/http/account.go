package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
)

type registerRequest struct {
	FullName     string `json:"full_name"`
	Email        string `json:"email"`
	Password     string `json:"password"`
	WhatsApp     string `json:"whatsapp"`
	AcceptsTerms bool   `json:"accepts_terms"`
	CaptchaToken string `json:"captcha_token"`
}

type loginRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	CaptchaToken string `json:"captcha_token"`
}

type tokenRequest struct {
	Token string `json:"token"`
}

type captchaRequest struct {
	CaptchaToken string `json:"captcha_token"`
}

type passwordResetRequest struct {
	Email        string `json:"email"`
	CaptchaToken string `json:"captcha_token"`
}

type passwordResetConfirmRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type passwordRequest struct {
	Password string `json:"password"`
}

type profileResponse struct {
	FullName            string     `json:"full_name"`
	Email               string     `json:"email"`
	WhatsApp            string     `json:"whatsapp"`
	AvatarFileID        *uuid.UUID `json:"avatar_file_id"`
	IsVerified          bool       `json:"is_verified"`
	IsDemo              bool       `json:"is_demo"`
	ShouldPromptPasskey bool       `json:"should_prompt_passkey"`
	StepUpUntil         *time.Time `json:"step_up_until"`
}

func (h *Handler) register(c fiber.Ctx) error {
	var request registerRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	result, err := h.service.Register(c.Context(), usecase.RegisterInput{
		Registration: domain.Registration{
			FullName: request.FullName, Email: request.Email, Password: request.Password,
			WhatsApp: request.WhatsApp, AcceptsTerms: request.AcceptsTerms,
		},
		CaptchaToken: request.CaptchaToken,
		ClientIP:     proxysign.ClientIP(c),
		UserAgent:    c.Get(fiber.HeaderUserAgent),
		DeviceID:     c.Cookies(DeviceCookie),
	})
	if err != nil {
		return h.fail(c, err)
	}
	h.cookies.startSession(c, result)
	return h.responder.OK(c, nil)
}

func (h *Handler) login(c fiber.Ctx) error {
	var request loginRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	result, err := h.service.Login(c.Context(), usecase.LoginInput{
		Email: request.Email, Password: request.Password, CaptchaToken: request.CaptchaToken,
		ClientIP: proxysign.ClientIP(c), UserAgent: c.Get(fiber.HeaderUserAgent), DeviceID: c.Cookies(DeviceCookie),
	})
	if err != nil {
		return h.fail(c, err)
	}
	h.cookies.startSession(c, result)
	return h.responder.OK(c, nil)
}

func (h *Handler) refresh(c fiber.Ctx) error {
	tokens, err := h.service.Refresh(c.Context(), c.Cookies(RefreshCookie))
	if err != nil {
		h.cookies.endSession(c)
		return h.fail(c, err)
	}
	h.cookies.setTokens(c, tokens)
	return h.responder.OK(c, nil)
}

func (h *Handler) me(c fiber.Ctx) error {
	profile, err := h.service.CurrentUser(c.Context(), principalOf(c))
	return h.respond(c, profileResponse(profile), err)
}

func (h *Handler) logout(c fiber.Ctx) error {
	err := h.service.Logout(c.Context(), principalOf(c))
	h.cookies.endSession(c)
	return h.respond(c, nil, err)
}

func (h *Handler) logoutEverywhere(c fiber.Ctx) error {
	err := h.service.LogoutEverywhere(c.Context(), principalOf(c))
	h.cookies.endSession(c)
	return h.respond(c, nil, err)
}

func (h *Handler) verifyEmail(c fiber.Ctx) error {
	var request tokenRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.VerifyEmail(c.Context(), request.Token))
}

func (h *Handler) resendVerification(c fiber.Ctx) error {
	var request captchaRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	err := h.service.ResendVerification(c.Context(), usecase.ResendInput{
		Principal: principalOf(c), CaptchaToken: request.CaptchaToken, ClientIP: proxysign.ClientIP(c),
	})
	return h.respond(c, nil, err)
}

func (h *Handler) requestPasswordReset(c fiber.Ctx) error {
	var request passwordResetRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	err := h.service.RequestPasswordReset(c.Context(), usecase.PasswordResetRequest{
		Email: request.Email, CaptchaToken: request.CaptchaToken, ClientIP: proxysign.ClientIP(c),
	})
	return h.respond(c, nil, err)
}

func (h *Handler) resetPassword(c fiber.Ctx) error {
	var request passwordResetConfirmRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.ResetPassword(c.Context(), request.Token, request.Password))
}

func (h *Handler) snoozePasskeyPrompt(c fiber.Ctx) error {
	return h.respond(c, nil, h.service.SnoozePasskeyPrompt(c.Context(), principalOf(c)))
}

func (h *Handler) stepUpWithPassword(c fiber.Ctx) error {
	var request passwordRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.StepUpWithPassword(c.Context(), principalOf(c), request.Password, proxysign.ClientIP(c)))
}
