package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/drop/adapter/store/dropdb"
	"github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/canonical"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
)

const (
	dropPrefix     = "TM"
	dropDigits     = 4
	disputePrefix  = "SG"
	disputeDigits  = 5
	globalZone     = "Asia/Jakarta"
	chainType      = "PARTNERSHIP"
	entityDrop     = "drop"
	SubjectDrop    = "DROP"
	sourceDrop     = "DROP"
	movementIn     = "RECEIVE"
	movementAdjust = "ADJUSTMENT"
)

type IDGenerator interface {
	NewID() uuid.UUID
}

type Store struct {
	pool   *pgxpool.Pool
	sealer seal.Writer
	ids    IDGenerator
	zone   *time.Location
}

func New(pool *pgxpool.Pool, sealer seal.Writer, ids IDGenerator) (*Store, error) {
	zone, err := time.LoadLocation(globalZone)
	if err != nil {
		return nil, fmt.Errorf("load numbering zone: %w", err)
	}
	return &Store{pool: pool, sealer: sealer, ids: ids, zone: zone}, nil
}

func (s *Store) InTx(ctx context.Context, fn func(context.Context, usecase.Repository) error) error {
	return database.InTx(ctx, s.pool, func(txCtx context.Context, tx pgx.Tx) error {
		return fn(txCtx, s.repository(tx))
	})
}

func (s *Store) Reader() usecase.Repository {
	return s.repository(s.pool)
}

func (s *Store) repository(db dropdb.DBTX) repository {
	return repository{db: db, queries: dropdb.New(db), sealer: s.sealer, ids: s.ids, zone: s.zone}
}

type repository struct {
	db      dropdb.DBTX
	queries *dropdb.Queries
	sealer  seal.Writer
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
	row, err := r.queries.LockPartnership(ctx, dropdb.LockPartnershipParams{ID: partnershipID, OrgID: orgID})
	if err != nil {
		return usecase.Partnership{}, notFoundOr(err, "lock partnership")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.Partnership{}, fmt.Errorf("load store zone: %w", err)
	}
	partnership := usecase.Partnership{
		ID: row.ID, Status: row.Status, ConsignorID: row.ConsignorOrgID, StoreID: row.StoreOrgID, ConsignorName: row.ConsignorName,
		StoreName: row.StoreName, StoreZone: zone, AgreementID: row.AgreementID, AgreementVersion: int(row.AgreementVersion),
	}
	if row.HasStoreLocation {
		partnership.StoreLocation = &usecase.Point{Latitude: row.StoreLatitude, Longitude: row.StoreLongitude}
	}
	return partnership, nil
}

func (r repository) AgreementTerms(ctx context.Context, agreementID uuid.UUID) ([]usecase.Term, error) {
	rows, err := r.queries.ListAgreementTerms(ctx, agreementID)
	if err != nil {
		return nil, fmt.Errorf("list agreement terms: %w", err)
	}
	terms := make([]usecase.Term, 0, len(rows))
	for _, row := range rows {
		terms = append(terms, usecase.Term{
			AgreementItemID: row.AgreementItemID, ProductID: row.ProductID, ProductName: row.ProductName,
			ShelfLifeDays: database.OptionalInt(row.ShelfLifeDays), PricingModel: row.PricingModel, RetailPrice: row.RetailPrice,
			DepositPrice: row.DepositPrice, CommissionBPS: database.OptionalInt(row.CommissionBps), IsDiscontinued: row.IsDiscontinued,
		})
	}
	return terms, nil
}

func (r repository) LastCountAt(ctx context.Context, partnershipID uuid.UUID) (*time.Time, error) {
	at, err := r.queries.LastCountAt(ctx, partnershipID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("last count: %w", err)
	}
	return &at, nil
}

func (r repository) DropByIdempotency(ctx context.Context, recorderOrgID uuid.UUID, key string) (*uuid.UUID, error) {
	id, err := r.queries.FindDropByIdempotency(ctx, dropdb.FindDropByIdempotencyParams{RecorderOrgID: recorderOrgID, IdempotencyKey: key})
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find drop by idempotency: %w", err)
	}
	return &id, nil
}

func (r repository) Files(ctx context.Context, ids []uuid.UUID) ([]usecase.FileRef, error) {
	rows, err := r.queries.ListFiles(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list files: %w", err)
	}
	files := make([]usecase.FileRef, 0, len(rows))
	for _, row := range rows {
		files = append(files, usecase.FileRef(row))
	}
	return files, nil
}

func (r repository) NextDropNumber(ctx context.Context, partnership usecase.Partnership, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: partnership.StoreID, Prefix: dropPrefix, At: at, Zone: partnership.StoreZone, Digits: dropDigits})
}

func (r repository) NextDisputeNumber(ctx context.Context, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: numbering.GlobalScope, Prefix: disputePrefix, At: at, Zone: r.zone, Digits: disputeDigits})
}

