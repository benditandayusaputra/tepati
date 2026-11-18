package http

import (
	"github.com/gofiber/fiber/v3"
)

func (h *Handler) registerSummary(group fiber.Router) {
	group.Get("/summary", h.summary)
	group.Get("/buyer-summary", h.buyerSummary)
	group.Get("/report", h.jastiperReport)
	group.Get("/buyer-report", h.buyerReport)
}

func (h *Handler) summary(c fiber.Ctx) error {
	summary, err := h.service.Summary(c.Context(), actorOf(c))
	return h.responder.Result(c, h.logger, jastiperSummaryViewOf(summary), err)
}

func (h *Handler) buyerSummary(c fiber.Ctx) error {
	summary, err := h.service.BuyerSummary(c.Context(), actorOf(c))
	return h.responder.Result(c, h.logger, buyerSummaryViewOf(summary), err)
}
