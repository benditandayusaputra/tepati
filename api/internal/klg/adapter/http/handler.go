package http

import (
	"encoding/base64"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/klg/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

const noStore = "no-store"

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
	group := router.Group("/in-person", h.auth.RequireSession)
	group.Get("/key", h.key)
	group.Post("/key/revoke", h.revoke)
}

type keyView struct {
	UserID  string `json:"user_id"`
	Key     string `json:"key"`
	Version int    `json:"version"`
}

func (h *Handler) key(c fiber.Ctx) error {
	principal, _ := authhttp.PrincipalOf(c)
	key, err := h.service.KeyOf(c.Context(), principal.UserID)
	c.Set(fiber.HeaderCacheControl, noStore)
	view := keyView{UserID: principal.UserID.String(), Key: base64.StdEncoding.EncodeToString(key.Bytes), Version: key.Version}
	return h.responder.Result(c, h.logger, view, err)
}

func (h *Handler) revoke(c fiber.Ctx) error {
	principal, _ := authhttp.PrincipalOf(c)
	return h.responder.Result(c, h.logger, fiber.Map{"revoked": true}, h.service.Revoke(c.Context(), principal.UserID))
}
