package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
	"github.com/benditandayusaputra/tepati/api/internal/platform/proxysign"
)

func (h *Handler) registerManage(group fiber.Router) {
	group.Put("/sessions/:id", h.updateDraft)
	group.Post("/sessions/:id/adjust", h.adjustSession)
	group.Post("/sessions/:id/close", h.simple(h.service.CloseSession))
	group.Post("/sessions/:id/cancel", h.cancelSession)
	group.Post("/sessions/:id/duplicate", h.duplicateSession)
	group.Get("/sessions/:id/shopping", h.shoppingList)
	group.Put("/items/:id", h.updateItem)
	group.Delete("/items/:id", h.simple(h.service.DeleteItem))
	group.Get("/orders", h.jastiperOrders)
	group.Get("/money", h.money)
	group.Post("/orders/:id/cancel", h.cancelOrder)
	group.Post("/orders/:id/default", h.simple(h.service.DeclareDefault))
	group.Post("/orders/:id/review/reply", h.replyReview)
	group.Post("/lines/:id/cancel", h.simple(h.service.CancelLine))
	group.Post("/payments/:id/reject", h.reject(h.service.RejectPayment))
	group.Post("/refunds/:id/reject", h.reject(h.service.RejectRefund))
}

func signerOf(c fiber.Ctx, auth *authhttp.Handler) usecase.Signer {
	principal, _ := authhttp.PrincipalOf(c)
	signer := usecase.Signer{
		UserID: principal.UserID, IsVerified: principal.IsVerified, HasFreshStepUp: auth.HasFreshStepUp(principal),
		IP: proxysign.ClientIP(c), UserAgent: c.Get(fiber.HeaderUserAgent),
	}
	if principal.StepUpMethod != nil {
		signer.StepUpMethod = string(*principal.StepUpMethod)
	}
	return signer
}

func idAndBody[T any](c fiber.Ctx) (uuid.UUID, T, error) {
	var body T
	id, err := idOf(c)
	if err != nil {
		return id, body, err
	}
	return id, body, httpx.DecodeStrict(c, &body)
}

type itemBody struct {
	Name          string `json:"name"`
	Place         string `json:"place"`
	Estimate      int64  `json:"estimate"`
	PerBuyerLimit int    `json:"per_buyer_limit"`
}

func (b itemBody) item(id, sessionID uuid.UUID) usecase.Item {
	return usecase.Item{ID: id, SessionID: sessionID, Name: b.Name, Place: b.Place, Estimate: b.Estimate, PerBuyerLimit: b.PerBuyerLimit}
}

type adjustBody struct {
	Description   string `json:"description"`
	OrderDeadline string `json:"order_deadline"`
	OrderQuota    int    `json:"order_quota"`
	UnitQuota     int    `json:"unit_quota"`
}

func (b adjustBody) limits() (domain.Limits, error) {
	deadline, err := time.Parse(time.RFC3339, b.OrderDeadline)
	if err != nil {
		return domain.Limits{}, kernel.Invalid("order_deadline", "DATE_INVALID")
	}
	return domain.Limits{Description: b.Description, OrderDeadline: deadline, OrderQuota: b.OrderQuota, UnitQuota: b.UnitQuota}, nil
}

func (h *Handler) updateDraft(c fiber.Ctx) error {
	id, body, err := idAndBody[sessionBody](c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input, err := body.input()
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.UpdateDraft(c.Context(), actorOf(c), id, input))
}

func (h *Handler) adjustSession(c fiber.Ctx) error {
	id, body, err := idAndBody[adjustBody](c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	limits, err := body.limits()
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	err = h.service.AdjustSession(c.Context(), actorOf(c), usecase.AdjustInput{SessionID: id, Limits: limits})
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) duplicateSession(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	copyID, err := h.service.DuplicateSession(c.Context(), actorOf(c), id)
	return h.responder.Result(c, h.logger, fiber.Map{"id": copyID}, err)
}

func (h *Handler) updateItem(c fiber.Ctx) error {
	id, body, err := idAndBody[itemBody](c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.UpdateItem(c.Context(), actorOf(c), body.item(id, uuid.Nil)))
}
