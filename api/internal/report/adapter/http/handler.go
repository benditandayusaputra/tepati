package http

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
)

type Dependencies struct {
	Service   *usecase.Service
	Auth      *authhttp.Handler
	Responder httpx.Responder
	Logger    *slog.Logger
}

type Handler struct {
	service   *usecase.Service
	auth      *authhttp.Handler
	responder httpx.Responder
	logger    *slog.Logger
}

func NewHandler(deps Dependencies) *Handler {
	return &Handler{service: deps.Service, auth: deps.Auth, responder: deps.Responder, logger: deps.Logger}
}

func (h *Handler) Register(router fiber.Router) {
	router.Get("/dashboard", h.auth.RequireSession, h.dashboard)
	router.Get("/reports/sales", h.auth.RequireSession, h.salesReport)
	router.Get("/reports/settlements", h.auth.RequireSession, h.settlementReport)
	router.Get("/reports/disputes", h.auth.RequireSession, h.disputeReport)
}

func (h *Handler) dashboard(c fiber.Ctx) error {
	board, err := h.service.Dashboard(c.Context(), actorOf(c))
	return h.responder.Result(c, h.logger, dashboardViewOf(board), err)
}
