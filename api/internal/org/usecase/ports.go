package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type AccountCipher interface {
	Seal(plain string) []byte
	Open(sealed []byte) (string, error)
}

type MailWaker interface {
	Wake()
}

type Store interface {
	InTx(ctx context.Context, fn func(Repository) error) error
	Reader() Repository
}

type Repository interface {
	RegionRepository
	OrganizationRepository
	ProfileRepository
	PaymentRepository
	Recorder
}

type RegionRepository interface {
	Province(ctx context.Context, code string) (Province, error)
	Provinces(ctx context.Context) ([]Province, error)
	Cities(ctx context.Context, provinceCode string) ([]City, error)
	Categories(ctx context.Context) ([]Category, error)
}

type OrganizationRepository interface {
	SlugsLike(ctx context.Context, base string) ([]string, error)
	CreateOrganization(ctx context.Context, organization NewOrganization) error
	OwnedOrganization(ctx context.Context, userID uuid.UUID) (Organization, error)
	UpdateBase(ctx context.Context, update BaseUpdate) error
	SetLocation(ctx context.Context, orgID uuid.UUID, exact, public domain.Coordinates, at time.Time) error
	SetLogo(ctx context.Context, orgID, fileID uuid.UUID, at time.Time) error
	SetListed(ctx context.Context, orgID uuid.UUID, isListed bool, at time.Time) error
	UserFilePurpose(ctx context.Context, fileID, userID uuid.UUID) (string, error)
	OwnerContact(ctx context.Context, orgID uuid.UUID) (Owner, error)
	ActiveProductCount(ctx context.Context, orgID uuid.UUID) (int, error)
}

type ProfileRepository interface {
	SaveStoreProfile(ctx context.Context, orgID uuid.UUID, profile domain.StoreProfile, at time.Time) error
	StoreProfile(ctx context.Context, orgID uuid.UUID) (*domain.StoreProfile, error)
	SaveConsignorProfile(ctx context.Context, orgID uuid.UUID, profile domain.ConsignorProfile, at time.Time) error
	ConsignorProfile(ctx context.Context, orgID uuid.UUID) (*domain.ConsignorProfile, error)
	SaveJastiperProfile(ctx context.Context, orgID uuid.UUID, profile domain.JastiperProfile, at time.Time) error
	JastiperProfile(ctx context.Context, orgID uuid.UUID) (*domain.JastiperProfile, error)
	Photos(ctx context.Context, orgID uuid.UUID) ([]uuid.UUID, error)
	AddPhoto(ctx context.Context, orgID, fileID uuid.UUID, position int, at time.Time) error
	RemovePhoto(ctx context.Context, orgID, fileID uuid.UUID) error
}

type PaymentRepository interface {
	AddPaymentMethod(ctx context.Context, method PaymentMethodRecord) error
	PaymentMethods(ctx context.Context, orgID uuid.UUID) ([]PaymentMethodRecord, error)
	DeactivatePaymentMethod(ctx context.Context, orgID, methodID uuid.UUID) error
}

type Recorder interface {
	EnqueueEmail(ctx context.Context, email Email) error
	RecordAudit(ctx context.Context, entry AuditEntry) error
}

type Actor struct {
	UserID         uuid.UUID
	IsVerified     bool
	HasFreshStepUp bool
	IP             string
}

type Province struct {
	Code     string
	Name     string
	Timezone string
}

type City struct {
	Code         string
	ProvinceCode string
	Name         string
}

type Category struct {
	Code   string
	Name   string
	IsFood bool
}

type NewOrganization struct {
	ID       uuid.UUID
	OwnerID  uuid.UUID
	Type     domain.Type
	Slug     string
	Base     domain.BaseProfile
	Timezone string
	At       time.Time
}

type BaseUpdate struct {
	OrgID    uuid.UUID
	Base     domain.BaseProfile
	Timezone string
	At       time.Time
}

type Organization struct {
	ID           uuid.UUID
	Type         domain.Type
	Slug         string
	Base         domain.BaseProfile
	Timezone     string
	CityName     string
	ProvinceName string
	Location     *domain.Coordinates
	LogoFileID   *uuid.UUID
	IsListed     bool
	Status       string
}

type Owner struct {
	UserID     uuid.UUID
	Email      string
	FullName   string
	IsVerified bool
}

type PaymentMethodRecord struct {
	ID            uuid.UUID
	OrgID         uuid.UUID
	Kind          domain.PaymentMethodKind
	BankName      string
	SealedAccount []byte
	AccountHolder string
	QRISFileID    *uuid.UUID
	Note          string
	ChangedAt     time.Time
	CoolingUntil  *time.Time
}

type Email struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	To       string
	Template string
	Payload  map[string]string
	At       time.Time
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
