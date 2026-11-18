package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const sourceProduction = "PRODUCTION"

type RecipeInput struct {
	ProductID  uuid.UUID
	Yield      int64
	Conversion int64
	Items      []RecipeItemInput
}

type RecipeItemInput struct {
	MaterialID uuid.UUID
	Qty        int64
	IsPerUnit  bool
}

type RecipeRecord struct {
	ProductID  uuid.UUID
	Yield      int64
	Conversion int64
	Items      []RecipeItem
}

type RecipeItem struct {
	Material  Material
	Qty       int64
	IsPerUnit bool
}

func (r RecipeRecord) Domain() domain.Recipe {
	recipe := domain.Recipe{Yield: r.Yield, Conversion: r.Conversion, Ingredients: make([]domain.Ingredient, 0, len(r.Items))}
	for _, item := range r.Items {
		recipe.Ingredients = append(recipe.Ingredients, domain.Ingredient{
			Key: item.Material.ID.String(), Name: item.Material.Name, Qty: item.Qty, Stock: item.Material.Stock,
			IsPackage: item.Material.Kind == MaterialPackaging, IsPerUnit: item.IsPerUnit,
		})
	}
	return recipe
}

func (s *Service) SaveRecipe(ctx context.Context, actor Actor, input RecipeInput) error {
	if input.Yield <= 0 || input.Conversion < 0 || len(input.Items) == 0 {
		return kernel.Invalid("yield", "RECIPE_INVALID")
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownProduct(ctx, repo, actor, input.ProductID)
		if err != nil {
			return err
		}
		return repo.SaveRecipe(ctx, book.OrgID, input, s.Clock.Now())
	})
}

func (s *Service) ownProduct(ctx context.Context, repo Repository, actor Actor, productID uuid.UUID) (Book, error) {
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return Book{}, err
	}
	owner, _, err := repo.ProductOwner(ctx, productID)
	if err != nil {
		return Book{}, err
	}
	if owner != book.OrgID {
		return Book{}, kernel.ErrNotFound
	}
	return book, nil
}

type ProductionInput struct {
	ProductID   uuid.UUID
	Batches     int64
	ActualYield int64
	Conversion  int64
	PaidFrom    string
	ProducedOn  time.Time
}

type ProductionRecord struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	ProductID   uuid.UUID
	Batches     int64
	ActualYield int64
	Conversion  int64
	Total       int64
	ProducedOn  time.Time
	CreatedBy   uuid.UUID
	CreatedAt   time.Time
}

func (s *Service) Produce(ctx context.Context, actor Actor, input ProductionInput) (uuid.UUID, error) {
	creditAccount, isKnown := paidFromAccounts[input.PaidFrom]
	if !isKnown || input.Conversion < 0 {
		return uuid.Nil, kernel.Invalid("paid_from", "PAID_FROM_INVALID")
	}
	productionID := s.IDs.NewID()
	return productionID, s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownProduct(ctx, repo, actor, input.ProductID)
		if err != nil {
			return err
		}
		recipe, found, err := repo.Recipe(ctx, book.OrgID, input.ProductID)
		if err != nil || !found {
			return firstError(err, kernel.Invalid("product_id", "RECIPE_REQUIRED"))
		}
		return s.produce(ctx, repo, production{book: book, actor: actor, input: input, recipe: recipe, id: productionID, credit: creditAccount})
	})
}

type production struct {
	book   Book
	actor  Actor
	input  ProductionInput
	recipe RecipeRecord
	id     uuid.UUID
	credit string
}

