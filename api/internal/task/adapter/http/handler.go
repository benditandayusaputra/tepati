package http

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/task/usecase"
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
	router.Get("/tasks", h.auth.RequireSession, h.inbox)
}

type taskView struct {
	Kind        string    `json:"kind"`
	Group       string    `json:"group"`
	Title       string    `json:"title"`
	PartnerName string    `json:"partner_name"`
	Amount      int64     `json:"amount"`
	DueAt       time.Time `json:"due_at"`
	Consequence string    `json:"consequence"`
	Link        string    `json:"link"`
	IsWaiting   bool      `json:"is_waiting"`
}

type inboxView struct {
	Tasks      []taskView `json:"tasks"`
	OpenCount  int        `json:"open_count"`
	ServerTime time.Time  `json:"server_time"`
}

func (h *Handler) inbox(c fiber.Ctx) error {
	principal, _ := authhttp.PrincipalOf(c)
	inbox, err := h.service.Inbox(c.Context(), principal.UserID)
	view := inboxView{Tasks: make([]taskView, 0, len(inbox.Tasks)), OpenCount: inbox.OpenCount, ServerTime: inbox.ServerTime}
	for _, task := range inbox.Tasks {
		view.Tasks = append(view.Tasks, taskView(task))
	}
	return h.responder.Result(c, h.logger, view, err)
}
