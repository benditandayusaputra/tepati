package http

import (
	"github.com/gofiber/fiber/v3"

	authhttp "github.com/benditandayusaputra/tepati/api/internal/auth/adapter/http"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
)

func actorOf(c fiber.Ctx) usecase.Actor {
	principal, _ := authhttp.PrincipalOf(c)
	return usecase.Actor{UserID: principal.UserID}
}

func (h *Handler) salesReport(c fiber.Ctx) error {
	report, err := h.service.SalesReport(c.Context(), actorOf(c), rangeRequestOf(c))
	return h.responder.Result(c, h.logger, salesReportViewOf(report), err)
}

func (h *Handler) settlementReport(c fiber.Ctx) error {
	report, err := h.service.SettlementReport(c.Context(), actorOf(c), rangeRequestOf(c))
	return h.responder.Result(c, h.logger, settlementReportViewOf(report), err)
}

func (h *Handler) disputeReport(c fiber.Ctx) error {
	report, err := h.service.DisputeReport(c.Context(), actorOf(c), rangeRequestOf(c))
	return h.responder.Result(c, h.logger, disputeReportViewOf(report), err)
}
