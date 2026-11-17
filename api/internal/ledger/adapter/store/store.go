package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store/ledgerdb"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
)

const (
	entryPrefix         = "JU"
	entryDigits         = 5
	subjectDepreciation = "LEDGER_ZONE"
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
		return fn(txCtx, s.repository(tx))
	})
}

func (s *Store) Reader() usecase.Repository {
	return s.repository(s.pool)
}

func (s *Store) repository(db ledgerdb.DBTX) repository {
	return repository{db: db, queries: ledgerdb.New(db), ids: s.ids}
}

type repository struct {
	db      ledgerdb.DBTX
	queries *ledgerdb.Queries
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
	zone, err := time.LoadLocation(row.Timezone)
	if err != nil {
		return usecase.Organization{}, fmt.Errorf("load zone: %w", err)
	}
	return usecase.Organization{ID: row.ID, Role: domain.Role(row.Type), Name: row.Name, Zone: zone}, nil
}

func (r repository) Book(ctx context.Context, orgID uuid.UUID) (usecase.Book, bool, error) {
	row, err := r.queries.GetBook(ctx, orgID)
	if database.IsNoRows(err) {
		return usecase.Book{}, false, nil
	}
	if err != nil {
		return usecase.Book{}, false, fmt.Errorf("get book: %w", err)
	}
	zone, err := time.LoadLocation(row.Timezone)
	if err != nil {
		return usecase.Book{}, false, fmt.Errorf("load zone: %w", err)
	}
	return usecase.Book{
		OrgID: row.OrganizationID, Role: domain.Role(row.Role), Name: row.Name, Zone: zone, StartedOn: row.StartedOn,
		TaxpayerForm: row.TaxpayerForm, Method: row.DepreciationMethod, Capitalization: row.CapitalizationThreshold,
		TargetBPS: int(row.TargetMarginBps),
	}, true, nil
}

func (r repository) InsertBook(ctx context.Context, book usecase.Book, at time.Time) error {
	target, err := database.Int32(book.TargetBPS)
	if err != nil {
		return err
	}
	err = r.queries.InsertBook(ctx, ledgerdb.InsertBookParams{
		OrganizationID: book.OrgID, Role: string(book.Role), StartedOn: book.StartedOn, TaxpayerForm: book.TaxpayerForm,
		DepreciationMethod: book.Method, CapitalizationThreshold: book.Capitalization, TargetMarginBps: target, CreatedAt: at,
	})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("taxpayer_form", "LEDGER_SETTINGS_INVALID")
	}
	return wrap(err, "insert book")
}

func wrap(err error, action string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

func (r repository) HasAutoEntry(ctx context.Context, orgID uuid.UUID, sourceType string, sourceID uuid.UUID) (bool, error) {
	exists, err := r.queries.HasAutoEntry(ctx, ledgerdb.HasAutoEntryParams{OrganizationID: orgID, SourceType: sourceType, SourceID: &sourceID})
	return exists, wrap(err, "check auto entry")
}

func (r repository) LockedMonths(ctx context.Context, orgID uuid.UUID) ([]time.Time, error) {
	months, err := r.queries.LockedMonths(ctx, orgID)
	return months, wrap(err, "list locked months")
}

func (r repository) InsertPeriod(ctx context.Context, orgID uuid.UUID, month time.Time, by uuid.UUID, at time.Time) error {
	err := r.queries.InsertPeriod(ctx, ledgerdb.InsertPeriodParams{OrganizationID: orgID, Month: month, ClosedAt: at, ClosedBy: by})
	if database.IsUniqueViolation(err, "ledger_periods_pkey") {
		return kernel.Rule("PERIOD_ALREADY_CLOSED")
	}
	return wrap(err, "close period")
}

func (r repository) NextEntryNumber(ctx context.Context, book usecase.Book, date time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: book.OrgID, Prefix: entryPrefix, At: date, Zone: time.UTC, Digits: entryDigits})
}

func (r repository) InsertEntry(ctx context.Context, entry usecase.EntryRecord) error {
	err := r.queries.InsertEntry(ctx, ledgerdb.InsertEntryParams{
		ID: entry.ID, OrganizationID: entry.OrgID, Number: entry.Number, EntryDate: entry.Date, Kind: entry.Kind,
		SourceType: entry.SourceType, SourceID: entry.SourceID, SourceNumber: entry.SourceNumber, Confirmation: entry.Confirmation,
		Description: entry.Description, ReversesID: entry.ReversesID, CreatedBy: entry.CreatedBy, CreatedAt: entry.CreatedAt,
	})
	if database.IsUniqueViolation(err, "journal_entries_reversal_key") {
		return usecase.ErrAlreadyReversed
	}
	if database.IsCheckViolation(err) {
		return kernel.Invalid("description", "DESCRIPTION_INVALID")
	}
	if err != nil {
		return fmt.Errorf("insert entry: %w", err)
	}
	return r.insertLines(ctx, entry)
}

func (r repository) insertLines(ctx context.Context, entry usecase.EntryRecord) error {
	for index, line := range entry.Lines {
		lineNo, err := database.Int32(index + 1)
		if err != nil {
			return err
		}
		params := ledgerdb.InsertLineParams{EntryID: entry.ID, LineNo: lineNo, AccountCode: line.Account, Debit: line.Debit, Credit: line.Credit}
		if partnershipID, err := uuid.Parse(line.Tag); err == nil {
			params.PartnershipID = &partnershipID
		}
		if err := r.queries.InsertLine(ctx, params); err != nil {
			return fmt.Errorf("insert line: %w", err)
		}
	}
	return nil
}

func (r repository) ConfirmSource(ctx context.Context, sourceType string, sourceID uuid.UUID) error {
	return wrap(r.queries.ConfirmSource(ctx, ledgerdb.ConfirmSourceParams{SourceType: sourceType, SourceID: &sourceID}), "confirm source")
}

func (r repository) ScheduleDeadline(ctx context.Context, kind string, subjectID uuid.UUID, due time.Time) error {
	return deadline.Schedule(ctx, r.db, deadline.Deadline{
		ID: r.ids.NewID(), SubjectType: subjectDepreciation, SubjectID: subjectID, Kind: kind, DueAt: due, CreatedAt: due,
	})
}
