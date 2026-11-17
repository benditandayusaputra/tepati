package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) LockBatchPools(ctx context.Context, batchIDs []uuid.UUID) (map[uuid.UUID]domain.Pools, error) {
	rows, err := r.queries.LockBatchCosts(ctx, batchIDs)
	if err != nil {
		return nil, wrap(err, "lock batch costs")
	}
	pools := map[uuid.UUID]domain.Pools{}
	for _, row := range rows {
		if pools[row.DropItemID] == nil {
			pools[row.DropItemID] = domain.Pools{}
		}
		pools[row.DropItemID][domain.Pool(row.Pool)] = domain.Stock{Qty: row.Qty, Value: row.Value}
	}
	return pools, nil
}

func (r repository) SaveBatchPools(ctx context.Context, orgID uuid.UUID, pools map[uuid.UUID]domain.Pools) error {
	for batchID, batch := range pools {
		for pool, stock := range batch {
			err := r.queries.UpsertBatchCost(ctx, ledgerdb.UpsertBatchCostParams{
				DropItemID: batchID, Pool: string(pool), OrganizationID: orgID, Qty: stock.Qty, Value: stock.Value,
			})
			if err != nil {
				return wrap(err, "save batch cost")
			}
		}
	}
	return nil
}

func (r repository) BatchProducts(ctx context.Context, batchIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := r.queries.BatchProducts(ctx, batchIDs)
	products := make(map[uuid.UUID]uuid.UUID, len(rows))
	for _, row := range rows {
		products[row.ID] = row.ProductID
	}
	return products, wrap(err, "list batch products")
}

func (r repository) LockProductStock(ctx context.Context, productID uuid.UUID) (domain.ProductStock, error) {
	row, err := r.queries.LockProductCost(ctx, productID)
	if database.IsNoRows(err) {
		return domain.ProductStock{}, nil
	}
	if err != nil {
		return domain.ProductStock{}, wrap(err, "lock product cost")
	}
	return domain.ProductStock{Stock: domain.Stock{Qty: row.Qty, Value: row.Value}, LastUnitCost: row.LastUnitCost}, nil
}

func (r repository) SaveProductStock(ctx context.Context, orgID, productID uuid.UUID, stock domain.ProductStock) error {
	return wrap(r.queries.UpsertProductCost(ctx, ledgerdb.UpsertProductCostParams{
		ProductID: productID, OrganizationID: orgID, Qty: stock.Stock.Qty, Value: stock.Stock.Value, LastUnitCost: stock.LastUnitCost,
	}), "save product cost")
}
