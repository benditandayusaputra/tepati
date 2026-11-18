package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

type summaryView struct {
	ID            uuid.UUID `json:"id"`
	Number        string    `json:"number"`
	Status        string    `json:"status"`
	RecorderSide  string    `json:"recorder_side"`
	OccurredAt    time.Time `json:"occurred_at"`
	PartnershipID uuid.UUID `json:"partnership_id"`
	PartnerName   string    `json:"partner_name"`
	SoldQty       int       `json:"sold_qty"`
	StoreTimezone string    `json:"store_timezone"`
}

func (h *Handler) list(c fiber.Ctx) error {
	listFilter, err := httpx.ListFilterOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	filter := usecase.Filter{PartnershipID: httpx.OptionalID(c.Query("mitra")), Status: c.Query("status"), List: listFilter}
	page, orgID, err := h.service.List(c.Context(), actorOf(c), filter)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	views := make([]summaryView, 0, len(page.Items))
	for _, count := range page.Items {
		views = append(views, summaryViewOf(count, orgID))
	}
	return h.responder.Page(c, views, page.Next)
}

func summaryViewOf(count usecase.CountRecord, orgID uuid.UUID) summaryView {
	partner := count.ConsignorName
	if orgID == count.ConsignorID {
		partner = count.StoreName
	}
	return summaryView{
		ID: count.ID, Number: count.Number, Status: count.Status, RecorderSide: count.RecorderSide, OccurredAt: count.OccurredAt,
		PartnershipID: count.PartnershipID, PartnerName: partner, SoldQty: count.SoldQty, StoreTimezone: httpx.ZoneName(count.StoreZone),
	}
}
