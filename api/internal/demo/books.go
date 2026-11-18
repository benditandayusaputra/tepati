package demo

import (
	"fmt"

	ledgerdomain "github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

const (
	capitalization   = 500_000
	batchYield       = 40
	conversionCost   = 4000
	ovenCost         = 6_000_000
	ovenLifeMonths   = 48
	motorCost        = 18_000_000
	motorLifeMonths  = 96
	fridgeCost       = 4_500_000
	fridgeLifeMonths = 60
	equipmentCode    = "1503"
	vehicleCode      = "1504"
	shopFittingCode  = "1505"
	stockBatches     = 32
	paidFromCash     = "CASH"
	bakerCapital     = 35_000_000
	storeCapital     = 8_000_000
	jastipCapital    = 1_000_000
)

type bookSpec struct {
	owner    member
	capital  int64
	taxpayer string
}

type fixedAsset struct {
	owner member
	name  string
	asset ledgerdomain.Asset
}

type ingredient struct {
	name     string
	unit     string
	kind     string
	content  int64
	price    int64
	perBatch int64
	perUnit  bool
}

var breadRecipe = []ingredient{
	{"Tepung terigu", "GRAM", "RAW", 25000, 312500, 1000, false},
	{"Gula pasir", "GRAM", "RAW", 1000, 18000, 150, false},
	{"Margarin", "GRAM", "RAW", 1000, 40000, 100, false},
	{"Telur", "PIECE", "RAW", 16, 30400, 2, false},
	{"Ragi instan", "GRAM", "RAW", 500, 45000, 11, false},
	{"Susu bubuk", "GRAM", "RAW", 1000, 120000, 30, false},
	{"Garam", "GRAM", "RAW", 1000, 10000, 5, false},
	{"Selai", "GRAM", "RAW", 1000, 35000, 400, false},
	{"Kemasan plastik", "SHEET", "PACKAGING", 100, 15000, 1, true},
}

func (s *seeder) openBooks() error {
	books := []bookSpec{
		{s.cast.consignor, bakerCapital, ledgerdomain.TaxpayerSoleCompany},
		{s.cast.store, storeCapital, ledgerdomain.TaxpayerIndividual},
		{s.cast.jastiper, jastipCapital, ledgerdomain.TaxpayerIndividual},
	}
	for _, book := range books {
		if err := s.openBook(book); err != nil {
			return err
		}
	}
	items, err := s.stockIngredients()
	if err != nil {
		return err
	}
	baker := s.ledgerActor(s.cast.consignor)
	recipe := ledgerusecase.RecipeInput{ProductID: s.goods.bread, Yield: batchYield, Conversion: conversionCost, Items: items}
	if err := s.Services.Ledger.SaveRecipe(s.ctx, baker, recipe); err != nil {
		return fmt.Errorf("save recipe: %w", err)
	}
	return s.buyAssets()
}

func (s *seeder) openBook(spec bookSpec) error {
	actor := s.ledgerActor(spec.owner)
	err := s.Services.Ledger.Enable(s.ctx, actor, ledgerusecase.EnableInput{
		StartedOn: s.dateOf(s.Clock.Now()), TaxpayerForm: spec.taxpayer, Method: ledgerdomain.MethodStraightLine, Capitalization: capitalization,
	})
	if err != nil {
		return fmt.Errorf("enable book: %w", err)
	}
	if _, err := s.Services.Ledger.PostOpening(s.ctx, actor, map[string]int64{ledgerdomain.Cash: spec.capital}); err != nil {
		return fmt.Errorf("opening capital: %w", err)
	}
	return nil
}

func (s *seeder) buyAssets() error {
	acquired := s.dateOf(s.Clock.Now())
	assets := []fixedAsset{
		{s.cast.consignor, "Oven", ledgerdomain.Asset{Account: equipmentCode, Cost: ovenCost, UsefulMonths: ovenLifeMonths, Method: ledgerdomain.MethodStraightLine, AcquiredOn: acquired}},
		{s.cast.consignor, "Motor antar", ledgerdomain.Asset{Account: vehicleCode, Cost: motorCost, UsefulMonths: motorLifeMonths, Method: ledgerdomain.MethodDeclining, AcquiredOn: acquired}},
		{s.cast.store, "Lemari pendingin", ledgerdomain.Asset{Account: shopFittingCode, Cost: fridgeCost, UsefulMonths: fridgeLifeMonths, Method: ledgerdomain.MethodStraightLine, AcquiredOn: acquired}},
	}
	for _, item := range assets {
		input := ledgerusecase.AssetInput{Name: item.name, PaidFrom: paidFromCash, Asset: item.asset}
		if _, err := s.Services.Ledger.AddAsset(s.ctx, s.ledgerActor(item.owner), input); err != nil {
			return fmt.Errorf("add asset %s: %w", item.name, err)
		}
	}
	return nil
}

func (s *seeder) stockIngredients() ([]ledgerusecase.RecipeItemInput, error) {
	baker := s.ledgerActor(s.cast.consignor)
	items := make([]ledgerusecase.RecipeItemInput, 0, len(breadRecipe))
	for _, spec := range breadRecipe {
		id, err := s.Services.Ledger.CreateMaterial(s.ctx, baker, ledgerusecase.Material{Name: spec.name, Unit: spec.unit, Kind: spec.kind})
		if err != nil {
			return nil, fmt.Errorf("material %s: %w", spec.name, err)
		}
		packages := (stockBatches*spec.perBatch*perUnitFactor(spec) + spec.content - 1) / spec.content
		err = s.Services.Ledger.Purchase(s.ctx, baker, ledgerusecase.PurchaseInput{
			MaterialID: id, Packages: packages, Content: spec.content, Price: spec.price * packages, PaidFrom: paidFromCash, At: s.Clock.Now(),
		})
		if err != nil {
			return nil, fmt.Errorf("purchase %s: %w", spec.name, err)
		}
		items = append(items, ledgerusecase.RecipeItemInput{MaterialID: id, Qty: spec.perBatch, IsPerUnit: spec.perUnit})
	}
	return items, nil
}

func perUnitFactor(spec ingredient) int64 {
	if spec.perUnit {
		return batchYield
	}
	return 1
}

func (s *seeder) bake() error {
	_, err := s.Services.Ledger.Produce(s.ctx, s.ledgerActor(s.cast.consignor), ledgerusecase.ProductionInput{
		ProductID: s.goods.bread, Batches: 1, ActualYield: batchYield, Conversion: conversionCost, PaidFrom: paidFromCash, ProducedOn: s.Clock.Now(),
	})
	if err != nil {
		return fmt.Errorf("bake bread: %w", err)
	}
	return nil
}

func (s *seeder) ledgerActor(owner member) ledgerusecase.Actor {
	return ledgerusecase.Actor{UserID: owner.userID}
}
