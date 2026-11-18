package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	MovementOpening       = "OPENING"
	MovementPurchase      = "PURCHASE"
	MovementProductionUse = "PRODUCTION_USE"
	MovementStocktake     = "STOCKTAKE"
)

type MovementRepository interface {
	Material(ctx context.Context, orgID, materialID uuid.UUID) (Material, error)
	InsertMovement(ctx context.Context, movement MovementRecord) error
	Movements(ctx context.Context, orgID, materialID uuid.UUID) ([]MovementRecord, error)
}

type MovementRecord struct {
	ID, OrgID, MaterialID uuid.UUID
	Kind                  string
	Qty, Value            int64
	Packs, PackContent    *int64
	ProductionID, EntryID *uuid.UUID
	OccurredOn, CreatedAt time.Time
}

type MovementRow struct {
	MovementRecord
	BalanceQty, BalanceValue int64
}

func (s *Service) MaterialMovements(ctx context.Context, actor Actor, materialID uuid.UUID) (Material, []MovementRow, error) {
	rows := []MovementRow{}
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return Material{}, rows, err
	}
	material, err := repo.Material(ctx, book.OrgID, materialID)
	if err != nil {
		return Material{}, rows, err
	}
	movements, err := repo.Movements(ctx, book.OrgID, materialID)
	var qty, value int64
	for _, movement := range movements {
		qty, value = qty+movement.Qty, value+movement.Value
		rows = append(rows, MovementRow{MovementRecord: movement, BalanceQty: qty, BalanceValue: value})
	}
	return material, rows, err
}
