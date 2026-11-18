package store

import (
	"context"
	"crypto/sha256"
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
	"github.com/benditandayusaputra/tepati/api/internal/settlement/adapter/store/settlementdb"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

const (
	numberPrefix    = "ST"
	numberDigits    = 4
	SubjectPayment  = "PAYMENT"
	SubjectZone     = "ZONE"
	adjustWriteOff  = "WRITE_OFF"
	zoneIDNamespace = "tepati-zona"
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
		return fn(txCtx, repository{db: tx, queries: settlementdb.New(tx), ids: s.ids})
	})
}

func (s *Store) Reader() usecase.Repository {
	return repository{db: s.pool, queries: settlementdb.New(s.pool), ids: s.ids}
}

type repository struct {
	db      settlementdb.DBTX
	queries *settlementdb.Queries
	ids     IDGenerator
}

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return kernel.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func ZoneSubject(zone string) uuid.UUID {
	sum := sha256.Sum256([]byte(zoneIDNamespace + ":" + zone))
	id, _ := uuid.FromBytes(sum[:16])
	return id
}

func (r repository) OwnedOrganization(ctx context.Context, userID uuid.UUID) (usecase.Organization, error) {
	row, err := r.queries.GetOwnedOrganization(ctx, userID)
	if err != nil {
		return usecase.Organization{}, notFoundOr(err, "get owned organization")
	}
	return usecase.Organization{ID: row.ID, Type: row.Type, Name: row.Name}, nil
}

func (r repository) LockPartnership(ctx context.Context, partnershipID uuid.UUID) (usecase.Partnership, error) {
	row, err := r.queries.LockPartnership(ctx, partnershipID)
	if err != nil {
		return usecase.Partnership{}, notFoundOr(err, "lock partnership")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.Partnership{}, fmt.Errorf("load store zone: %w", err)
	}
	return usecase.Partnership{
		ID: row.ID, ConsignorID: row.ConsignorOrgID, StoreID: row.StoreOrgID, ConsignorName: row.ConsignorName,
		StoreName: row.StoreName, StoreZone: zone, Schedule: row.SettlementSchedule, CutoffMinute: int(row.SettlementCutoffMinute),
		PaymentTermDays: int(row.PaymentTermDays),
	}, nil
}

func (r repository) PeriodicPartnerships(ctx context.Context, zone string) ([]uuid.UUID, error) {
	ids, err := r.queries.ListPeriodicPartnerships(ctx, zone)
	if err != nil {
		return nil, fmt.Errorf("list periodic partnerships: %w", err)
	}
	return ids, nil
}

func (r repository) UnsettledAllocations(ctx context.Context, partnershipID uuid.UUID, period domain.Period) ([]usecase.Allocation, error) {
	rows, err := r.queries.ListUnsettledAllocations(ctx, settlementdb.ListUnsettledAllocationsParams{
		PartnershipID: partnershipID, PeriodFrom: period.Start, PeriodUntil: period.End,
	})
	if err != nil {
		return nil, fmt.Errorf("list unsettled allocations: %w", err)
	}
	allocations := make([]usecase.Allocation, 0, len(rows))
	for _, row := range rows {
		allocations = append(allocations, usecase.Allocation{
			ID: row.ID, OccurredAt: row.OccurredAt,
			Totals: domain.Totals{Gross: row.GrossAmount, Store: row.StoreShareAmount, Consignor: row.ConsignorShareAmount},
		})
	}
	return allocations, nil
}

func (r repository) CreditBalance(ctx context.Context, partnershipID uuid.UUID) (int64, error) {
	balance, err := r.queries.CreditBalance(ctx, partnershipID)
	if err != nil {
		return 0, fmt.Errorf("credit balance: %w", err)
	}
	return balance, nil
}

func (r repository) NextNumber(ctx context.Context, partnership usecase.Partnership, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: partnership.ConsignorID, Prefix: numberPrefix, At: at, Zone: partnership.StoreZone, Digits: numberDigits})
}

