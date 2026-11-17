package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/delivery/adapter/store/deliverydb"
	"github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
	"github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
)

const (
	planPrefix        = "RA"
	planDigits        = 4
	overlapConstraint = "delivery_plans_no_overlap"
	standingDayKey    = "delivery_plans_standing_day_key"
)

type IDGenerator interface {
	NewID() uuid.UUID
}

type Store struct {
	pool   *pgxpool.Pool
	sealer seal.Writer
	ids    IDGenerator
}

func New(pool *pgxpool.Pool, sealer seal.Writer, ids IDGenerator) *Store {
	return &Store{pool: pool, sealer: sealer, ids: ids}
}

func (s *Store) InTx(ctx context.Context, fn func(context.Context, usecase.Repository) error) error {
	return database.InTx(ctx, s.pool, func(txCtx context.Context, tx pgx.Tx) error {
		return fn(txCtx, s.repository(tx))
	})
}

func (s *Store) Reader() usecase.Repository {
	return s.repository(s.pool)
}

func (s *Store) repository(db deliverydb.DBTX) repository {
	return repository{db: db, queries: deliverydb.New(db), sealer: s.sealer, ids: s.ids}
}

type repository struct {
	db      deliverydb.DBTX
	queries *deliverydb.Queries
	sealer  seal.Writer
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

func (r repository) LockPartnership(ctx context.Context, partnershipID uuid.UUID) (usecase.Partnership, error) {
	row, err := r.queries.LockPartnership(ctx, partnershipID)
	if err != nil {
		return usecase.Partnership{}, notFoundOr(err, "lock partnership")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.Partnership{}, fmt.Errorf("load store zone: %w", err)
	}
	partnership := usecase.Partnership{
		ID: row.ID, Status: row.Status, ConsignorID: row.ConsignorOrgID, StoreID: row.StoreOrgID, ConsignorName: row.ConsignorName,
		StoreName: row.StoreName, Zone: zone, FailedFee: row.FailedDeliveryFee,
		Cutoff: domain.Cutoff{DaysBefore: int(row.NoticeCutoffDays), Minute: int(row.NoticeCutoffTime)},
		Standing: usecase.Standing{
			Weekdays: ints(row.StandingWeekdays), StartMinute: database.OptionalInt(row.StandingWindowStart),
			EndMinute: database.OptionalInt(row.StandingWindowEnd),
		},
	}
	if row.HasLocation {
		partnership.StoreLocation = &kernel.Point{Latitude: row.StoreLatitude, Longitude: row.StoreLongitude}
	}
	return partnership, nil
}

func ints(values []int32) []int {
	converted := make([]int, 0, len(values))
	for _, value := range values {
		converted = append(converted, int(value))
	}
	return converted
}

func (r repository) NextNumber(ctx context.Context, partnership usecase.Partnership, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: partnership.ConsignorID, Prefix: planPrefix, At: at, Zone: partnership.Zone, Digits: planDigits})
}

func (r repository) InsertPlan(ctx context.Context, plan usecase.Plan) error {
	err := r.queries.InsertPlan(ctx, deliverydb.InsertPlanParams{
		ID: plan.ID, Number: plan.Number, PartnershipID: plan.PartnershipID, ConsignorOrgID: plan.ConsignorID, StoreOrgID: plan.StoreID,
		Source: plan.Source, Status: plan.Status, WindowStart: plan.Window.Start, WindowEnd: plan.Window.End,
		ExpectedItems: plan.ExpectedItems, Note: plan.Note, AnswerBy: plan.AnswerBy, CreatedBy: plan.CreatedBy, CreatedAt: plan.CreatedAt,
	})
	switch {
	case err == nil:
		return nil
	case database.IsExclusionViolation(err, overlapConstraint), database.IsUniqueViolation(err, standingDayKey):
		return domain.ErrOverlap
	default:
		return fmt.Errorf("insert delivery plan: %w", err)
	}
}

func (r repository) PlanPartnership(ctx context.Context, planID uuid.UUID) (uuid.UUID, error) {
	id, err := r.queries.GetPlanPartnership(ctx, planID)
	if err != nil {
		return uuid.Nil, notFoundOr(err, "get plan partnership")
	}
	return id, nil
}

