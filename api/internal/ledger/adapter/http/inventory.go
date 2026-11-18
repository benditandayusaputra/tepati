package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/httpx"
)

func (h *Handler) registerInventory(group fiber.Router) {
	group.Get("/materials", h.materials)
	group.Post("/materials", h.createMaterial)
	group.Post("/materials/:id/purchases", h.purchase)
	group.Post("/materials/:id/count", h.countMaterial)
	group.Get("/materials/:id/movements", h.movements)
	group.Get("/products", h.products)
	group.Get("/products/:id/cost", h.productCost)
	group.Put("/products/:id/recipe", h.saveRecipe)
	group.Post("/productions", h.produce)
}

type materialView struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Unit  string    `json:"unit"`
	Kind  string    `json:"kind"`
	Qty   int64     `json:"qty"`
	Value int64     `json:"value"`
}

func materialViewOf(material usecase.Material) materialView {
	return materialView{ID: material.ID, Name: material.Name, Unit: material.Unit, Kind: material.Kind, Qty: material.Stock.Qty, Value: material.Stock.Value}
}

func (h *Handler) materials(c fiber.Ctx) error {
	materials, err := h.service.Materials(c.Context(), actorOf(c))
	views := make([]materialView, 0, len(materials))
	for _, material := range materials {
		views = append(views, materialViewOf(material))
	}
	return h.responder.Result(c, h.logger, views, err)
}

