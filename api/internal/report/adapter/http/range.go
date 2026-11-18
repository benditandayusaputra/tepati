package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

func rangeRequestOf(c fiber.Ctx) domain.RangeRequest {
	return domain.RangeRequest{Preset: c.Query("preset"), From: c.Query("from"), To: c.Query("to")}
}
