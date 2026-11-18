package http

import (
	"github.com/gofiber/fiber/v3"

	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

func rangeRequestOf(c fiber.Ctx) reportdomain.RangeRequest {
	return reportdomain.RangeRequest{Preset: c.Query("preset"), From: c.Query("from"), To: c.Query("to")}
}

func (h *Handler) jastiperReport(c fiber.Ctx) error {
	report, err := h.service.JastiperReport(c.Context(), actorOf(c), rangeRequestOf(c))
	return h.responder.Result(c, h.logger, jastiperReportViewOf(report), err)
}

func (h *Handler) buyerReport(c fiber.Ctx) error {
	report, err := h.service.BuyerReport(c.Context(), actorOf(c), rangeRequestOf(c))
	return h.responder.Result(c, h.logger, buyerReportViewOf(report), err)
}
