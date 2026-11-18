package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

func (h *Handler) registerAssets(group fiber.Router) {
	group.Get("/assets", h.assets)
	group.Post("/assets", h.addAsset)
	group.Post("/assets/preview", h.previewAsset)
	group.Post("/assets/:id/dispose", h.disposeAsset)
	group.Get("/assets/:id/schedule", h.assetSchedule)
}

type assetBody struct {
	Name         string `json:"name"`
	Account      string `json:"account"`
	AcquiredOn   string `json:"acquired_on"`
	Cost         int64  `json:"cost"`
	Residual     int64  `json:"residual"`
	UsefulMonths int    `json:"useful_months"`
	Method       string `json:"method"`
	PaidFrom     string `json:"paid_from"`
}

func (b assetBody) asset() (domain.Asset, error) {
	acquired, err := parseDate(b.AcquiredOn, "acquired_on")
	return domain.Asset{Account: b.Account, Cost: b.Cost, Residual: b.Residual, UsefulMonths: b.UsefulMonths, Method: b.Method, AcquiredOn: acquired}, err
}

type assetView struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Account          string    `json:"account"`
	AcquiredOn       string    `json:"acquired_on"`
	Cost             int64     `json:"cost"`
	Residual         int64     `json:"residual"`
	UsefulMonths     int       `json:"useful_months"`
	Method           string    `json:"method"`
	Accumulated      int64     `json:"accumulated"`
	BookValue        int64     `json:"book_value"`
	Monthly          int64     `json:"monthly"`
	IsDisposed       bool      `json:"is_disposed"`
	DisposedOn       *string   `json:"disposed_on"`
	DisposalProceeds *int64    `json:"disposal_proceeds"`
}

func assetViewOf(asset usecase.AssetView) assetView {
	return assetView{
		ID: asset.ID, Name: asset.Name, Account: asset.Asset.Account, AcquiredOn: asset.Asset.AcquiredOn.Format(dateLayout),
		Cost: asset.Asset.Cost, Residual: asset.Asset.Residual, UsefulMonths: asset.Asset.UsefulMonths, Method: asset.Asset.Method,
		Accumulated: asset.Accumulated, BookValue: asset.BookValue, Monthly: asset.Monthly, IsDisposed: asset.DisposedOn != nil,
		DisposedOn: optionalDate(asset.DisposedOn), DisposalProceeds: asset.Proceeds,
	}
}

func (h *Handler) assets(c fiber.Ctx) error {
	assets, err := h.service.Assets(c.Context(), actorOf(c))
	views := make([]assetView, 0, len(assets))
	for _, asset := range assets {
		views = append(views, assetViewOf(asset))
	}
	return h.responder.Result(c, h.logger, views, err)
}

type scheduleRowView struct {
	Month       string `json:"month"`
	Charge      int64  `json:"charge"`
	Accumulated int64  `json:"accumulated"`
	BookValue   int64  `json:"book_value"`
	Status      string `json:"status"`
}

func (h *Handler) assetSchedule(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	schedule, err := h.service.AssetSchedule(c.Context(), actorOf(c), id)
	rows := make([]scheduleRowView, 0, len(schedule.Rows))
	for _, row := range schedule.Rows {
		rows = append(rows, scheduleRowView{Month: row.Month.Format(monthLayout), Charge: row.Charge, Accumulated: row.Accumulated, BookValue: row.BookValue, Status: row.Status})
	}
	return h.responder.Result(c, h.logger, fiber.Map{"asset": assetViewOf(schedule.Asset), "rows": rows}, err)
}

func (h *Handler) addAsset(c fiber.Ctx) error {
	var body assetBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	asset, err := body.asset()
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	id, err := h.service.AddAsset(c.Context(), actorOf(c), usecase.AssetInput{Name: body.Name, Asset: asset, PaidFrom: body.PaidFrom})
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

func (h *Handler) previewAsset(c fiber.Ctx) error {
	var body assetBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	asset, err := body.asset()
	if err == nil {
		err = domain.ValidateAsset(asset, 0)
	}
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.OK(c, fiber.Map{"monthly": h.service.Schedule(asset)})
}

func (h *Handler) disposeAsset(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body struct {
		Proceeds   int64  `json:"proceeds"`
		PaidTo     string `json:"paid_to"`
		DisposedOn string `json:"disposed_on"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	disposedOn, err := parseDate(body.DisposedOn, "disposed_on")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.DisposalInput{AssetID: id, Proceeds: body.Proceeds, PaidTo: body.PaidTo, DisposedOn: disposedOn}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.DisposeAsset(c.Context(), actorOf(c), input))
}
