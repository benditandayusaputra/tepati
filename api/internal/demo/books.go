package demo

import (
	"fmt"

	ledgerdomain "github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

const (
	capitalization = 500_000
	batchYield     = 40
	conversionCost = 4000
	ovenCost       = 6_000_000
	ovenLifeMonths = 48
	equipmentCode  = "1503"
	stockBatches   = 32
	paidFromCash   = "CASH"
	bakerCapital   = 15_000_000
	storeCapital   = 2_000_000
	jastipCapital  = 1_000_000
	taxpayerPerson = "INDIVIDUAL"
)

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
	capitals := map[member]int64{s.cast.consignor: bakerCapital, s.cast.store: storeCapital, s.cast.jastiper: jastipCapital}
	for owner, capital := range capitals {
		if err := s.openBook(owner, capital); err != nil {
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
	_, err = s.Services.Ledger.AddAsset(s.ctx, baker, ledgerusecase.AssetInput{Name: "Oven", PaidFrom: paidFromCash, Asset: ledgerdomain.Asset{
		Account: equipmentCode, Cost: ovenCost, UsefulMonths: ovenLifeMonths, Method: ledgerdomain.MethodStraightLine, AcquiredOn: s.Clock.Now(),
	}})
	if err != nil {
		return fmt.Errorf("add oven: %w", err)
	}
	return nil
}

func (s *seeder) openBook(owner member, capital int64) error {
	actor := s.ledgerActor(owner)
	err := s.Services.Ledger.Enable(s.ctx, actor, ledgerusecase.EnableInput{
		StartedOn: s.Clock.Now(), TaxpayerForm: taxpayerPerson, Method: ledgerdomain.MethodStraightLine, Capitalization: capitalization,
	})
	if err != nil {
		return fmt.Errorf("enable book: %w", err)
	}
	if _, err := s.Services.Ledger.PostOpening(s.ctx, actor, map[string]int64{ledgerdomain.Cash: capital}); err != nil {
		return fmt.Errorf("opening capital: %w", err)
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
