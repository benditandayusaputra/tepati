package http

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/notify/domain"
	"github.com/benditandayusaputra/tepati/api/internal/notify/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

const (
	keepAliveEvery = 25 * time.Second
	streamTimeout  = 10 * time.Second
)

type Subscriber interface {
	Subscribe(userID uuid.UUID) (<-chan struct{}, func())
}

type Handler struct {
	service   *usecase.Service
	hub       Subscriber
	auth      *authhttp.Handler
	responder httpx.Responder
	logger    *slog.Logger
}

type Dependencies struct {
	Service   *usecase.Service
	Hub       Subscriber
	Auth      *authhttp.Handler
	Responder httpx.Responder
	Logger    *slog.Logger
}

func NewHandler(deps Dependencies) *Handler {
	return &Handler{service: deps.Service, hub: deps.Hub, auth: deps.Auth, responder: deps.Responder, logger: deps.Logger}
}

func (h *Handler) Register(router fiber.Router) {
	group := router.Group("/notifications", h.auth.RequireSession)
	group.Get("/", h.inbox)
	group.Get("/stream", h.stream)
	group.Post("/read-all", h.readAll)
	group.Post("/:id/read", h.read)
}

func userOf(c fiber.Ctx) uuid.UUID {
	principal, _ := authhttp.PrincipalOf(c)
	return principal.UserID
}

type notificationView struct {
	ID        uuid.UUID  `json:"id"`
	Type      string     `json:"type"`
	Urgency   string     `json:"urgency"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Link      string     `json:"link"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type inboxView struct {
	Items      []notificationView `json:"items"`
	Unread     int                `json:"unread"`
	Filter     string             `json:"filter"`
	NextCursor string             `json:"next_cursor"`
	HasMore    bool               `json:"has_more"`
}

func (h *Handler) inbox(c fiber.Ctx) error {
	query, err := inboxQueryOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	inbox, err := h.service.Inbox(c.Context(), userOf(c), query)
	view := inboxView{Items: make([]notificationView, 0, len(inbox.Items)), Unread: inbox.Unread, Filter: string(inbox.Filter)}
	for _, item := range inbox.Items {
		view.Items = append(view.Items, notificationView(item))
	}
	if inbox.NextCursor != nil {
		view.NextCursor, view.HasMore = inbox.NextCursor.String(), true
	}
	return h.responder.Result(c, h.logger, view, err)
}

func inboxQueryOf(c fiber.Ctx) (usecase.InboxQuery, error) {
	query := usecase.InboxQuery{Filter: domain.ParseInboxFilter(c.Query("saring"))}
	raw := c.Query("cursor")
	if raw == "" {
		return query, nil
	}
	after, err := uuid.Parse(raw)
	if err != nil {
		return usecase.InboxQuery{}, kernel.ErrNotFound
	}
	query.After = &after
	return query, nil
}

func (h *Handler) read(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.responder.Error(c, h.logger, kernel.ErrNotFound)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.MarkRead(c.Context(), userOf(c), id))
}

func (h *Handler) readAll(c fiber.Ctx) error {
	return h.responder.Result(c, h.logger, fiber.Map{"ok": true}, h.service.MarkAllRead(c.Context(), userOf(c)))
}

type snapshotView struct {
	Unread int               `json:"unread"`
	Latest *notificationView `json:"latest"`
}

func (h *Handler) stream(c fiber.Ctx) error {
	userID := userOf(c)
	signal, unsubscribe := h.hub.Subscribe(userID)
	c.Set(fiber.HeaderContentType, "text/event-stream")
	c.Set(fiber.HeaderCacheControl, "no-cache")
	c.Set("X-Accel-Buffering", "no")
	return c.SendStreamWriter(func(writer *bufio.Writer) {
		defer unsubscribe()
		h.serve(writer, userID, signal)
	})
}

func (h *Handler) serve(writer *bufio.Writer, userID uuid.UUID, signal <-chan struct{}) {
	if !h.pushSnapshot(writer, userID) {
		return
	}
	ticker := time.NewTicker(keepAliveEvery)
	defer ticker.Stop()
	isOpen := true
	for isOpen {
		select {
		case <-signal:
			isOpen = h.pushSnapshot(writer, userID)
		case <-ticker.C:
			isOpen = keepAlive(writer)
		}
	}
}

func keepAlive(writer *bufio.Writer) bool {
	if _, err := writer.WriteString(": tetap tersambung\n\n"); err != nil {
		return false
	}
	return writer.Flush() == nil
}

func (h *Handler) pushSnapshot(writer *bufio.Writer, userID uuid.UUID) bool {
	ctx, cancel := context.WithTimeout(context.Background(), streamTimeout)
	defer cancel()
	snapshot, err := h.service.Snapshot(ctx, userID)
	if err != nil {
		h.logger.Error("notification snapshot", slog.String("error", err.Error()))
		return false
	}
	view := snapshotView{Unread: snapshot.Unread}
	if snapshot.Latest != nil {
		latest := notificationView(*snapshot.Latest)
		view.Latest = &latest
	}
	payload, err := json.Marshal(view)
	if err != nil {
		return false
	}
	if _, err := fmt.Fprintf(writer, "event: notification\ndata: %s\n\n", payload); err != nil {
		return false
	}
	return writer.Flush() == nil
}
