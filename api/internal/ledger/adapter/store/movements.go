package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func (r repository) Material(ctx context.Context, orgID, materialID uuid.UUID) (usecase.Material, error) {
	row, err := r.queries.GetMaterial(ctx, ledgerdb.GetMaterialParams{ID: materialID, OrganizationID: orgID})
	if err != nil {
		return usecase.Material{}, notFoundOr(err, "get material")
	}
	return usecase.Material{ID: row.ID, OrgID: orgID, Name: row.Name, Unit: row.Unit, Kind: row.Kind, Stock: domain.Stock{Qty: row.Qty, Value: row.Value}}, nil
}

func (r repository) InsertMovement(ctx context.Context, movement usecase.MovementRecord) error {
	return wrap(r.queries.InsertMovement(ctx, ledgerdb.InsertMovementParams{
		ID: movement.ID, OrganizationID: movement.OrgID, MaterialID: movement.MaterialID, Kind: movement.Kind, Qty: movement.Qty,
		Value: movement.Value, Packs: movement.Packs, PackContent: movement.PackContent, ProductionID: movement.ProductionID,
		EntryID: movement.EntryID, OccurredOn: movement.OccurredOn, CreatedAt: movement.CreatedAt,
	}), "insert material movement")
}

func (r repository) Movements(ctx context.Context, orgID, materialID uuid.UUID) ([]usecase.MovementRecord, error) {
	rows, err := r.queries.ListMovements(ctx, ledgerdb.ListMovementsParams{MaterialID: materialID, OrganizationID: orgID})
	movements := make([]usecase.MovementRecord, 0, len(rows))
	for _, row := range rows {
		movements = append(movements, usecase.MovementRecord{
			ID: row.ID, OrgID: orgID, MaterialID: materialID, Kind: row.Kind, Qty: row.Qty, Value: row.Value, Packs: row.Packs,
			PackContent: row.PackContent, ProductionID: row.ProductionID, EntryID: row.EntryID, OccurredOn: row.OccurredOn,
		})
	}
	return movements, wrap(err, "list material movements")
}