func (r repository) StockIn(ctx context.Context, movement usecase.Movement) error {
	qty, err := database.Int32(movement.Qty)
	if err != nil {
		return err
	}
	kind := movementIn
	if movement.Qty < 0 {
		kind = movementAdjust
	}
	err = r.queries.InsertStockMovement(ctx, dropdb.InsertStockMovementParams{
		ID: r.ids.NewID(), PartnershipID: movement.PartnershipID, ProductID: movement.ProductID, DropItemID: movement.DropItemID,
		Type: kind, Qty: qty, OccurredAt: movement.At, SourceType: sourceDrop, SourceID: movement.DropID,
		SourceNumber: movement.DropNumber, CreatedAt: movement.At,
	})
	if err != nil {
		return fmt.Errorf("insert stock movement: %w", err)
	}
	return nil
}

func (r repository) AppendEvent(ctx context.Context, event usecase.Event) error {
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("encode drop event: %w", err)
	}
	_, contentHash, err := canonical.Hash(map[string]any{"kind": event.Kind, "drop": event.DropID.String(), "payload": event.Payload})
	if err != nil {
		return fmt.Errorf("hash drop event: %w", err)
	}
	var actorOrg *uuid.UUID
	if event.ByOrg != uuid.Nil {
		actorOrg = &event.ByOrg
	}
	ref, err := r.sealer.Append(ctx, r.db, seal.Input{
		ChainType: chainType, ChainID: event.PartnershipID, EventType: "DROP_" + event.Kind, EntityType: entityDrop,
		EntityID: event.DropID, EntityNumber: event.DropNumber, ContentHash: contentHash, ActorUserID: event.ByUser,
		ActorOrgID: actorOrg, OccurredAt: event.At,
	})
	if err != nil {
		return fmt.Errorf("seal drop event: %w", err)
	}
	err = r.queries.InsertDropEvent(ctx, dropdb.InsertDropEventParams{
		ID: r.ids.NewID(), DropID: event.DropID, Kind: event.Kind, At: event.At, ByUser: event.ByUser, Payload: payload, SealID: ref.ID,
	})
	if err != nil {
		return fmt.Errorf("insert drop event: %w", err)
	}
	return nil
}

func (r repository) AddEvidence(ctx context.Context, evidence usecase.Evidence) error {
	var bucket *string
	if evidence.DistanceBucket != "" {
		bucket = &evidence.DistanceBucket
	}
	err := r.queries.InsertDropEvidence(ctx, dropdb.InsertDropEvidenceParams{
		ID: r.ids.NewID(), DropID: evidence.DropID, Stage: evidence.Stage, FileID: evidence.FileID, ReceivedAt: evidence.At,
		DistanceBucket: bucket, ByUser: evidence.ByUser,
	})
	if err != nil {
		return fmt.Errorf("insert drop evidence: %w", err)
	}
	return nil
}

func (r repository) OpenDispute(ctx context.Context, dispute usecase.Dispute) error {
	number, err := r.NextDisputeNumber(ctx, dispute.At)
	if err != nil {
		return err
	}
	proposal, err := json.Marshal(dispute.Proposal)
	if err != nil {
		return fmt.Errorf("encode dispute proposal: %w", err)
	}
	err = r.queries.InsertDispute(ctx, dropdb.InsertDisputeParams{
		ID: r.ids.NewID(), Number: number, SubjectType: SubjectDrop, SubjectID: dispute.SubjectID, PartnershipID: dispute.PartnershipID,
		ClaimantSide: dispute.ClaimantSide, RespondentSide: dispute.RespondentSide, Reason: dispute.Reason, Note: dispute.Note,
		Proposal: proposal, OpenedBy: &dispute.OpenedBy, CreatedAt: dispute.At,
	})
	if err != nil {
		return fmt.Errorf("insert dispute: %w", err)
	}
	return nil
}

func (r repository) ScheduleDeadline(ctx context.Context, kind string, dropID uuid.UUID, due time.Time) error {
	return deadline.Schedule(ctx, r.db, deadline.Deadline{ID: r.ids.NewID(), SubjectType: SubjectDrop, SubjectID: dropID, Kind: kind, DueAt: due, CreatedAt: due})
}

func (r repository) CancelDeadlines(ctx context.Context, dropID uuid.UUID, at time.Time) error {
	return deadline.CancelAll(ctx, r.db, deadline.Subject{Type: SubjectDrop, ID: dropID}, at)
}

func (r repository) Notify(ctx context.Context, orgID uuid.UUID, notice usecase.Notice) error {
	return notify.SendToOrganization(ctx, r.db, orgID, notify.Notification{
		ID: r.ids.NewID(), Type: notice.Type, Urgency: notice.Urgency, Title: notice.Title, Link: notice.Link, CreatedAt: notice.At,
	})
}
