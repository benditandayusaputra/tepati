package store

import (
	"context"
	"fmt"
	"math"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/product/adapter/store/productdb"
	"github.com/benditandayusaputra/tepati/api/internal/product/domain"
	"github.com/benditandayusaputra/tepati/api/internal/product/usecase"
)

const skuConstraint = "products_consignor_sku_key"

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) InTx(ctx context.Context, fn func(usecase.Repository) error) error {
	return database.InTx(ctx, s.pool, func(_ context.Context, tx pgx.Tx) error {
		return fn(repository{queries: productdb.New(tx)})
	})
}

func (s *Store) Reader() usecase.Repository {
	return repository{queries: productdb.New(s.pool)}
}

type repository struct {
	queries *productdb.Queries
}

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return kernel.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func (r repository) OwnedOrganization(ctx context.Context, userID uuid.UUID) (usecase.Organization, error) {
	row, err := r.queries.GetOwnedOrganization(ctx, userID)
	if err != nil {
		return usecase.Organization{}, notFoundOr(err, "get owned organization")
	}
	return usecase.Organization{ID: row.ID, Type: row.Type, Slug: row.Slug, Name: row.Name}, nil
}

func (r repository) Category(ctx context.Context, code string) (usecase.Category, error) {
	row, err := r.queries.GetCategory(ctx, code)
	if err != nil {
		return usecase.Category{}, notFoundOr(err, "get category")
	}
	return usecase.Category{Code: row.Code, Name: row.Name, IsFood: row.IsFood}, nil
}

func (r repository) CountSKUs(ctx context.Context, consignorID uuid.UUID, prefix string) (int, error) {
	count, err := r.queries.CountSkusWithPrefix(ctx, productdb.CountSkusWithPrefixParams{ConsignorOrgID: consignorID, Prefix: prefix})
	if err != nil {
		return 0, fmt.Errorf("count skus: %w", err)
	}
	return int(count), nil
}

func (r repository) IsOwnPhoto(ctx context.Context, fileID, userID uuid.UUID) (bool, error) {
	isOwn, err := r.queries.FileIsOwnedBy(ctx, productdb.FileIsOwnedByParams{ID: fileID, OwnerUserID: userID})
	if err != nil {
		return false, fmt.Errorf("check product photo: %w", err)
	}
	return isOwn, nil
}

func (r repository) InsertProduct(ctx context.Context, record usecase.Record) error {
	shelfLife, err := shelfLifeOf(record.Draft)
	if err != nil {
		return err
	}
	draft := record.Draft
	err = r.queries.InsertProduct(ctx, productdb.InsertProductParams{
		ID: record.ID, ConsignorOrgID: record.ConsignorID, Sku: draft.SKU, Name: draft.Name, CategoryCode: draft.CategoryCode,
		Unit: draft.Unit, Description: draft.Description, Composition: draft.Composition, NetContent: draft.NetContent,
		PhotoFileID: record.PhotoFileID, SuggestedRetailPrice: draft.SuggestedRetail, SuggestedDepositPrice: draft.SuggestedDeposit,
		ShelfLifeDays: shelfLife, IsPerishable: record.IsPerishable, CreatedAt: record.UpdatedAt,
	})
	return skuTakenOr(err, "insert product")
}

func (r repository) UpdateProduct(ctx context.Context, record usecase.Record) error {
	shelfLife, err := shelfLifeOf(record.Draft)
	if err != nil {
		return err
	}
	draft := record.Draft
	rows, err := r.queries.UpdateProduct(ctx, productdb.UpdateProductParams{
		Sku: draft.SKU, Name: draft.Name, CategoryCode: draft.CategoryCode, Unit: draft.Unit, Description: draft.Description,
		Composition: draft.Composition, NetContent: draft.NetContent, PhotoFileID: record.PhotoFileID,
		SuggestedRetailPrice: draft.SuggestedRetail, SuggestedDepositPrice: draft.SuggestedDeposit, ShelfLifeDays: shelfLife,
		IsPerishable: record.IsPerishable, UpdatedAt: record.UpdatedAt, ID: record.ID, ConsignorOrgID: record.ConsignorID,
	})
	if err != nil {
		return skuTakenOr(err, "update product")
	}
	return affected(rows)
}

func skuTakenOr(err error, action string) error {
	if err == nil {
		return nil
	}
	if database.IsUniqueViolation(err, skuConstraint) {
		return kernel.Invalid("sku", "SKU_TAKEN")
	}
	return fmt.Errorf("%s: %w", action, err)
}

func shelfLifeOf(draft domain.Draft) (*int32, error) {
	if draft.ShelfLifeDays == nil {
		return nil, nil
	}
	days := *draft.ShelfLifeDays
	if days < 0 || days > math.MaxInt32 {
		return nil, kernel.Invalid("shelf_life_days", "NUMBER_RANGE")
	}
	value := int32(days)
	return &value, nil
}

func affected(rows int64) error {
	if rows == 0 {
		return kernel.ErrNotFound
	}
	return nil
}

func (r repository) SetArchived(ctx context.Context, change usecase.Change) error {
	rows, err := r.queries.SetProductArchived(ctx, productdb.SetProductArchivedParams{
		IsArchived: change.IsOn, UpdatedAt: change.At, ID: change.ProductID, ConsignorOrgID: change.ConsignorID,
	})
	if err != nil {
		return fmt.Errorf("set product archived: %w", err)
	}
	return affected(rows)
}

func (r repository) SetSeeking(ctx context.Context, change usecase.Change) error {
	rows, err := r.queries.SetProductSeeking(ctx, productdb.SetProductSeekingParams{
		IsSeekingStores: change.IsOn, UpdatedAt: change.At, ID: change.ProductID, ConsignorOrgID: change.ConsignorID,
	})
	if err != nil {
		return fmt.Errorf("set product seeking: %w", err)
	}
	if rows == 0 {
		return domain.ErrArchived
	}
	return nil
}
