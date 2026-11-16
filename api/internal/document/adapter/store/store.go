package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/document/adapter/store/documentdb"
	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
	"github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/audit"
	"github.com/benditandayusaputra/tepati/api/internal/platform/canonical"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
)

const entityType = "document"

type FileStorage interface {
	Put(key string, data []byte) error
	Get(key string) ([]byte, error)
}

type Store struct {
	pool    *pgxpool.Pool
	sealer  seal.Writer
	storage FileStorage
	zone    *time.Location
}

func New(pool *pgxpool.Pool, sealer seal.Writer, storage FileStorage) (*Store, error) {
	zone, err := time.LoadLocation(domain.NumberingZone)
	if err != nil {
		return nil, fmt.Errorf("load numbering zone: %w", err)
	}
	return &Store{pool: pool, sealer: sealer, storage: storage, zone: zone}, nil
}

func (s *Store) InTx(ctx context.Context, fn func(usecase.Repository) error) error {
	return database.InTx(ctx, s.pool, func(_ context.Context, tx pgx.Tx) error {
		return fn(s.repository(tx))
	})
}

func (s *Store) Reader() usecase.Repository {
	return s.repository(s.pool)
}

func (s *Store) repository(db documentdb.DBTX) repository {
	return repository{db: db, queries: documentdb.New(db), sealer: s.sealer, storage: s.storage, zone: s.zone}
}

type repository struct {
	db      documentdb.DBTX
	queries *documentdb.Queries
	sealer  seal.Writer
	storage FileStorage
	zone    *time.Location
}

type CanonicalHasher struct{}

func (CanonicalHasher) Canonical(content map[string]any) ([]byte, []byte, error) {
	return canonical.Hash(content)
}

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return domain.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func (r repository) Party(ctx context.Context, orgID uuid.UUID) (usecase.PartyRecord, error) {
	row, err := r.queries.GetOrganizationParty(ctx, orgID)
	if err != nil {
		return usecase.PartyRecord{}, notFoundOr(err, "get organization party")
	}
	zone, err := time.LoadLocation(row.Timezone)
	if err != nil {
		return usecase.PartyRecord{}, fmt.Errorf("load zone %s: %w", row.Timezone, err)
	}
	party := domain.Party{
		Role: domain.PartyRoleOf(row.Type), OrgName: row.Name, Address: row.Address + ", " + row.CityName,
		OwnerName: row.OwnerName, Email: row.OwnerEmail, WhatsApp: row.Whatsapp,
	}
	return usecase.PartyRecord{Party: party, Timezone: zone}, nil
}

func (r repository) OrganizationName(ctx context.Context, orgID uuid.UUID) (string, error) {
	name, err := r.queries.GetOrganizationName(ctx, orgID)
	if err != nil {
		return "", notFoundOr(err, "get organization name")
	}
	return name, nil
}

func (r repository) IsMember(ctx context.Context, userID, orgID uuid.UUID) (bool, error) {
	return r.queries.IsActiveMember(ctx, documentdb.IsActiveMemberParams{UserID: userID, OrganizationID: orgID})
}

func (r repository) UserName(ctx context.Context, userID uuid.UUID) (string, error) {
	return r.queries.GetUserFullName(ctx, userID)
}

func (r repository) NextNumber(ctx context.Context, prefix string, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{
		ScopeID: uuid.Nil, Prefix: prefix, At: at,
		Zone: r.zone, Digits: domain.NumberDigits,
	})
}

func (r repository) AppendSeal(ctx context.Context, input usecase.SealInput) (uuid.UUID, error) {
	ref, err := r.sealer.Append(ctx, r.db, seal.Input{
		ChainType: input.LedgerType, ChainID: input.LedgerID, EventType: input.EventType, EntityType: entityType,
		EntityID: input.DocumentID, EntityNumber: input.Number, ContentHash: input.ContentHash,
		ActorUserID: &input.ActorUserID, ActorOrgID: &input.ActorOrgID, OccurredAt: input.At,
	})
	return ref.ID, err
}

func (r repository) RecordAudit(ctx context.Context, entry usecase.AuditEntry) error {
	return audit.Record(ctx, r.db, audit.Entry{
		ID: entry.ID, ActorID: entry.ActorID, OrgID: &entry.OrgID, Action: entry.Action,
		EntityType: entry.EntityType, EntityID: entry.EntityID, IP: entry.IP, At: entry.At,
	})
}
