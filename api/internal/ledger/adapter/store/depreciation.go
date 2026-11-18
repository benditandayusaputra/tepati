package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func (r repository) PostedDepreciation(ctx context.Context, orgID uuid.UUID) ([]usecase.PostedMonth, error) {
	rows, err := r.queries.PostedDepreciation(ctx, orgID)
	posted := make([]usecase.PostedMonth, 0, len(rows))
	for _, row := range rows {
		posted = append(posted, usecase.PostedMonth(row))
	}
	return posted, wrap(err, "list posted depreciation")
}

func (r repository) InsertDepreciationLine(ctx context.Context, line usecase.DepreciationLine) error {
	return wrap(r.queries.InsertDepreciationLine(ctx, ledgerdb.InsertDepreciationLineParams{
		AssetID: line.AssetID, OrganizationID: line.OrgID, Month: line.Month, Amount: &line.Amount, EntryID: line.EntryID, CreatedAt: line.At,
	}), "insert depreciation line")
}
