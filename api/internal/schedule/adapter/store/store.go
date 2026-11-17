package store

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/platform/audit"
	"github.com/benditandayusaputra/tepati/api/internal/platform/canonical"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store/scheduledb"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
)

const (
	closurePrefix = "PT"
	closureDigits = 4
	chainType     = "PARTNERSHIP"
	entityType    = "store_closure"
)

type Store struct {
	pool   *pgxpool.Pool
	sealer seal.Writer
}

func New(pool *pgxpool.Pool, sealer seal.Writer) *Store {
	return &Store{pool: pool, sealer: sealer}
}

func (s *Store) InTx(ctx context.Context, fn func(context.Context, usecase.Repository) error) error {
	return database.InTx(ctx, s.pool, func(txCtx context.Context, tx pgx.Tx) error {
		return fn(txCtx, repository{db: tx, queries: scheduledb.New(tx), sealer: s.sealer})
	})
}

func (s *Store) Reader() usecase.Repository {
	return repository{db: s.pool, queries: scheduledb.New(s.pool), sealer: s.sealer}
}

type repository struct {
	db      scheduledb.DBTX
	queries *scheduledb.Queries
	sealer  seal.Writer
}

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return domain.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func organizationRef(id uuid.UUID, orgType, timezone, name string) (usecase.OrganizationRef, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return usecase.OrganizationRef{}, fmt.Errorf("load zone %s: %w", timezone, err)
	}
	return usecase.OrganizationRef{ID: id, Type: orgType, Name: name, Timezone: location}, nil
}

func (r repository) OwnedOrganization(ctx context.Context, userID uuid.UUID) (usecase.OrganizationRef, error) {
	row, err := r.queries.GetOwnedStoreRef(ctx, userID)
	if err != nil {
		return usecase.OrganizationRef{}, notFoundOr(err, "get owned organization")
	}
	return organizationRef(row.ID, row.Type, row.Timezone, row.Name)
}

func (r repository) Organization(ctx context.Context, orgID uuid.UUID) (usecase.OrganizationRef, error) {
	row, err := r.queries.GetOrganizationRef(ctx, orgID)
	if err != nil {
		return usecase.OrganizationRef{}, notFoundOr(err, "get organization")
	}
	return organizationRef(row.ID, row.Type, row.Timezone, row.Name)
}

func (r repository) OrganizationBySlug(ctx context.Context, slug string) (usecase.OrganizationRef, error) {
	row, err := r.queries.GetOrganizationRefBySlug(ctx, slug)
	if err != nil {
		return usecase.OrganizationRef{}, notFoundOr(err, "get organization by slug")
	}
	return organizationRef(row.ID, row.Type, row.Timezone, row.Name)
}

func (r repository) UserCanViewStore(ctx context.Context, userID, storeID uuid.UUID) (bool, error) {
	return r.queries.UserHasActivePartnershipWithStore(ctx, scheduledb.UserHasActivePartnershipWithStoreParams{UserID: userID, StoreOrgID: storeID})
}

func (r repository) HoursVersions(ctx context.Context, orgID uuid.UUID) ([]usecase.HoursVersion, error) {
	rows, err := r.queries.ListStoreHours(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("list store hours: %w", err)
	}
	versions := []usecase.HoursVersion{}
	for _, row := range rows {
		if len(versions) == 0 || versions[len(versions)-1].Version != int(row.Version) {
			empty, _ := domain.ValidateWeeklyHours(nil)
			versions = append(versions, usecase.HoursVersion{Version: int(row.Version), EffectiveFrom: row.EffectiveFrom, Weekly: empty})
		}
		day, err := dayOf(row)
		if err != nil {
			return nil, err
		}
		versions[len(versions)-1].Weekly[day.Weekday] = day
	}
	return versions, nil
}

func dayOf(row scheduledb.ListStoreHoursRow) (domain.DayHours, error) {
	day := domain.DayHours{Weekday: time.Weekday(row.Weekday)}
	if err := json.Unmarshal(row.OpenRanges, &day.Open); err != nil {
		return domain.DayHours{}, fmt.Errorf("decode open ranges: %w", err)
	}
	if err := json.Unmarshal(row.ReceivingRanges, &day.Receiving); err != nil {
		return domain.DayHours{}, fmt.Errorf("decode receiving ranges: %w", err)
	}
	return day, nil
}

func (r repository) InsertHours(ctx context.Context, orgID uuid.UUID, version usecase.HoursVersion, at time.Time) error {
	if version.Version < 1 || version.Version > math.MaxInt32 {
		return fmt.Errorf("hours version %d out of range", version.Version)
	}
	for _, day := range version.Weekly {
		weekday := int(day.Weekday)
		if weekday < 0 || weekday > math.MaxInt32 {
			return fmt.Errorf("weekday %d out of range", weekday)
		}
		open, err := json.Marshal(day.Open)
		if err != nil {
			return fmt.Errorf("encode open ranges: %w", err)
		}
		receiving, err := json.Marshal(day.Receiving)
		if err != nil {
			return fmt.Errorf("encode receiving ranges: %w", err)
		}
		err = r.queries.InsertStoreHours(ctx, scheduledb.InsertStoreHoursParams{
			OrganizationID: orgID, Version: int32(version.Version), EffectiveFrom: version.EffectiveFrom,
			Weekday: int32(weekday), OpenRanges: open, ReceivingRanges: receiving, CreatedAt: at,
		})
		if err != nil {
			return fmt.Errorf("insert store hours: %w", err)
		}
	}
	return nil
}

func (r repository) NextClosureNumber(ctx context.Context, store usecase.OrganizationRef, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: store.ID, Prefix: closurePrefix, At: at, Zone: store.Timezone, Digits: closureDigits})
}

func (r repository) AppendSeal(ctx context.Context, input usecase.SealInput) error {
	_, contentHash, err := canonical.Hash(input.Content)
	if err != nil {
		return fmt.Errorf("hash closure content: %w", err)
	}
	_, err = r.sealer.Append(ctx, r.db, seal.Input{
		ChainType: chainType, ChainID: input.PartnershipID, EventType: input.EventType, EntityType: entityType,
		EntityID: input.EntityID, EntityNumber: input.EntityNumber, ContentHash: contentHash,
		ActorUserID: &input.ActorUserID, ActorOrgID: &input.ActorOrgID, OccurredAt: input.At,
	})
	return err
}

func (r repository) RecordAudit(ctx context.Context, entry usecase.AuditEntry) error {
	return audit.Record(ctx, r.db, audit.Entry{
		ID: entry.ID, ActorID: entry.ActorID, OrgID: &entry.OrgID, Action: entry.Action,
		EntityType: entry.EntityType, EntityID: entry.EntityID, IP: entry.IP, At: entry.At,
	})
}
