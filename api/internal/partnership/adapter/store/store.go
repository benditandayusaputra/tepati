package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/adapter/store/partnershipdb"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	proposaldomain "github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
)

type IDGenerator interface {
	NewID() uuid.UUID
}

type Store struct {
	pool *pgxpool.Pool
	ids  IDGenerator
}

func New(pool *pgxpool.Pool, ids IDGenerator) *Store {
	return &Store{pool: pool, ids: ids}
}

func (s *Store) InTx(ctx context.Context, fn func(context.Context, usecase.Repository) error) error {
	return database.InTx(ctx, s.pool, func(txCtx context.Context, tx pgx.Tx) error {
		return fn(txCtx, repository{db: tx, queries: partnershipdb.New(tx), ids: s.ids})
	})
}

func (s *Store) Reader() usecase.Repository {
	return repository{db: s.pool, queries: partnershipdb.New(s.pool), ids: s.ids}
}

type repository struct {
	db      partnershipdb.DBTX
	queries *partnershipdb.Queries
	ids     IDGenerator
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

func (r repository) Partnerships(ctx context.Context, orgID uuid.UUID) ([]usecase.Record, error) {
	rows, err := r.queries.ListPartnerships(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("list partnerships: %w", err)
	}
	records := make([]usecase.Record, 0, len(rows))
	for _, row := range rows {
		zone, err := time.LoadLocation(row.StoreTimezone)
		if err != nil {
			return nil, fmt.Errorf("load store zone: %w", err)
		}
		records = append(records, usecase.Record{
			ID: row.ID, Status: row.Status, StartedAt: row.StartedAt, IsShown: row.ShowOnPublic, EndingOn: row.EndingEffectiveOn,
			ConsignorID: row.ConsignorOrgID, StoreID: row.StoreOrgID, ConsignorName: row.ConsignorName, StoreName: row.StoreName,
			ConsignorLogo: row.ConsignorImageFileID, StoreLogo: row.StoreImageFileID, StoreZone: zone, Balances: domain.Balances{
				StockUnits: row.StockUnits, UnpaidAmount: row.UnpaidAmount, CreditBalance: row.CreditBalance, OpenDisputes: row.OpenDisputes,
			},
		})
	}
	return records, nil
}

func (r repository) Lock(ctx context.Context, id, orgID uuid.UUID) (usecase.Locked, error) {
	row, err := r.queries.LockPartnership(ctx, partnershipdb.LockPartnershipParams{ID: id, OrgID: orgID})
	if err != nil {
		return usecase.Locked{}, notFoundOr(err, "lock partnership")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.Locked{}, fmt.Errorf("load store zone: %w", err)
	}
	return usecase.Locked{
		ID: row.ID, Status: row.Status, ConsignorID: row.ConsignorOrgID, StoreID: row.StoreOrgID,
		RequestedBy: row.EndingRequestedBy, StoreZone: zone,
	}, nil
}

func (r repository) AgreementVersions(ctx context.Context, partnershipID uuid.UUID) ([]usecase.AgreementVersion, error) {
	rows, err := r.queries.ListAgreementVersions(ctx, partnershipID)
	if err != nil {
		return nil, fmt.Errorf("list agreement versions: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	lines, err := r.queries.ListAgreementLines(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list agreement lines: %w", err)
	}
	versions := make([]usecase.AgreementVersion, 0, len(rows))
	for _, row := range rows {
		version := versionOf(row)
		version.Lines = linesOf(lines, row.ID)
		versions = append(versions, version)
	}
	return versions, nil
}

func versionOf(row partnershipdb.ListAgreementVersionsRow) usecase.AgreementVersion {
	terms := proposaldomain.Terms{
		SettlementSchedule: row.SettlementSchedule, SettlementCutoff: database.OptionalInt(row.SettlementCutoffMinute),
		PaymentTermDays: int(row.PaymentTermDays), CountRhythm: row.CountRhythm,
		StandingWeekdays: database.Ints(row.StandingWeekdays), NoticeCutoffDays: int(row.NoticeCutoffDays),
		NoticeCutoffMinutes: int(row.NoticeCutoffTime), FailedDeliveryFee: row.FailedDeliveryFee, Note: row.Note,
	}
	if row.StandingWindowStart != nil && row.StandingWindowEnd != nil {
		terms.StandingWindow = &proposaldomain.Window{Start: int(*row.StandingWindowStart), End: int(*row.StandingWindowEnd)}
	}
	version := usecase.AgreementVersion{
		ID: row.ID, Version: int(row.Version), Status: row.Status, CreatedAt: row.CreatedAt, Terms: terms, DocumentID: row.DocumentID,
	}
	if row.DocumentNumber != nil {
		version.DocumentNumber = *row.DocumentNumber
	}
	return version
}

func linesOf(rows []partnershipdb.ListAgreementLinesRow, agreementID uuid.UUID) []usecase.AgreementLine {
	lines := []usecase.AgreementLine{}
	for _, row := range rows {
		if row.AgreementID != agreementID {
			continue
		}
		lines = append(lines, usecase.AgreementLine{ProductID: row.ProductID, IsDiscontinued: row.IsDiscontinued, Item: proposaldomain.Item{
			ProductKey: row.ProductID.String(), ProductName: row.ProductName, SKU: row.Sku, Unit: row.Unit,
			PricingModel: row.PricingModel, RetailPrice: row.RetailPrice, DepositPrice: row.DepositPrice,
			CommissionBPS: database.OptionalInt(row.CommissionBps),
		}})
	}
	return lines
}

func (r repository) Documents(ctx context.Context, partnershipID uuid.UUID) ([]usecase.DocumentRef, error) {
	rows, err := r.queries.ListLedgerDocuments(ctx, partnershipID)
	if err != nil {
		return nil, fmt.Errorf("list partnership documents: %w", err)
	}
	documents := make([]usecase.DocumentRef, 0, len(rows))
	for _, row := range rows {
		documents = append(documents, usecase.DocumentRef(row))
	}
	return documents, nil
}

func (r repository) SetShowOnPublic(ctx context.Context, partnershipID uuid.UUID, isShown bool) error {
	if err := r.queries.SetShowOnPublic(ctx, partnershipdb.SetShowOnPublicParams{ShowOnPublic: isShown, ID: partnershipID}); err != nil {
		return fmt.Errorf("set show on public: %w", err)
	}
	return nil
}

func (r repository) RequestEnding(ctx context.Context, change usecase.EndingChange) error {
	effectiveOn := change.Request.EffectiveOn
	err := r.queries.RequestEnding(ctx, partnershipdb.RequestEndingParams{
		RequestedBy: &change.RequestedBy, RequestedAt: &change.At, EffectiveOn: &effectiveOn, Reason: change.Request.Reason,
		ID: change.PartnershipID,
	})
	if err != nil {
		return fmt.Errorf("request ending: %w", err)
	}
	return nil
}

func (r repository) WithdrawEnding(ctx context.Context, partnershipID uuid.UUID) error {
	if err := r.queries.WithdrawEnding(ctx, partnershipID); err != nil {
		return fmt.Errorf("withdraw ending: %w", err)
	}
	return nil
}

func (r repository) Notify(ctx context.Context, orgID uuid.UUID, notice usecase.Notice) error {
	return notify.SendToOrganization(ctx, r.db, orgID, notify.Notification{
		ID: r.ids.NewID(), Type: notice.Type, Title: notice.Title, Link: notice.Link, CreatedAt: notice.At,
	})
}
