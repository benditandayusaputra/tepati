package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
	"github.com/benditandayusaputra/tepati/api/internal/org/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

func (h *Handler) provinces(c fiber.Ctx) error {
	provinces, err := h.service.Provinces(c.Context())
	views := make([]regionView, 0, len(provinces))
	for _, province := range provinces {
		views = append(views, regionView{Code: province.Code, Name: province.Name, Timezone: province.Timezone})
	}
	return h.respond(c, views, err)
}

func (h *Handler) cities(c fiber.Ctx) error {
	cities, err := h.service.Cities(c.Context(), c.Params("code"))
	views := make([]regionView, 0, len(cities))
	for _, city := range cities {
		views = append(views, regionView{Code: city.Code, Name: city.Name})
	}
	return h.respond(c, views, err)
}

func (h *Handler) categories(c fiber.Ctx) error {
	categories, err := h.service.Categories(c.Context())
	views := make([]categoryView, 0, len(categories))
	for _, category := range categories {
		views = append(views, categoryView(category))
	}
	return h.respond(c, views, err)
}

func (h *Handler) create(c fiber.Ctx) error {
	var request createRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	organization, err := h.service.Create(c.Context(), h.actor(c), usecase.CreateInput{Type: domain.Type(request.Type), Base: request.base()})
	return h.respond(c, organizationViewOf(organization), err)
}

func (h *Handler) mine(c fiber.Ctx) error {
	mine, err := h.service.Mine(c.Context(), h.actor(c))
	if err != nil {
		return h.fail(c, err)
	}
	return h.responder.OK(c, myOrganizationViewOf(mine))
}

func (h *Handler) updateBase(c fiber.Ctx) error {
	var request baseRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.UpdateBase(c.Context(), h.actor(c), request.base()))
}

func (h *Handler) setLocation(c fiber.Ctx) error {
	var request locationRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	coordinates := domain.Coordinates{Latitude: request.Latitude, Longitude: request.Longitude}
	return h.respond(c, nil, h.service.SetLocation(c.Context(), h.actor(c), coordinates))
}

func (h *Handler) setLogo(c fiber.Ctx) error {
	var request fileRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.SetLogo(c.Context(), h.actor(c), request.FileID))
}

func (h *Handler) setListed(c fiber.Ctx) error {
	var request listingRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.SetListed(c.Context(), h.actor(c), request.IsListed))
}

func (h *Handler) saveStoreProfile(c fiber.Ctx) error {
	var request storeProfileRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.SaveStoreProfile(c.Context(), h.actor(c), domain.StoreProfile(request)))
}

func (h *Handler) saveConsignorProfile(c fiber.Ctx) error {
	var request consignorProfileRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.SaveConsignorProfile(c.Context(), h.actor(c), domain.ConsignorProfile(request)))
}

func (h *Handler) saveJastiperProfile(c fiber.Ctx) error {
	var request jastiperProfileRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.SaveJastiperProfile(c.Context(), h.actor(c), domain.JastiperProfile(request)))
}

func (h *Handler) addPhoto(c fiber.Ctx) error {
	var request fileRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.AddPhoto(c.Context(), h.actor(c), request.FileID))
}

func (h *Handler) removePhoto(c fiber.Ctx) error {
	fileID, err := parseID(c, "fileID")
	if err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.RemovePhoto(c.Context(), h.actor(c), fileID))
}

func (h *Handler) paymentMethods(c fiber.Ctx) error {
	methods, err := h.service.PaymentMethods(c.Context(), h.actor(c))
	views := make([]paymentMethodView, 0, len(methods))
	for _, method := range methods {
		views = append(views, paymentMethodViewOf(method))
	}
	return h.respond(c, views, err)
}

func (h *Handler) addPaymentMethod(c fiber.Ctx) error {
	var request paymentMethodRequest
	if err := httpx.DecodeStrict(c, &request); err != nil {
		return h.fail(c, err)
	}
	id, err := h.service.AddPaymentMethod(c.Context(), h.actor(c), usecase.PaymentMethodInput(request))
	return h.respond(c, idView{ID: id}, err)
}

func (h *Handler) removePaymentMethod(c fiber.Ctx) error {
	id, err := parseID(c, "id")
	if err != nil {
		return h.fail(c, err)
	}
	return h.respond(c, nil, h.service.RemovePaymentMethod(c.Context(), h.actor(c), id))
}
