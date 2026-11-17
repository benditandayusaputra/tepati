package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/store/jastipdb"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
)

const (
	subjectOrder = "JASTIP_ORDER"
	numberDigits = 4
	shippingNone = "NONE"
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

func (s *Store) repository(db jastipdb.DBTX) repository {
	return repository{db: db, queries: jastipdb.New(db), ids: s.ids}
}

type repository struct {
	db      jastipdb.DBTX
	queries *jastipdb.Queries
	ids     IDGenerator
}

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return kernel.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func wrap(err error, action string) error {
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

func (r repository) OwnedOrganization(ctx context.Context, userID uuid.UUID) (usecase.Organization, error) {
	row, err := r.queries.GetOwnedOrganization(ctx, userID)
	if err != nil {
		return usecase.Organization{}, notFoundOr(err, "get owned organization")
	}
	zone, err := time.LoadLocation(row.Timezone)
	return usecase.Organization{ID: row.ID, Type: row.Type, Name: row.Name, Zone: zone}, wrap(err, "load zone")
}

func (r repository) Standing(ctx context.Context, orgID uuid.UUID) (usecase.Standing, error) {
	row, err := r.queries.JastiperStanding(ctx, orgID)
	if err != nil {
		return usecase.Standing{}, notFoundOr(err, "get jastiper standing")
	}
	return usecase.Standing{Tier: int(row.Tier), FrozenAt: row.FrozenAt}, nil
}

func (r repository) Freeze(ctx context.Context, orgID uuid.UUID, reason string, at time.Time) error {
	return wrap(r.queries.FreezeJastiper(ctx, jastipdb.FreezeJastiperParams{OrganizationID: orgID, At: at, Reason: &reason}), "freeze jastiper")
}

func (r repository) Unfreeze(ctx context.Context, orgID uuid.UUID, at time.Time) error {
	return wrap(r.queries.UnfreezeJastiper(ctx, jastipdb.UnfreezeJastiperParams{OrganizationID: orgID, At: at}), "unfreeze jastiper")
}

func (r repository) InsertSession(ctx context.Context, session usecase.Session) error {
	terms := session.Terms
	shipping := terms.ShippingModel
	if session.Handover == domain.HandMeetup {
		shipping = shippingNone
	}
	err := r.queries.InsertSession(ctx, jastipdb.InsertSessionParams{
		ID: session.ID, JastiperOrgID: session.JastiperID, Code: session.Code, Title: session.Title, Description: session.Description,
		Timezone: session.Zone.String(), OrderDeadline: session.OrderDeadline, ShopStart: session.ShopStart, ShopEnd: session.ShopEnd,
		ArriveFrom: session.ArriveFrom, ArriveTo: session.ArriveTo, Handover: session.Handover, ShippingModel: shipping,
		ShippingFlat: terms.ShippingFlat, ShippingEstimate: terms.ShippingEstimate, ShippingCap: terms.ShippingCap,
		FeeModel: terms.FeeModel, FeeBps: int32OrZero(terms.FeeBPS), FeePerUnit: terms.FeePerUnit, FeeMinimum: terms.FeeMinimum,
		Schemes: session.Schemes, DepositBps: int32OrZero(terms.DepositBPS), ApprovalMinutes: int32OrZero(int64(session.ApprovalMinutes)),
		CompensationBps: int32OrZero(terms.CompensationBPS), OrderQuota: int32OrZero(int64(session.OrderQuota)),
		UnitQuota: int32OrZero(int64(session.UnitQuota)), CreatedAt: session.CreatedAt,
	})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("title", "SESSION_INVALID")
	}
	return wrap(err, "insert session")
}

func int32OrZero(value int64) int32 {
	converted, err := database.Int32(int(value))
	if err != nil {
		return 0
	}
	return converted
}

func (r repository) OpenSession(ctx context.Context, sessionID, documentID uuid.UUID, at time.Time) error {
	return wrap(r.queries.OpenSession(ctx, jastipdb.OpenSessionParams{ID: sessionID, TermsDocumentID: &documentID, UpdatedAt: at}), "open session")
}

func sessionOf(row jastipdb.JastipSession, jastiperName string) (usecase.Session, error) {
	zone, err := time.LoadLocation(row.Timezone)
	if err != nil {
		return usecase.Session{}, fmt.Errorf("load zone: %w", err)
	}
	return usecase.Session{
		ID: row.ID, JastiperID: row.JastiperOrgID, JastiperName: jastiperName, Code: row.Code, Title: row.Title,
		Description: row.Description, Zone: zone, OrderDeadline: row.OrderDeadline, ShopStart: row.ShopStart, ShopEnd: row.ShopEnd,
		ArriveFrom: row.ArriveFrom, ArriveTo: row.ArriveTo, Handover: row.Handover, Schemes: row.Schemes,
		Terms: domain.Terms{
			FeeModel: row.FeeModel, FeeBPS: int64(row.FeeBps), FeePerUnit: row.FeePerUnit, FeeMinimum: row.FeeMinimum,
			ShippingModel: row.ShippingModel, ShippingFlat: row.ShippingFlat, ShippingEstimate: row.ShippingEstimate,
			ShippingCap: row.ShippingCap, DepositBPS: int64(row.DepositBps), CompensationBPS: int64(row.CompensationBps),
		},
		ApprovalMinutes: int(row.ApprovalMinutes), OrderQuota: int(row.OrderQuota), UnitQuota: int(row.UnitQuota),
		Status: row.Status, CreatedAt: row.CreatedAt,
	}, nil
}

func (r repository) Session(ctx context.Context, sessionID uuid.UUID) (usecase.Session, error) {
	row, err := r.queries.GetSession(ctx, sessionID)
	if err != nil {
		return usecase.Session{}, notFoundOr(err, "get session")
	}
	return sessionOf(row.JastipSession, row.JastiperName)
}

func (r repository) SessionByCode(ctx context.Context, code string) (usecase.Session, error) {
	row, err := r.queries.GetSessionByCode(ctx, code)
	if err != nil {
		return usecase.Session{}, notFoundOr(err, "get session by code")
	}
	return sessionOf(row.JastipSession, row.JastiperName)
}

func (r repository) LockSession(ctx context.Context, sessionID uuid.UUID) (usecase.Session, error) {
	row, err := r.queries.LockSession(ctx, sessionID)
	if err != nil {
		return usecase.Session{}, notFoundOr(err, "lock session")
	}
	return sessionOf(row.JastipSession, row.JastiperName)
}

func (r repository) SessionsOf(ctx context.Context, orgID uuid.UUID) ([]usecase.Session, error) {
	rows, err := r.queries.SessionsOf(ctx, orgID)
	if err != nil {
		return nil, wrap(err, "list sessions")
	}
	sessions := make([]usecase.Session, 0, len(rows))
	for _, row := range rows {
		session, err := sessionOf(row.JastipSession, row.JastiperName)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}

func (r repository) InsertItem(ctx context.Context, item usecase.Item) error {
	err := r.queries.InsertCatalogItem(ctx, jastipdb.InsertCatalogItemParams{
		ID: item.ID, SessionID: item.SessionID, Name: item.Name, Place: item.Place, Estimate: item.Estimate,
		PerBuyerLimit: int32OrZero(int64(item.PerBuyerLimit)), CreatedAt: item.CreatedAt,
	})
	if database.IsCheckViolation(err) {
		return kernel.Invalid("name", "ITEM_INVALID")
	}
	return wrap(err, "insert catalog item")
}

func (r repository) Items(ctx context.Context, sessionID uuid.UUID) ([]usecase.Item, error) {
	rows, err := r.queries.CatalogItems(ctx, sessionID)
	items := make([]usecase.Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, usecase.Item{ID: row.ID, SessionID: sessionID, Name: row.Name, Place: row.Place, Estimate: row.Estimate, PerBuyerLimit: int(row.PerBuyerLimit)})
	}
	return items, wrap(err, "list catalog items")
}

func (r repository) QuotaUsage(ctx context.Context, sessionID uuid.UUID) (int, int, error) {
	row, err := r.queries.QuotaUsage(ctx, sessionID)
	return int(row.Orders), int(row.Units), wrap(err, "quota usage")
}

func (r repository) HeldFunds(ctx context.Context, orgID uuid.UUID) (int64, error) {
	held, err := r.queries.HeldFunds(ctx, orgID)
	return held, wrap(err, "held funds")
}

func (r repository) OverdueRefunds(ctx context.Context, orgID uuid.UUID) (int, error) {
	count, err := r.queries.OverdueRefunds(ctx, orgID)
	return int(count), wrap(err, "overdue refunds")
}

func (r repository) ScheduleDeadline(ctx context.Context, kind string, subjectID uuid.UUID, due time.Time) error {
	return deadline.Schedule(ctx, r.db, deadline.Deadline{ID: r.ids.NewID(), SubjectType: subjectOrder, SubjectID: subjectID, Kind: kind, DueAt: due, CreatedAt: due})
}

func (r repository) Notify(ctx context.Context, notice usecase.Notice) error {
	urgency := notify.UrgencyNormal
	if notice.IsUrgent {
		urgency = notify.UrgencyUrgent
	}
	message := notify.Notification{ID: r.ids.NewID(), Type: notice.Type, Urgency: urgency, Title: notice.Title, Link: notice.Link, CreatedAt: notice.CreatedAt}
	if notice.OrgID != nil {
		return notify.SendToOrganization(ctx, r.db, *notice.OrgID, message)
	}
	return notify.Send(ctx, r.db, *notice.UserID, message)
}

func (r repository) NextNumber(ctx context.Context, prefix string, session usecase.Session, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: session.JastiperID, Prefix: prefix, At: at, Zone: session.Zone, Digits: numberDigits})
}
