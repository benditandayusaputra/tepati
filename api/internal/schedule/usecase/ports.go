package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, repo Repository) error) error
	Reader() Repository
}

type Repository interface {
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (OrganizationRef, error)
	Organization(ctx context.Context, orgID uuid.UUID) (OrganizationRef, error)
	OrganizationBySlug(ctx context.Context, slug string) (OrganizationRef, error)
	UserCanViewStore(ctx context.Context, userID, storeID uuid.UUID) (bool, error)
	HoursRepository
	ClosureRepository
}

type HoursRepository interface {
	HoursVersions(ctx context.Context, orgID uuid.UUID) ([]HoursVersion, error)
	InsertHours(ctx context.Context, orgID uuid.UUID, version HoursVersion, at time.Time) error
}

type ClosureRepository interface {
	NextClosureNumber(ctx context.Context, store OrganizationRef, at time.Time) (string, error)
	InsertClosure(ctx context.Context, closure ClosureRecord) error
	Closure(ctx context.Context, orgID, closureID uuid.UUID) (ClosureRecord, error)
	EffectiveClosures(ctx context.Context, orgID uuid.UUID, from, to time.Time) ([]ClosureRecord, error)
	ActivePartnerships(ctx context.Context, storeID uuid.UUID) ([]PartnershipNotice, error)
	InsertClosureStatus(ctx context.Context, closureID uuid.UUID, status PartnerTimeliness) error
	ClosureStatuses(ctx context.Context, closureID uuid.UUID) ([]PartnerTimeliness, error)
	AppendSeal(ctx context.Context, seal SealInput) error
	RecordAudit(ctx context.Context, entry AuditEntry) error
}

type ClosureFollower interface {
	AfterClosure(ctx context.Context, event ClosureEvent) error
}

type ClosureEvent struct {
	StoreID        uuid.UUID
	StoreName      string
	ClosureID      uuid.UUID
	Number         string
	StartsAt       time.Time
	EndsAt         time.Time
	IsCancellation bool
}

type Actor struct {
	UserID uuid.UUID
	IP     string
}

type OrganizationRef struct {
	ID       uuid.UUID
	Type     string
	Name     string
	Timezone *time.Location
}

type HoursVersion struct {
	Version       int
	EffectiveFrom time.Time
	Weekly        domain.WeeklyHours
}

type ClosureRecord struct {
	ID           uuid.UUID
	Number       string
	OrgID        uuid.UUID
	Kind         domain.ClosureKind
	StartsAt     time.Time
	EndsAt       time.Time
	Reason       string
	PickupUntil  *time.Time
	SupersedesID *uuid.UUID
	CancelledAt  *time.Time
	AnnouncedAt  time.Time
	AnnouncedBy  uuid.UUID
	IsSuperseded bool
}

func (c ClosureRecord) span() domain.Closure {
	return domain.Closure{Kind: c.Kind, StartsAt: c.StartsAt, EndsAt: c.EndsAt}
}

type PartnershipNotice struct {
	PartnershipID uuid.UUID
	Cutoff        domain.NoticeCutoff
}

type PartnerTimeliness struct {
	PartnershipID uuid.UUID
	ConsignorName string
	Timeliness    domain.Timeliness
}

type SealInput struct {
	PartnershipID uuid.UUID
	EventType     string
	EntityID      uuid.UUID
	EntityNumber  string
	Content       map[string]any
	ActorUserID   uuid.UUID
	ActorOrgID    uuid.UUID
	At            time.Time
}

type AuditEntry struct {
	ID         uuid.UUID
	ActorID    uuid.UUID
	OrgID      uuid.UUID
	Action     string
	EntityType string
	EntityID   uuid.UUID
	IP         string
	At         time.Time
}
