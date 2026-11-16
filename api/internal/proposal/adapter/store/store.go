package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/store/proposaldb"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
)

const (
	numberPrefix          = "AJ"
	numberDigits          = 5
	numberingZone         = "Asia/Jakarta"
	SubjectProposal       = "PROPOSAL"
	KindProposalExpiry    = "PROPOSAL_EXPIRY"
	openProposalIndex     = "proposals_one_open_per_pair_key"
	openPartnershipsIndex = "partnerships_one_open_per_pair_key"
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
	zone, err := time.LoadLocation(numberingZone)
	if err != nil {
		return nil, fmt.Errorf("load numbering zone: %w", err)
	}
	return &Store{pool: pool, ids: ids, zone: zone}, nil
}

func (s *Store) InTx(ctx context.Context, fn func(context.Context, usecase.Repository) error) error {
	return database.InTx(ctx, s.pool, func(txCtx context.Context, tx pgx.Tx) error {
		return fn(txCtx, s.repository(tx))
	})
}

func (s *Store) Reader() usecase.Repository {
	return s.repository(s.pool)
}

func (s *Store) repository(db proposaldb.DBTX) repository {
	return repository{db: db, queries: proposaldb.New(db), ids: s.ids, zone: s.zone}
}

type repository struct {
	db      proposaldb.DBTX
	queries *proposaldb.Queries
	ids     IDGenerator
	zone    *time.Location
}

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return kernel.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func organizationOf(id uuid.UUID, orgType, name, timezone string) (usecase.Organization, error) {
	zone, err := time.LoadLocation(timezone)
	if err != nil {
		return usecase.Organization{}, fmt.Errorf("load zone %s: %w", timezone, err)
	}
	return usecase.Organization{ID: id, Type: orgType, Name: name, Timezone: zone}, nil
}

func (r repository) OwnedOrganization(ctx context.Context, userID uuid.UUID) (usecase.Organization, error) {
	row, err := r.queries.GetOwnedOrganization(ctx, userID)
	if err != nil {
		return usecase.Organization{}, notFoundOr(err, "get owned organization")
	}
	return organizationOf(row.ID, row.Type, row.Name, row.Timezone)
}

func (r repository) Organization(ctx context.Context, orgID uuid.UUID) (usecase.Organization, error) {
	row, err := r.queries.GetOrganization(ctx, orgID)
	if err != nil {
		return usecase.Organization{}, notFoundOr(err, "get organization")
	}
	return organizationOf(row.ID, row.Type, row.Name, row.Timezone)
}

func (r repository) Identity(ctx context.Context, orgID uuid.UUID) (usecase.Identity, error) {
	row, err := r.queries.GetIdentity(ctx, orgID)
	if err != nil {
		return usecase.Identity{}, notFoundOr(err, "get identity")
	}
	return usecase.Identity{OrgName: row.Name, Address: row.Address, OwnerName: row.FullName, Email: row.Email, WhatsApp: row.Whatsapp}, nil
}

func (r repository) CountNewSince(ctx context.Context, orgID uuid.UUID, since time.Time) (int, error) {
	count, err := r.queries.CountNewProposalsSince(ctx, proposaldb.CountNewProposalsSinceParams{FromOrgID: orgID, Since: since})
	if err != nil {
		return 0, fmt.Errorf("count proposals: %w", err)
	}
	return int(count), nil
}

func (r repository) HasRecentDecline(ctx context.Context, pair usecase.Pair, since time.Time) (bool, error) {
	found, err := r.queries.HasRecentDecline(ctx, proposaldb.HasRecentDeclineParams{
		ConsignorOrgID: pair.ConsignorID, StoreOrgID: pair.StoreID, Since: &since, InitiatorOrgID: pair.InitiatorID,
	})
	if err != nil {
		return false, fmt.Errorf("check recent decline: %w", err)
	}
	return found, nil
}

func (r repository) HasOpenPartnership(ctx context.Context, pair usecase.Pair) (bool, error) {
	found, err := r.queries.HasOpenPartnership(ctx, proposaldb.HasOpenPartnershipParams{ConsignorOrgID: pair.ConsignorID, StoreOrgID: pair.StoreID})
	if err != nil {
		return false, fmt.Errorf("check partnership: %w", err)
	}
	return found, nil
}

func (r repository) ActivePartnership(ctx context.Context, pair usecase.Pair) (usecase.PartnershipRef, error) {
	row, err := r.queries.GetActivePartnership(ctx, proposaldb.GetActivePartnershipParams{ConsignorOrgID: pair.ConsignorID, StoreOrgID: pair.StoreID})
	if database.IsNoRows(err) {
		return usecase.PartnershipRef{}, domain.ErrNotActive
	}
	if err != nil {
		return usecase.PartnershipRef{}, fmt.Errorf("get active partnership: %w", err)
	}
	return usecase.PartnershipRef{ID: row.ID, AgreementID: row.AgreementID, Version: int(row.Version)}, nil
}

func (r repository) Products(ctx context.Context, consignorID uuid.UUID, ids []uuid.UUID) ([]usecase.ProductRef, error) {
	rows, err := r.queries.ListProductsByID(ctx, proposaldb.ListProductsByIDParams{ConsignorOrgID: consignorID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	products := make([]usecase.ProductRef, 0, len(rows))
	for _, row := range rows {
		products = append(products, usecase.ProductRef{
			ID: row.ID, Name: row.Name, SKU: row.Sku, Unit: row.Unit, ShelfLifeDays: database.OptionalInt(row.ShelfLifeDays),
		})
	}
	return products, nil
}

func (r repository) NextNumber(ctx context.Context, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: numbering.GlobalScope, Prefix: numberPrefix, At: at, Zone: r.zone, Digits: numberDigits})
}

func (r repository) ScheduleExpiry(ctx context.Context, proposalID uuid.UUID, at time.Time) error {
	return deadline.Schedule(ctx, r.db, deadline.Deadline{
		ID: r.ids.NewID(), SubjectType: SubjectProposal, SubjectID: proposalID, Kind: KindProposalExpiry, DueAt: at, CreatedAt: at,
	})
}

func (r repository) CancelExpiry(ctx context.Context, proposalID uuid.UUID, at time.Time) error {
	return deadline.CancelAll(ctx, r.db, deadline.Subject{Type: SubjectProposal, ID: proposalID}, at)
}

func (r repository) Notify(ctx context.Context, orgID uuid.UUID, notice usecase.Notice) error {
	return notify.SendToOrganization(ctx, r.db, orgID, notify.Notification{
		ID: r.ids.NewID(), Type: notice.Type, Title: notice.Title, Link: notice.Link, CreatedAt: notice.At,
	})
}