func (h *Handler) createMaterial(c fiber.Ctx) error {
	var body struct {
		Name string `json:"name"`
		Unit string `json:"unit"`
		Kind string `json:"kind"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	id, err := h.service.CreateMaterial(c.Context(), actorOf(c), usecase.Material{Name: body.Name, Unit: body.Unit, Kind: body.Kind})
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}

type movementView struct {
	ID           uuid.UUID  `json:"id"`
	Date         string     `json:"date"`
	Kind         string     `json:"kind"`
	Qty          int64      `json:"qty"`
	Value        int64      `json:"value"`
	Packs        *int64     `json:"packs"`
	PackContent  *int64     `json:"pack_content"`
	BalanceQty   int64      `json:"balance_qty"`
	BalanceValue int64      `json:"balance_value"`
	EntryID      *uuid.UUID `json:"entry_id"`
	ProductionID *uuid.UUID `json:"production_id"`
}

func (h *Handler) movements(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	material, rows, err := h.service.MaterialMovements(c.Context(), actorOf(c), id)
	views := make([]movementView, 0, len(rows))
	for _, row := range rows {
		views = append(views, movementView{
			ID: row.ID, Date: row.OccurredOn.Format(dateLayout), Kind: row.Kind, Qty: row.Qty, Value: row.Value, Packs: row.Packs,
			PackContent: row.PackContent, BalanceQty: row.BalanceQty, BalanceValue: row.BalanceValue, EntryID: row.EntryID, ProductionID: row.ProductionID,
		})
	}
	return h.responder.Result(c, h.logger, fiber.Map{"material": materialViewOf(material), "rows": views}, err)
}

type purchaseBody struct {
	Packages int64  `json:"packages"`
	Content  int64  `json:"content"`
	Price    int64  `json:"price"`
	PaidFrom string `json:"paid_from"`
	Date     string `json:"date"`
}

func (h *Handler) purchase(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body purchaseBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	date, err := parseDate(body.Date, "date")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.PurchaseInput{MaterialID: id, Packages: body.Packages, Content: body.Content, Price: body.Price, PaidFrom: body.PaidFrom, At: date}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.Purchase(c.Context(), actorOf(c), input))
}

func (h *Handler) countMaterial(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body struct {
		Counted int64 `json:"counted"`
	}
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.CountMaterial(c.Context(), actorOf(c), id, body.Counted))
}

type productCostView struct {
	ProductID     uuid.UUID `json:"product_id"`
	Name          string    `json:"name"`
	Qty           int64     `json:"qty"`
	Value         int64     `json:"value"`
	HasRecipe     bool      `json:"has_recipe"`
	StandardCost  int64     `json:"standard_cost"`
	StandardCents int64     `json:"standard_cents"`
}

func (h *Handler) products(c fiber.Ctx) error {
	products, err := h.service.Products(c.Context(), actorOf(c))
	views := make([]productCostView, 0, len(products))
	for _, product := range products {
		views = append(views, productCostView{
			ProductID: product.ProductID, Name: product.Name, Qty: product.Stock.Qty, Value: product.Stock.Value,
			HasRecipe: product.HasRecipe, StandardCost: product.StandardCost, StandardCents: product.StandardCents,
		})
	}
	return h.responder.Result(c, h.logger, views, err)
}

type recipeItemView struct {
	MaterialID uuid.UUID `json:"material_id"`
	Name       string    `json:"name"`
	Unit       string    `json:"unit"`
	Qty        int64     `json:"qty"`
	IsPerUnit  bool      `json:"is_per_unit"`
}

type costView struct {
	Yield            int64            `json:"yield"`
	Conversion       int64            `json:"conversion_cost"`
	Items            []recipeItemView `json:"items"`
	StandardCost     int64            `json:"standard_cost"`
	StandardCents    int64            `json:"standard_cents"`
	SuggestedDeposit int64            `json:"suggested_deposit"`
	SuggestedRetail  int64            `json:"suggested_retail"`
	TargetBPS        int              `json:"target_bps"`
	CommissionBPS    int              `json:"commission_bps"`
}

func (h *Handler) productCost(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	cost, err := h.service.ProductCost(c.Context(), actorOf(c), id, queryInt(c, "commission_bps"))
	view := costView{
		Items: []recipeItemView{}, StandardCost: cost.StandardCost, StandardCents: cost.StandardCents, SuggestedDeposit: cost.SuggestedDeposit,
		SuggestedRetail: cost.SuggestedRetail, TargetBPS: cost.TargetBPS, CommissionBPS: cost.CommissionBPS,
	}
	if cost.Recipe != nil {
		view.Yield, view.Conversion = cost.Recipe.Yield, cost.Recipe.Conversion
		for _, item := range cost.Recipe.Items {
			view.Items = append(view.Items, recipeItemView{MaterialID: item.Material.ID, Name: item.Material.Name, Unit: item.Material.Unit, Qty: item.Qty, IsPerUnit: item.IsPerUnit})
		}
	}
	return h.responder.Result(c, h.logger, view, err)
}

type recipeBody struct {
	Yield      int64 `json:"yield"`
	Conversion int64 `json:"conversion_cost"`
	Items      []struct {
		MaterialID uuid.UUID `json:"material_id"`
		Qty        int64     `json:"qty"`
		IsPerUnit  bool      `json:"is_per_unit"`
	} `json:"items"`
}

func (h *Handler) saveRecipe(c fiber.Ctx) error {
	id, err := idOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	var body recipeBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.RecipeInput{ProductID: id, Yield: body.Yield, Conversion: body.Conversion, Items: make([]usecase.RecipeItemInput, 0, len(body.Items))}
	for _, item := range body.Items {
		input.Items = append(input.Items, usecase.RecipeItemInput(item))
	}
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, h.service.SaveRecipe(c.Context(), actorOf(c), input))
}

type productionBody struct {
	ProductID   uuid.UUID `json:"product_id"`
	Batches     int64     `json:"batches"`
	ActualYield int64     `json:"actual_yield"`
	Conversion  int64     `json:"conversion_cost"`
	PaidFrom    string    `json:"paid_from"`
	Date        string    `json:"date"`
}

func (h *Handler) produce(c fiber.Ctx) error {
	var body productionBody
	if err := httpx.DecodeStrict(c, &body); err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	date, err := parseDate(body.Date, "date")
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	input := usecase.ProductionInput{ProductID: body.ProductID, Batches: body.Batches, ActualYield: body.ActualYield, Conversion: body.Conversion, PaidFrom: body.PaidFrom, ProducedOn: date}
	id, err := h.service.Produce(c.Context(), actorOf(c), input)
	return h.responder.Result(c, h.logger, fiber.Map{"id": id}, err)
}
