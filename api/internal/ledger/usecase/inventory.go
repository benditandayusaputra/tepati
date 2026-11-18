package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	MaterialRaw       = "RAW"
	MaterialPackaging = "PACKAGING"
	PaidFromCash      = "CASH"
	PaidFromBank      = "BANK"
	PaidFromPayable   = "PAYABLE"
	PaidFromOther     = "OTHER_PAYABLE"
	sourcePurchase    = "MATERIAL_PURCHASE"
	sourceOpname      = "MATERIAL_COUNT"
)

var paidFromAccounts = map[string]string{
	PaidFromCash: domain.Cash, PaidFromBank: domain.Bank, PaidFromPayable: domain.AccountsPayable, PaidFromOther: domain.OtherPayable,
}

type InventoryRepository interface {
	CreateMaterial(ctx context.Context, material Material, at time.Time) error
	Materials(ctx context.Context, orgID uuid.UUID) ([]Material, error)
	LockMaterial(ctx context.Context, orgID, materialID uuid.UUID) (Material, error)
	SaveMaterialStock(ctx context.Context, materialID uuid.UUID, stock domain.Stock) error
	SaveRecipe(ctx context.Context, orgID uuid.UUID, recipe RecipeInput, at time.Time) error
	Recipe(ctx context.Context, orgID, productID uuid.UUID) (RecipeRecord, bool, error)
	ProductOwner(ctx context.Context, productID uuid.UUID) (uuid.UUID, string, error)
	InsertProduction(ctx context.Context, production ProductionRecord) error
	ProductCosts(ctx context.Context, orgID uuid.UUID) ([]ProductCost, error)
	NegativeProducts(ctx context.Context, orgID uuid.UUID) ([]string, error)
}

type Material struct {
	ID    uuid.UUID
	OrgID uuid.UUID
	Name  string
	Unit  string
	Kind  string
	Stock domain.Stock
}

type PurchaseInput struct {
	MaterialID uuid.UUID
	Packages   int64
	Content    int64
	Price      int64
	PaidFrom   string
	At         time.Time
}

func (s *Service) CreateMaterial(ctx context.Context, actor Actor, material Material) (uuid.UUID, error) {
	material.ID = s.IDs.NewID()
	return material.ID, s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownBook(ctx, repo, actor)
		if err != nil {
			return err
		}
		material.OrgID = book.OrgID
		return repo.CreateMaterial(ctx, material, s.Clock.Now())
	})
}

func (s *Service) Materials(ctx context.Context, actor Actor) ([]Material, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return nil, err
	}
	return repo.Materials(ctx, book.OrgID)
}

func (s *Service) Purchase(ctx context.Context, actor Actor, input PurchaseInput) error {
	qty := input.Packages * input.Content
	creditAccount, isKnown := paidFromAccounts[input.PaidFrom]
	if qty <= 0 || !kernel.IsPrice(input.Price) || input.Price == 0 || !isKnown {
		return kernel.Invalid("qty", "PURCHASE_INVALID")
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, material, err := s.ownMaterial(ctx, repo, actor, input.MaterialID)
		if err != nil {
			return err
		}
		if err := repo.SaveMaterialStock(ctx, material.ID, material.Stock.Put(qty, input.Price)); err != nil {
			return err
		}
		movement := MovementRecord{
			ID: s.IDs.NewID(), OrgID: book.OrgID, MaterialID: material.ID, Kind: MovementPurchase, Qty: qty, Value: input.Price,
			Packs: &input.Packages, PackContent: &input.Content,
		}
		journal := domain.NewBuilder().Move(materialAccount(material), creditAccount, input.Price, "")
		entry := ownEntry{
			at: input.At, sourceType: sourcePurchase, sourceID: movement.ID, description: "Beli " + material.Name,
			journal: journal, movements: []MovementRecord{movement},
		}
		_, err = s.postOwn(ctx, repo, book, actor, entry)
		return err
	})
}

func (s *Service) ownMaterial(ctx context.Context, repo Repository, actor Actor, materialID uuid.UUID) (Book, Material, error) {
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return Book{}, Material{}, err
	}
	material, err := repo.LockMaterial(ctx, book.OrgID, materialID)
	return book, material, err
}

func materialAccount(material Material) string {
	if material.Kind == MaterialPackaging {
		return domain.Packaging
	}
	return domain.RawMaterials
}

type ownEntry struct {
	at          time.Time
	sourceType  string
	sourceID    uuid.UUID
	description string
	journal     *domain.Builder
	movements   []MovementRecord
}

func (s *Service) postOwn(ctx context.Context, repo Repository, book Book, actor Actor, entry ownEntry) (uuid.UUID, error) {
	at := entry.at
	if at.IsZero() {
		at = s.Clock.Now()
	}
	sourceID := entry.sourceID
	if sourceID == uuid.Nil {
		sourceID = s.IDs.NewID()
	}
	entryID, err := s.post(ctx, repo, book, draft{
		orgID: book.OrgID, at: at, kind: domain.KindAuto, sourceType: entry.sourceType, sourceID: sourceID,
		confirmation: domain.SelfRecorded, description: entry.description, createdBy: &actor.UserID, lines: entry.journal.Lines(),
	})
	if err != nil {
		return uuid.Nil, err
	}
	return entryID, s.insertMovements(ctx, repo, localDate(at, book.Zone), entryID, entry.movements)
}

func (s *Service) insertMovements(ctx context.Context, repo Repository, on time.Time, entryID uuid.UUID, movements []MovementRecord) error {
	for _, movement := range movements {
		if entryID != uuid.Nil {
			movement.EntryID = &entryID
		}
		movement.OccurredOn, movement.CreatedAt = on, s.Clock.Now()
		if err := repo.InsertMovement(ctx, movement); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) CountMaterial(ctx context.Context, actor Actor, materialID uuid.UUID, counted int64) error {
	if counted < 0 {
		return kernel.Invalid("counted", "QTY_INVALID")
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, material, err := s.ownMaterial(ctx, repo, actor, materialID)
		if err != nil {
			return err
		}
		stock, journal := opname(material, counted)
		if err := repo.SaveMaterialStock(ctx, material.ID, stock); err != nil {
			return err
		}
		movement := MovementRecord{
			ID: s.IDs.NewID(), OrgID: book.OrgID, MaterialID: material.ID, Kind: MovementStocktake,
			Qty: stock.Qty - material.Stock.Qty, Value: stock.Value - material.Stock.Value,
		}
		entry := ownEntry{sourceType: sourceOpname, sourceID: movement.ID, description: "Opname " + material.Name, journal: journal, movements: []MovementRecord{movement}}
		_, err = s.postOwn(ctx, repo, book, actor, entry)
		return err
	})
}

func opname(material Material, counted int64) (domain.Stock, *domain.Builder) {
	journal := domain.NewBuilder()
	difference := counted - material.Stock.Qty
	if difference < 0 {
		stock, value := material.Stock.Take(-difference)
		return stock, journal.Move(domain.ShrinkageExpense, materialAccount(material), value, "")
	}
	value := int64(0)
	if material.Stock.Qty > 0 {
		value = kernel.RoundHalfUp(material.Stock.Value*difference, material.Stock.Qty)
	}
	return material.Stock.Put(difference, value), journal.Move(materialAccount(material), domain.ShrinkageExpense, value, "")
}
