package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) CreateMaterial(ctx context.Context, material usecase.Material, at time.Time) error {
	err := r.queries.InsertMaterial(ctx, ledgerdb.InsertMaterialParams{
		ID: material.ID, OrganizationID: material.OrgID, Name: material.Name, Unit: material.Unit, Kind: material.Kind, CreatedAt: at,
	})
	if database.IsUniqueViolation(err, "materials_name_key") {
		return kernel.Invalid("name", "MATERIAL_EXISTS")
	}
	if database.IsCheckViolation(err) {
		return kernel.Invalid("name", "MATERIAL_INVALID")
	}
	return wrap(err, "insert material")
}

func (r repository) Materials(ctx context.Context, orgID uuid.UUID) ([]usecase.Material, error) {
	rows, err := r.queries.ListMaterials(ctx, orgID)
	materials := make([]usecase.Material, 0, len(rows))
	for _, row := range rows {
		materials = append(materials, usecase.Material{ID: row.ID, OrgID: orgID, Name: row.Name, Unit: row.Unit, Kind: row.Kind, Stock: domain.Stock{Qty: row.Qty, Value: row.Value}})
	}
	return materials, wrap(err, "list materials")
}

func (r repository) LockMaterial(ctx context.Context, orgID, materialID uuid.UUID) (usecase.Material, error) {
	row, err := r.queries.LockMaterial(ctx, ledgerdb.LockMaterialParams{ID: materialID, OrganizationID: orgID})
	if err != nil {
		return usecase.Material{}, notFoundOr(err, "lock material")
	}
	return usecase.Material{ID: row.ID, OrgID: orgID, Name: row.Name, Unit: row.Unit, Kind: row.Kind, Stock: domain.Stock{Qty: row.Qty, Value: row.Value}}, nil
}

func (r repository) SaveMaterialStock(ctx context.Context, materialID uuid.UUID, stock domain.Stock) error {
	return wrap(r.queries.UpdateMaterialStock(ctx, ledgerdb.UpdateMaterialStockParams{ID: materialID, Qty: stock.Qty, Value: stock.Value}), "update material")
}

func (r repository) SaveRecipe(ctx context.Context, orgID uuid.UUID, recipe usecase.RecipeInput, at time.Time) error {
	yield, err := database.Int32(int(recipe.Yield))
	if err != nil {
		return err
	}
	err = r.queries.UpsertRecipe(ctx, ledgerdb.UpsertRecipeParams{ProductID: recipe.ProductID, OrganizationID: orgID, Yield: yield, ConversionCost: recipe.Conversion, UpdatedAt: at})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("yield", "RECIPE_INVALID")
	}
	if err != nil {
		return wrap(err, "save recipe")
	}
	if err := r.queries.DeleteRecipeItems(ctx, recipe.ProductID); err != nil {
		return wrap(err, "clear recipe items")
	}
	for _, item := range recipe.Items {
		if _, err := r.LockMaterial(ctx, orgID, item.MaterialID); err != nil {
			return err
		}
		err := r.queries.InsertRecipeItem(ctx, ledgerdb.InsertRecipeItemParams{ProductID: recipe.ProductID, MaterialID: item.MaterialID, Qty: item.Qty, IsPerUnit: item.IsPerUnit})
		if database.IsCheckViolation(err) || database.IsUniqueViolation(err, "recipe_items_pkey") {
			return kernel.Invalid("items", "RECIPE_INVALID")
		}
		if err != nil {
			return wrap(err, "insert recipe item")
		}
	}
	return nil
}

func (r repository) Recipe(ctx context.Context, orgID, productID uuid.UUID) (usecase.RecipeRecord, bool, error) {
	row, err := r.queries.GetRecipe(ctx, ledgerdb.GetRecipeParams{ProductID: productID, OrganizationID: orgID})
	if database.IsNoRows(err) {
		return usecase.RecipeRecord{}, false, nil
	}
	if err != nil {
		return usecase.RecipeRecord{}, false, wrap(err, "get recipe")
	}
	items, err := r.queries.RecipeItems(ctx, productID)
	if err != nil {
		return usecase.RecipeRecord{}, false, wrap(err, "list recipe items")
	}
	recipe := usecase.RecipeRecord{ProductID: productID, Yield: int64(row.Yield), Conversion: row.ConversionCost, Items: make([]usecase.RecipeItem, 0, len(items))}
	for _, item := range items {
		material := usecase.Material{ID: item.MaterialID, OrgID: orgID, Name: item.Name, Unit: item.Unit, Kind: item.Kind, Stock: domain.Stock{Qty: item.StockQty, Value: item.StockValue}}
		recipe.Items = append(recipe.Items, usecase.RecipeItem{Material: material, Qty: item.Qty, IsPerUnit: item.IsPerUnit})
	}
	return recipe, true, nil
}

func (r repository) ProductOwner(ctx context.Context, productID uuid.UUID) (uuid.UUID, string, error) {
	row, err := r.queries.ProductOwner(ctx, productID)
	if err != nil {
		return uuid.Nil, "", notFoundOr(err, "get product owner")
	}
	return row.ConsignorOrgID, row.Name, nil
}

func (r repository) InsertProduction(ctx context.Context, production usecase.ProductionRecord) error {
	batches, err := database.Int32(int(production.Batches))
	if err != nil {
		return err
	}
	yield, err := database.Int32(int(production.ActualYield))
	if err != nil {
		return err
	}
	return wrap(r.queries.InsertProduction(ctx, ledgerdb.InsertProductionParams{
		ID: production.ID, OrganizationID: production.OrgID, ProductID: production.ProductID, Batches: batches, ActualYield: yield,
		ConversionCost: production.Conversion, TotalCost: production.Total, ProducedOn: production.ProducedOn,
		CreatedBy: production.CreatedBy, CreatedAt: production.CreatedAt,
	}), "insert production")
}

func (r repository) ProductCosts(ctx context.Context, orgID uuid.UUID) ([]usecase.ProductCost, error) {
	rows, err := r.queries.ProductCosts(ctx, orgID)
	costs := make([]usecase.ProductCost, 0, len(rows))
	for _, row := range rows {
		cost := usecase.ProductCost{ProductID: row.ID, Name: row.Name, Stock: domain.Stock{Qty: row.Qty, Value: row.Value}, LastUnitCost: row.LastUnitCost, HasRecipe: row.HasRecipe}
		if row.HasRecipe {
			recipe, _, recipeErr := r.Recipe(ctx, orgID, row.ID)
			if recipeErr != nil {
				return nil, recipeErr
			}
			cost.StandardCost, cost.StandardCents = recipe.Domain().StandardUnitCost(), recipe.Domain().StandardUnitCostCents()
		}
		costs = append(costs, cost)
	}
	return costs, wrap(err, "list product costs")
}

func (r repository) NegativeProducts(ctx context.Context, orgID uuid.UUID) ([]string, error) {
	rows, err := r.queries.NegativeProducts(ctx, orgID)
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}
	return names, wrap(err, "list negative products")
}