func (s *Service) produce(ctx context.Context, repo Repository, run production) error {
	input := run.input
	result, err := domain.Produce(domain.ProductionInput{Recipe: run.recipe.Domain(), Batches: input.Batches, ActualYield: input.ActualYield, Conversion: input.Conversion})
	if err != nil {
		return err
	}
	movements, journal, err := s.consume(ctx, repo, run.book, result)
	if err != nil {
		return err
	}
	journal.Move(domain.FinishedGoods, run.credit, input.Conversion, "")
	if err := s.addFinished(ctx, repo, run.book, input, result.Total, journal); err != nil {
		return err
	}
	record := ProductionRecord{
		ID: run.id, OrgID: run.book.OrgID, ProductID: input.ProductID, Batches: input.Batches, ActualYield: input.ActualYield,
		Conversion: input.Conversion, Total: result.Total, ProducedOn: input.ProducedOn, CreatedBy: run.actor.UserID, CreatedAt: s.Clock.Now(),
	}
	if err := repo.InsertProduction(ctx, record); err != nil {
		return err
	}
	for index := range movements {
		movements[index].ProductionID = &run.id
	}
	entry := ownEntry{at: input.ProducedOn, sourceType: sourceProduction, sourceID: run.id, description: "Produksi", journal: journal, movements: movements}
	_, err = s.postOwn(ctx, repo, run.book, run.actor, entry)
	return err
}

func (s *Service) consume(ctx context.Context, repo Repository, book Book, result domain.ProductionResult) ([]MovementRecord, *domain.Builder, error) {
	journal := domain.NewBuilder()
	movements := make([]MovementRecord, 0, len(result.Consumed))
	for _, consumed := range result.Consumed {
		material, err := repo.LockMaterial(ctx, book.OrgID, uuid.MustParse(consumed.Key))
		if err != nil {
			return nil, nil, err
		}
		remaining, value := material.Stock.Take(consumed.Qty)
		if err := repo.SaveMaterialStock(ctx, material.ID, remaining); err != nil {
			return nil, nil, err
		}
		journal.Move(domain.FinishedGoods, materialAccount(material), value, "")
		movements = append(movements, MovementRecord{
			ID: s.IDs.NewID(), OrgID: book.OrgID, MaterialID: material.ID, Kind: MovementProductionUse, Qty: -consumed.Qty, Value: -value,
		})
	}
	return movements, journal, nil
}

func (s *Service) addFinished(ctx context.Context, repo Repository, book Book, input ProductionInput, total int64, journal *domain.Builder) error {
	stock, err := repo.LockProductStock(ctx, input.ProductID)
	if err != nil {
		return err
	}
	stock, adjustment := stock.Produce(input.ActualYield, total)
	journal.Move(domain.COGS, domain.FinishedGoods, adjustment, "")
	return repo.SaveProductStock(ctx, book.OrgID, input.ProductID, stock)
}

func (s *Service) standardUnitCost(ctx context.Context, repo Repository, orgID, productID uuid.UUID) (int64, error) {
	recipe, found, err := repo.Recipe(ctx, orgID, productID)
	if err != nil || !found {
		return 0, err
	}
	return recipe.Domain().StandardUnitCost(), nil
}

type ProductCost struct {
	ProductID     uuid.UUID
	Name          string
	Stock         domain.Stock
	LastUnitCost  int64
	HasRecipe     bool
	StandardCost  int64
	StandardCents int64
}

type CostView struct {
	Recipe           *RecipeRecord
	StandardCost     int64
	StandardCents    int64
	SuggestedDeposit int64
	SuggestedRetail  int64
	TargetBPS        int
	CommissionBPS    int
}

func (s *Service) ProductCost(ctx context.Context, actor Actor, productID uuid.UUID, commissionBPS int) (CostView, error) {
	repo := s.Store.Reader()
	book, err := s.ownProduct(ctx, repo, actor, productID)
	if err != nil {
		return CostView{}, err
	}
	view := CostView{TargetBPS: book.TargetBPS, CommissionBPS: commissionBPS}
	recipe, found, err := repo.Recipe(ctx, book.OrgID, productID)
	if err != nil || !found {
		return view, err
	}
	view.Recipe = &recipe
	view.StandardCost, view.StandardCents = recipe.Domain().StandardUnitCost(), recipe.Domain().StandardUnitCostCents()
	view.SuggestedDeposit, _ = domain.SuggestedPrice(view.StandardCost, 0, book.TargetBPS)
	view.SuggestedRetail, _ = domain.SuggestedPrice(view.StandardCost, commissionBPS, book.TargetBPS)
	return view, nil
}

func (s *Service) Products(ctx context.Context, actor Actor) ([]ProductCost, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return nil, err
	}
	return repo.ProductCosts(ctx, book.OrgID)
}
