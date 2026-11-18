package http

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

type reasonBody struct {
	Reason string `json:"reason"`
}

type replyBody struct {
	Reply string `json:"reply"`
}

func (h *Handler) cancelSession(c fiber.Ctx) error {
	id, body, err := idAndBody[reasonBody](c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	err = h.service.CancelSession(c.Context(), signerOf(c, h.auth), usecase.CancelSessionInput{SessionID: id, Reason: body.Reason})
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) cancelOrder(c fiber.Ctx) error {
	id, body, err := idAndBody[reasonBody](c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	err = h.service.CancelOrder(c.Context(), signerOf(c, h.auth), usecase.CancelInput{OrderID: id, Reason: body.Reason})
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) reject(apply func(context.Context, usecase.Actor, usecase.RejectInput) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, body, err := idAndBody[reasonBody](c)
		if err != nil {
			return h.responder.Error(c, h.logger, err)
		}
		err = apply(c.Context(), actorOf(c), usecase.RejectInput{PaymentID: id, Reason: body.Reason})
		return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
	}
}

func (h *Handler) replyReview(c fiber.Ctx) error {
	id, body, err := idAndBody[replyBody](c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.ReplyReview(c.Context(), actorOf(c), id, body.Reply))
}
