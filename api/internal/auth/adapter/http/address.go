package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type addressRequest struct {
	Label      string `json:"label"`
	Recipient  string `json:"recipient"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	CityCode   string `json:"city_code"`
	PostalCode string `json:"postal_code"`
}

type addressView struct {
	ID         uuid.UUID `json:"id"`
	Label      string    `json:"label"`
	Recipient  string    `json:"recipient"`
	Phone      string    `json:"phone"`
	Address    string    `json:"address"`
	CityCode   string    `json:"city_code"`
	CityName   string    `json:"city_name"`
	PostalCode string    `json:"postal_code"`
}

func (h *Handler) listAddresses(c fiber.Ctx) error {
	records, err := h.service.DeliveryAddresses(c.Context(), principalOf(c).UserID)
	views := make([]addressView, 0, len(records))
	for _, record := range records {
		views = append(views, addressViewOf(record))
	}
	return h.respond(c, views, err)
}

func addressViewOf(record usecase.DeliveryAddressRecord) addressView {
	address := record.Address
	return addressView{
		ID: record.ID, Label: address.Label, Recipient: address.Recipient, Phone: address.Phone,
		Address: address.Address, CityCode: address.CityCode, CityName: record.CityName, PostalCode: address.PostalCode,
	}
}

func (h *Handler) addAddress(c fiber.Ctx) error {
	var request addressRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	id, err := h.service.AddDeliveryAddress(c.Context(), principalOf(c), domain.DeliveryAddress(request))
	return h.respond(c, fiber.Map{"id": id}, err)
}

func (h *Handler) removeAddress(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return h.fail(c, domain.ErrNotFound)
	}
	return h.respond(c, nil, h.service.RemoveDeliveryAddress(c.Context(), principalOf(c), id))
}
