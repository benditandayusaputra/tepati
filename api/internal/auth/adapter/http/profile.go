package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
)

type profileRequest struct {
	FullName string `json:"full_name"`
	WhatsApp string `json:"whatsapp"`
}

type avatarRequest struct {
	FileID *uuid.UUID `json:"file_id"`
}

type passwordChangeRequest struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
	PasswordRepeat  string `json:"password_repeat"`
}

type emailChangeRequest struct {
	NewEmail string `json:"new_email"`
}

func (h *Handler) updateProfile(c fiber.Ctx) error {
	var request profileRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	err := h.service.UpdateProfile(c.Context(), usecase.ProfileUpdate{
		Principal: principalOf(c), FullName: request.FullName, WhatsApp: request.WhatsApp,
	})
	return h.respond(c, nil, err)
}

func (h *Handler) setAvatar(c fiber.Ctx) error {
	var request avatarRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.SetAvatar(c.Context(), principalOf(c), request.FileID))
}

func (h *Handler) changePassword(c fiber.Ctx) error {
	var request passwordChangeRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	tokens, err := h.service.ChangePassword(c.Context(), usecase.PasswordChangeInput{
		Principal: principalOf(c), CurrentPassword: request.CurrentPassword,
		NewPassword: request.Password, NewPasswordRepeat: request.PasswordRepeat,
		ClientIP: proxysign.ClientIP(c), UserAgent: c.Get(fiber.HeaderUserAgent),
	})
	if err != nil {
		return h.fail(c, err)
	}
	h.cookies.setTokens(c, tokens)
	return h.responder.OK(c, nil)
}

func (h *Handler) requestEmailChange(c fiber.Ctx) error {
	var request emailChangeRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	email, err := h.service.RequestEmailChange(c.Context(), usecase.EmailChangeRequest{
		Principal: principalOf(c), NewEmail: request.NewEmail,
	})
	return h.respond(c, fiber.Map{"new_email": email}, err)
}

func (h *Handler) confirmEmailChange(c fiber.Ctx) error {
	var request tokenRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	email, err := h.service.ConfirmEmailChange(c.Context(), request.Token)
	return h.respond(c, fiber.Map{"email": email}, err)
}
