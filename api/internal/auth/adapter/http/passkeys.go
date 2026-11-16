package http

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
)

type ceremonyResponse struct {
	Options json.RawMessage `json:"options"`
}

type credentialRequest struct {
	Credential json.RawMessage `json:"credential"`
}

type registrationRequest struct {
	Name       string          `json:"name"`
	Credential json.RawMessage `json:"credential"`
}

type renameRequest struct {
	Name string `json:"name"`
}

type passkeyResponse struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	CreatedAt   time.Time  `json:"created_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	IsSynced    bool       `json:"is_synced"`
	IsSuspended bool       `json:"is_suspended"`
}

func (h *Handler) ceremony(c fiber.Ctx, ceremony usecase.Ceremony, err error) error {
	return h.respond(c, ceremonyResponse{Options: ceremony.Options}, err)
}

func (h *Handler) beginPasskeyRegistration(c fiber.Ctx) error {
	ceremony, err := h.service.BeginPasskeyRegistration(c.Context(), principalOf(c))
	return h.ceremony(c, ceremony, err)
}

func (h *Handler) finishPasskeyRegistration(c fiber.Ctx) error {
	var request registrationRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	name := request.Name
	if strings.TrimSpace(name) == "" {
		name = domain.DeviceLabel(c.Get(fiber.HeaderUserAgent))
	}
	err := h.service.FinishPasskeyRegistration(c.Context(), usecase.PasskeyRegistration{
		Principal: principalOf(c), Name: name, Response: request.Credential,
	})
	return h.respond(c, nil, err)
}

func (h *Handler) listPasskeys(c fiber.Ctx) error {
	passkeys, err := h.service.ListPasskeys(c.Context(), principalOf(c))
	responses := make([]passkeyResponse, 0, len(passkeys))
	for _, passkey := range passkeys {
		responses = append(responses, passkeyResponse{
			ID: passkey.ID, Name: passkey.Name, CreatedAt: passkey.CreatedAt, LastUsedAt: passkey.LastUsedAt,
			IsSynced: passkey.BackupEligible, IsSuspended: passkey.IsSuspended(),
		})
	}
	return h.respond(c, responses, err)
}

func (h *Handler) renamePasskey(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	var request renameRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.RenamePasskey(c.Context(), principalOf(c), id, request.Name))
}

func (h *Handler) deletePasskey(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	return h.respond(c, nil, h.service.DeletePasskey(c.Context(), principalOf(c), id))
}

func (h *Handler) beginPasskeyLogin(c fiber.Ctx) error {
	ceremony, err := h.service.BeginPasskeyLogin(c.Context(), proxysign.ClientIP(c))
	return h.ceremony(c, ceremony, err)
}

func (h *Handler) finishPasskeyLogin(c fiber.Ctx) error {
	var request credentialRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	result, err := h.service.FinishPasskeyLogin(c.Context(), usecase.PasskeyLoginInput{
		Response: request.Credential, ClientIP: proxysign.ClientIP(c),
		UserAgent: c.Get(fiber.HeaderUserAgent), DeviceID: c.Cookies(DeviceCookie),
	})
	if err != nil {
		return h.fail(c, err)
	}
	h.cookies.startSession(c, result)
	return h.responder.OK(c, nil)
}

func (h *Handler) beginPasskeyStepUp(c fiber.Ctx) error {
	ceremony, err := h.service.BeginPasskeyStepUp(c.Context(), principalOf(c))
	return h.ceremony(c, ceremony, err)
}

func (h *Handler) finishPasskeyStepUp(c fiber.Ctx) error {
	var request credentialRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.FinishPasskeyStepUp(c.Context(), principalOf(c), request.Credential))
}
