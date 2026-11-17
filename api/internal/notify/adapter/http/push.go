package http

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/notify/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type PushHandler struct {
	service   *usecase.PushService
	auth      *authhttp.Handler
	responder httpx.Responder
	logger    *slog.Logger
}

func NewPushHandler(service *usecase.PushService, auth *authhttp.Handler, responder httpx.Responder, logger *slog.Logger) *PushHandler {
	return &PushHandler{service: service, auth: auth, responder: responder, logger: logger}
}

func (h *PushHandler) Register(router fiber.Router) {
	push := router.Group("/push", h.auth.RequireSession)
	push.Get("/key", h.key)
	push.Post("/subscriptions", h.subscribe)
	push.Post("/subscriptions/remove", h.unsubscribe)
	push.Post("/test", h.test)
	notifications := router.Group("/notifications", h.auth.RequireSession)
	notifications.Get("/receipts/closures", h.closureReceipts)
	notifications.Post("/:id/delivered", h.delivered)
}

func (h *PushHandler) key(c fiber.Ctx) error {
	return h.responder.Result(c, h.logger, fiber.Map{"public_key": h.service.PublicKey()}, nil)
}

type subscriptionBody struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func (h *PushHandler) subscribe(c fiber.Ctx) error {
	var body subscriptionBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	err := h.service.Subscribe(c.Context(), userOf(c), usecase.PushSubscription{
		Endpoint: body.Endpoint, P256dh: body.Keys.P256dh, Auth: body.Keys.Auth, UserAgent: c.Get(fiber.HeaderUserAgent),
	})
	return h.responder.Result(c, h.logger, fiber.Map{"subscribed": err == nil}, err)
}

type endpointBody struct {
	Endpoint string `json:"endpoint"`
}

func (h *PushHandler) unsubscribe(c fiber.Ctx) error {
	var body endpointBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"removed": true}, h.service.Unsubscribe(c.Context(), userOf(c), body.Endpoint))
}

func (h *PushHandler) test(c fiber.Ctx) error {
	return h.responder.Result(c, h.logger, fiber.Map{"sent": true}, h.service.SendTest(c.Context(), userOf(c)))
}

func (h *PushHandler) delivered(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.responder.Error(c, h.logger, kernel.ErrNotFound)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Delivered(c.Context(), userOf(c), id))
}

type receiptView struct {
	RecipientName string     `json:"recipient_name"`
	SentAt        time.Time  `json:"sent_at"`
	DeliveredAt   *time.Time `json:"delivered_at"`
	ReadAt        *time.Time `json:"read_at"`
}

func (h *PushHandler) closureReceipts(c fiber.Ctx) error {
	receipts, err := h.service.ClosureReceipts(c.Context(), userOf(c))
	views := make([]receiptView, 0, len(receipts))
	for _, receipt := range receipts {
		views = append(views, receiptView(receipt))
	}
	return h.responder.Result(c, h.logger, views, err)
}
