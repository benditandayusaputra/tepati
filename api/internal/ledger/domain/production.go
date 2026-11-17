package domain

import (
	"strconv"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const centsPerRupiah = 100

var (
	ErrYieldZero            = kernel.Rule("YIELD_ZERO")
	ErrMaterialInsufficient = kernel.Rule("MATERIAL_INSUFFICIENT")
)

type Ingredient struct {
	Key        string
	Name       string
	Qty        int64
	Stock      Stock
	IsPackage  bool
	IsPerUnit  bool
	AccountRaw string
}

type Recipe struct {
	Yield       int64
	Ingredients []Ingredient
	Conversion  int64
}

func (r Recipe) BatchCost() int64 {
	total := r.Conversion
	for _, ingredient := range r.Ingredients {
		total += ingredient.Stock.unitValue(r.quantityPerBatch(ingredient))
	}
	return total
}

func (r Recipe) quantityPerBatch(ingredient Ingredient) int64 {
	if ingredient.IsPerUnit {
		return ingredient.Qty * r.Yield
	}
	return ingredient.Qty
}

func (s Stock) unitValue(n int64) int64 {
	if s.Qty <= 0 {
		return 0
	}
	return kernel.RoundHalfUp(s.Value*n, s.Qty)
}

func (r Recipe) StandardUnitCost() int64 {
	return kernel.RoundHalfUp(r.BatchCost(), r.Yield)
}

func (r Recipe) StandardUnitCostCents() int64 {
	return kernel.RoundHalfUp(r.BatchCost()*centsPerRupiah, r.Yield)
}

type ProductionInput struct {
	Recipe      Recipe
	Batches     int64
	ActualYield int64
	Conversion  int64
}

type Consumption struct {
	Key       string
	Qty       int64
	Value     int64
	IsPackage bool
}

type ProductionResult struct {
	Consumed []Consumption
	Total    int64
}

func Produce(input ProductionInput) (ProductionResult, error) {
	if input.ActualYield <= 0 || input.Batches <= 0 {
		return ProductionResult{}, ErrYieldZero
	}
	result := ProductionResult{Consumed: []Consumption{}, Total: input.Conversion}
	for _, ingredient := range input.Recipe.Ingredients {
		need := ingredient.Qty * input.Batches
		if ingredient.IsPerUnit {
			need = ingredient.Qty * input.ActualYield
		}
		if need > ingredient.Stock.Qty {
			return ProductionResult{}, ErrMaterialInsufficient.With("bahan", ingredient.Name).With("n", strconv.FormatInt(ingredient.Stock.Qty, 10))
		}
		value := ingredient.Stock.OutValue(need)
		result.Consumed = append(result.Consumed, Consumption{Key: ingredient.Key, Qty: need, Value: value, IsPackage: ingredient.IsPackage})
		result.Total += value
	}
	return result, nil
}