func (r repository) InsertSettlement(ctx context.Context, settlement usecase.SettlementRecord, allocationIDs []uuid.UUID) error {
	bill := settlement.Bill
	err := r.queries.InsertSettlement(ctx, settlementdb.InsertSettlementParams{
		ID: settlement.ID, Number: settlement.Number, PartnershipID: settlement.PartnershipID, ConsignorOrgID: settlement.ConsignorID,
		Kind: settlement.Kind, ParentID: settlement.ParentID, Schedule: settlement.Schedule, PeriodStart: settlement.Period.Start, PeriodEnd: settlement.Period.End, GrossAmount: bill.Gross,
		StoreShareAmount: bill.Store, ConsignorShareAmount: bill.Consignor, CreditApplied: bill.CreditApplied, ChargesTotal: bill.Charges,
		AmountDue: bill.AmountDue, DueDate: settlement.DueDate, IssuedAt: settlement.IssuedAt,
	})
	if err != nil {
		return fmt.Errorf("insert settlement: %w", err)
	}
	if settlement.Status == domain.StatusPaid {
		if err := r.UpdatePaid(ctx, settlement, settlement.IssuedAt); err != nil {
			return err
		}
	}
	if err := r.queries.LinkAllocations(ctx, settlementdb.LinkAllocationsParams{SettlementID: &settlement.ID, Ids: allocationIDs}); err != nil {
		return fmt.Errorf("link allocations: %w", err)
	}
	return nil
}

func (r repository) AddCredit(ctx context.Context, credit usecase.Credit) error {
	err := r.queries.InsertCredit(ctx, settlementdb.InsertCreditParams{
		ID: r.ids.NewID(), PartnershipID: credit.PartnershipID, Kind: credit.Kind, Amount: credit.Amount, SourceID: credit.SourceID, CreatedAt: credit.At,
	})
	if err != nil {
		return fmt.Errorf("insert credit: %w", err)
	}
	return nil
}

func (r repository) LockSettlement(ctx context.Context, settlementID uuid.UUID) (usecase.SettlementRecord, error) {
	row, err := r.queries.LockSettlement(ctx, settlementID)
	if err != nil {
		return usecase.SettlementRecord{}, notFoundOr(err, "lock settlement")
	}
	return settlementOf(row), nil
}

func settlementOf(row settlementdb.Settlement) usecase.SettlementRecord {
	return usecase.SettlementRecord{
		ID: row.ID, Number: row.Number, PartnershipID: row.PartnershipID, ConsignorID: row.ConsignorOrgID, Schedule: row.Schedule,
		Kind: row.Kind, ParentID: row.ParentID, DisputedSince: row.DisputedSince, ExtendedDays: int(row.ExtendedDays),
		Period: domain.Period{Start: row.PeriodStart, End: row.PeriodEnd}, Status: row.Status, PaidTotal: row.PaidTotal,
		DueDate: row.DueDate, IssuedAt: row.IssuedAt, PaidAt: row.PaidAt,
		Bill: domain.Bill{
			Totals:  domain.Totals{Gross: row.GrossAmount, Store: row.StoreShareAmount, Consignor: row.ConsignorShareAmount},
			Charges: row.ChargesTotal, CreditApplied: row.CreditApplied, AmountDue: row.AmountDue,
		},
	}
}

func (r repository) UpdatePaid(ctx context.Context, settlement usecase.SettlementRecord, at time.Time) error {
	var paidAt *time.Time
	if settlement.Status == domain.StatusPaid {
		paidAt = &at
	}
	err := r.queries.UpdateSettlementPaid(ctx, settlementdb.UpdateSettlementPaidParams{
		PaidTotal: settlement.PaidTotal, Status: settlement.Status, PaidAt: paidAt, UpdatedAt: at, ID: settlement.ID,
	})
	if err != nil {
		return fmt.Errorf("update settlement paid: %w", err)
	}
	return nil
}

func (r repository) SchedulePaymentDeemed(ctx context.Context, paymentID uuid.UUID, due time.Time) error {
	return deadline.Schedule(ctx, r.db, deadline.Deadline{
		ID: r.ids.NewID(), SubjectType: SubjectPayment, SubjectID: paymentID, Kind: usecase.DeadlinePaymentDeemed, DueAt: due, CreatedAt: due,
	})
}

func (r repository) CancelPaymentDeemed(ctx context.Context, paymentID uuid.UUID, at time.Time) error {
	return deadline.CancelAll(ctx, r.db, deadline.Subject{Type: SubjectPayment, ID: paymentID}, at)
}

func (r repository) SchedulePeriodic(ctx context.Context, zone string, due time.Time) error {
	return deadline.Schedule(ctx, r.db, deadline.Deadline{
		ID: r.ids.NewID(), SubjectType: SubjectZone, SubjectID: ZoneSubject(zone), Kind: usecase.DeadlinePeriodic, DueAt: due, CreatedAt: due,
	})
}

func (r repository) Notify(ctx context.Context, orgID uuid.UUID, notice usecase.Notice) error {
	return notify.SendToOrganization(ctx, r.db, orgID, notify.Notification{
		ID: r.ids.NewID(), Type: notice.Type, Title: notice.Title, Link: notice.Link, CreatedAt: notice.At,
	})
}