func (r repository) LockPlan(ctx context.Context, planID uuid.UUID) (usecase.Plan, error) {
	row, err := r.queries.LockPlan(ctx, planID)
	if err != nil {
		return usecase.Plan{}, notFoundOr(err, "lock delivery plan")
	}
	partnership, err := r.LockPartnership(ctx, row.PartnershipID)
	if err != nil {
		return usecase.Plan{}, err
	}
	return planOf(row, names{consignor: partnership.ConsignorName, store: partnership.StoreName, zone: partnership.Zone}), nil
}

type names struct {
	consignor, store string
	zone             *time.Location
}

func planOf(row deliverydb.DeliveryPlan, n names) usecase.Plan {
	plan := usecase.Plan{
		ID: row.ID, Number: row.Number, PartnershipID: row.PartnershipID, ConsignorID: row.ConsignorOrgID, StoreID: row.StoreOrgID,
		ConsignorName: n.consignor, StoreName: n.store, Zone: n.zone, Source: row.Source, Status: row.Status,
		Window: domain.Window{Start: row.WindowStart, End: row.WindowEnd}, ExpectedItems: row.ExpectedItems, Note: row.Note,
		AnswerBy: row.AnswerBy, DeclineReason: row.DeclineReason, CancelReason: row.CancelReason, IsShortNotice: row.IsShortNotice,
		IsLate: row.IsLate, ClosureID: row.ClosureID, DropID: row.DropID, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt,
	}
	if row.ProposedStart != nil && row.ProposedEnd != nil {
		plan.Proposed = &domain.Window{Start: *row.ProposedStart, End: *row.ProposedEnd}
	}
	return plan
}

func (r repository) UpdatePlan(ctx context.Context, plan usecase.Plan, at time.Time) error {
	params := deliverydb.UpdatePlanParams{
		ID: plan.ID, Status: plan.Status, WindowStart: plan.Window.Start, WindowEnd: plan.Window.End, AnswerBy: plan.AnswerBy,
		DeclineReason: plan.DeclineReason, CancelReason: plan.CancelReason, IsShortNotice: plan.IsShortNotice, IsLate: plan.IsLate,
		ClosureID: plan.ClosureID, DropID: plan.DropID, UpdatedAt: at,
	}
	if plan.Proposed != nil {
		params.ProposedStart, params.ProposedEnd = &plan.Proposed.Start, &plan.Proposed.End
	}
	if err := r.queries.UpdatePlan(ctx, params); err != nil {
		if database.IsExclusionViolation(err, overlapConstraint) {
			return domain.ErrOverlap
		}
		return fmt.Errorf("update delivery plan: %w", err)
	}
	return nil
}

func (r repository) PlansDuring(ctx context.Context, storeID uuid.UUID, window domain.Window) ([]uuid.UUID, error) {
	ids, err := r.queries.PlansDuringClosure(ctx, deliverydb.PlansDuringClosureParams{StoreOrgID: storeID, FromAt: window.Start, UntilAt: window.End})
	if err != nil {
		return nil, fmt.Errorf("list plans during closure: %w", err)
	}
	return ids, nil
}

func (r repository) PlanForArrival(ctx context.Context, partnershipID uuid.UUID, day domain.Window) (*uuid.UUID, error) {
	id, err := r.queries.PlanForArrival(ctx, deliverydb.PlanForArrivalParams{PartnershipID: partnershipID, DayStart: day.Start, DayEnd: day.End})
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find plan for arrival: %w", err)
	}
	return &id, nil
}

func (r repository) HasArrivalIn(ctx context.Context, partnershipID uuid.UUID, window domain.Window) (bool, error) {
	start, end := window.Start, window.End.Add(domain.NoShowAfter)
	exists, err := r.queries.ArrivedDropsInWindow(ctx, deliverydb.ArrivedDropsInWindowParams{PartnershipID: partnershipID, FromAt: &start, UntilAt: &end})
	if err != nil {
		return false, fmt.Errorf("check arrivals: %w", err)
	}
	return exists, nil
}

func (r repository) StandingPartnerships(ctx context.Context, zone string) ([]uuid.UUID, error) {
	ids, err := r.queries.StandingPartnerships(ctx, zone)
	if err != nil {
		return nil, fmt.Errorf("list standing partnerships: %w", err)
	}
	return ids, nil
}

func (r repository) ActiveConsignors(ctx context.Context, storeID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := r.queries.ActiveConsignors(ctx, storeID)
	if err != nil {
		return nil, fmt.Errorf("list active consignors: %w", err)
	}
	return ids, nil
}
