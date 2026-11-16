package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/count/adapter/store/countdb"
	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
)

const (
	countPrefix    = "HS"
	countDigits    = 4
	disputePrefix  = "SG"
	disputeDigits  = 5
	globalZone     = "Asia/Jakarta"
	SubjectCount   = "COUNT"
	movementSale   = "SALE"
	movementReturn = "RETURN"
)

type IDGenerator interface {
	NewID() uuid.UUID
}

type Store struct {
	pool *pgxpool.Pool
	ids  IDGenerator
	zone *time.Location
}

func New(pool *pgxpool.Pool, ids IDGenerator) (*Store, error) {
	zone, err := time.LoadLocation(globalZone)
	if err != nil {
		return nil, fmt.Errorf("load numbering zone: %w", err)
	}
	return &Store{pool: pool, ids: ids, zone: zone}, nil
}

func (s *Store) InTx(ctx context.Context, fn func(context.Context, usecase.Repository) error) error {
	return database.InTx(ctx, s.pool, func(txCtx context.Context, tx pgx.Tx) error {
		return fn(txCtx, repository{db: tx, queries: countdb.New(tx), ids: s.ids, zone: s.zone})
	})
}

func (s *Store) Reader() usecase.Repository {
	return repository{db: s.pool, queries: countdb.New(s.pool), ids: s.ids, zone: s.zone}
}

type repository struct {
	db      countdb.DBTX
	queries *countdb.Queries
	ids     IDGenerator
	zone    *time.Location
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
	return usecase.Organization{ID: row.ID, Type: row.Type, Name: row.Name}, nil
}

func (r repository) LockPartnership(ctx context.Context, partnershipID, orgID uuid.UUID) (usecase.Partnership, error) {
	row, err := r.queries.LockPartnership(ctx, countdb.LockPartnershipParams{ID: partnershipID, OrgID: orgID})
	if err != nil {
		return usecase.Partnership{}, notFoundOr(err, "lock partnership")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.Partnership{}, fmt.Errorf("load store zone: %w", err)
	}
	return usecase.Partnership{
		ID: row.ID, Status: row.Status, ConsignorID: row.ConsignorOrgID, StoreID: row.StoreOrgID, ConsignorName: row.ConsignorName,
		StoreName: row.StoreName, StoreZone: zone, AgreementID: row.AgreementID, Schedule: row.SettlementSchedule,
	}, nil
}

func (r repository) PendingWaybills(ctx context.Context, partnershipID uuid.UUID) (int, error) {
	count, err := r.queries.CountPendingWaybills(ctx, partnershipID)
	if err != nil {
		return 0, fmt.Errorf("count pending waybills: %w", err)
	}
	return int(count), nil
}

type batchRow struct {
	ID            uuid.UUID
	ProductID     uuid.UUID
	ExpiryDate    *time.Time
	StockedAt     *time.Time
	PricingModel  string
	RetailPrice   int64
	DepositPrice  *int64
	CommissionBps *int32
	ProductName   string
	Sku           string
	Unit          string
	Remaining     int64
}

func batchOf(row batchRow) usecase.Batch {
	terms := domain.Terms{PricingModel: row.PricingModel, RetailPrice: row.RetailPrice}
	if row.DepositPrice != nil {
		terms.DepositPrice = *row.DepositPrice
	}
	if row.CommissionBps != nil {
		terms.CommissionBPS = int(*row.CommissionBps)
	}
	batch := usecase.Batch{
		ID: row.ID, ProductID: row.ProductID, ProductName: row.ProductName, SKU: row.Sku, Unit: row.Unit, ExpiresOn: row.ExpiryDate,
		Remaining: int(row.Remaining), Terms: terms,
	}
	if row.StockedAt != nil {
		batch.StockedAt = *row.StockedAt
	}
	return batch
}

func (r repository) LockBatches(ctx context.Context, partnershipID uuid.UUID) ([]usecase.Batch, error) {
	rows, err := r.queries.LockBatches(ctx, partnershipID)
	if err != nil {
		return nil, fmt.Errorf("lock batches: %w", err)
	}
	batches := make([]usecase.Batch, 0, len(rows))
	for _, row := range rows {
		batches = append(batches, batchOf(batchRow(row)))
	}
	return batches, nil
}

func (r repository) Batches(ctx context.Context, partnershipID uuid.UUID) ([]usecase.Batch, error) {
	rows, err := r.queries.ListBatches(ctx, partnershipID)
	if err != nil {
		return nil, fmt.Errorf("list batches: %w", err)
	}
	batches := make([]usecase.Batch, 0, len(rows))
	for _, row := range rows {
		batches = append(batches, batchOf(batchRow(row)))
	}
	return batches, nil
}

func (r repository) LastDocumentAt(ctx context.Context, partnershipID uuid.UUID) (*time.Time, error) {
	at, err := r.queries.LastDocumentAt(ctx, partnershipID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("last document: %w", err)
	}
	return &at, nil
}

func (r repository) CountByIdempotency(ctx context.Context, recorderOrgID uuid.UUID, key string) (*uuid.UUID, error) {
	id, err := r.queries.FindCountByIdempotency(ctx, countdb.FindCountByIdempotencyParams{RecorderOrgID: recorderOrgID, IdempotencyKey: key})
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find count by idempotency: %w", err)
	}
	return &id, nil
}

func (r repository) NextCountNumber(ctx context.Context, partnership usecase.Partnership, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: partnership.StoreID, Prefix: countPrefix, At: at, Zone: partnership.StoreZone, Digits: countDigits})
}

func (r repository) InsertCount(ctx context.Context, count usecase.CountRecord) error {
	err := r.queries.InsertCount(ctx, countdb.InsertCountParams{
		ID: count.ID, Number: count.Number, PartnershipID: count.PartnershipID, AgreementID: count.AgreementID, StoreOrgID: count.StoreID,
		RecorderSide: count.RecorderSide, RecorderOrgID: count.RecorderOrgID, NoteKind: count.NoteKind, OccurredAt: count.OccurredAt,
		ReceivedAt: count.ReceivedAt, RecordedBy: count.RecordedBy, IdempotencyKey: count.IdempotencyKey,
	})
	if err != nil {
		return fmt.Errorf("insert count: %w", err)
	}
	return nil
}

func (r repository) InsertLine(ctx context.Context, line usecase.LineRecord) error {
	numbers, err := database.Int32s([]int{line.Recorded, line.Line.Remaining, line.Line.Returned, line.Sold})
	if err != nil {
		return err
	}
	var reason *string
	if line.Line.Returned > 0 {
		reason = &line.Line.ReturnReason
	}
	err = r.queries.InsertCountLine(ctx, countdb.InsertCountLineParams{
		ID: line.ID, CountID: line.CountID, ProductID: line.ProductID, RecordedQty: numbers[0], RemainingQty: numbers[1],
		ReturnedQty: numbers[2], SoldQty: numbers[3], ReturnReason: reason, ReturnNote: line.Line.ReturnNote,
	})
	if err != nil {
		return fmt.Errorf("insert count line: %w", err)
	}
	return nil
}
