package http

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

func (h *Handler) simple(apply func(context.Context, usecase.Actor, uuid.UUID) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := idOf(c)
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		return h.responder.Result(c, h.logger, fiber.Map{"id": id}, apply(c.Context(), actorOf(c), id))
	}
}
