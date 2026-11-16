package testkit

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store/authdb"
	"github.com/benditandayusaputra/tepati/api/internal/org/adapter/store/orgdb"
	"github.com/benditandayusaputra/tepati/api/internal/testhooks/testhooksdb"
)

const (
	SealSeed        = "c2VlZC11amktc2VnZWwtdGVwYXRpLTMyLWJ5dGUhISE="
	PaymentKey      = "a3VuY2ktdWppLXJla2VuaW5nLXRlcGF0aS0zMmJ5dGU="
	CitySemarang    = "33.74"
	CityDenpasar    = "51.71"
	CityJayapura    = "91.71"
	sampleWhatsApp  = "6281234567890"
	samplePassHash  = "hash-uji"
	defaultCutoffAt = 1020
)

type ManualClock struct {
	mu  sync.Mutex
	now time.Time
}

func NewClock(at time.Time) *ManualClock {
	return &ManualClock{now: at}
}

func (m *ManualClock) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.now
}

func (m *ManualClock) Set(at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = at
}

type Seeder struct {
	T    *testing.T
	Pool *pgxpool.Pool
	At   time.Time
}

func (s Seeder) User(fullName string) uuid.UUID {
	s.T.Helper()
	id := uuid.New()
	ctx := context.Background()
	queries := authdb.New(s.Pool)
	err := queries.CreateUser(ctx, authdb.CreateUserParams{
		ID: id, Email: "uji-" + id.String() + "@contoh.id", PasswordHash: samplePassHash, FullName: fullName,
		Whatsapp: sampleWhatsApp, AgeConfirmedAt: s.At, PrivacyAcceptedAt: s.At, CreatedAt: s.At,
	})
	if err == nil {
		err = queries.MarkEmailVerified(ctx, authdb.MarkEmailVerifiedParams{ID: id, VerifiedAt: &s.At})
	}
	if err != nil {
		s.T.Fatalf("seed user: %v", err)
	}
	return id
}

type Organization struct {
	Owner    uuid.UUID
	Type     string
	Name     string
	CityCode string
}

func (s Seeder) Organization(spec Organization) uuid.UUID {
	s.T.Helper()
	ctx := context.Background()
	queries := orgdb.New(s.Pool)
	city, err := queries.GetCity(ctx, spec.CityCode)
	if err != nil {
		s.T.Fatalf("seed organization city: %v", err)
	}
	province, err := queries.GetProvince(ctx, city.ProvinceCode)
	if err != nil {
		s.T.Fatalf("seed organization province: %v", err)
	}
	id := uuid.New()
	err = queries.CreateOrganization(ctx, orgdb.CreateOrganizationParams{
		ID: id, Type: spec.Type, Name: spec.Name, Slug: "uji-" + id.String(), Description: "Usaha contoh.",
		Whatsapp: sampleWhatsApp, Address: "Jl. Contoh No. 1", ProvinceCode: province.Code, CityCode: city.Code,
		District: "Kecamatan Contoh", Timezone: province.Timezone, CreatedAt: s.At,
	})
	if err == nil {
		err = queries.CreateMembership(ctx, orgdb.CreateMembershipParams{OrganizationID: id, UserID: spec.Owner, CreatedAt: s.At})
	}
	if err != nil {
		s.T.Fatalf("seed organization: %v", err)
	}
	return id
}

type Partnership struct {
	StoreID       uuid.UUID
	ConsignorID   uuid.UUID
	CutoffDays    int32
	CutoffMinutes int32
}

func (s Seeder) Partnership(spec Partnership) uuid.UUID {
	s.T.Helper()
	if spec.CutoffDays == 0 {
		spec.CutoffDays, spec.CutoffMinutes = 1, defaultCutoffAt
	}
	ctx := context.Background()
	queries := testhooksdb.New(s.Pool)
	id := uuid.New()
	err := queries.InsertPartnership(ctx, testhooksdb.InsertPartnershipParams{
		ID: id, ConsignorOrgID: spec.ConsignorID, StoreOrgID: spec.StoreID, CreatedAt: s.At,
	})
	if err == nil {
		err = queries.InsertAgreement(ctx, testhooksdb.InsertAgreementParams{
			ID: uuid.New(), PartnershipID: id, NoticeCutoffDays: spec.CutoffDays, NoticeCutoffTime: spec.CutoffMinutes, CreatedAt: s.At,
		})
	}
	if err != nil {
		s.T.Fatalf("seed partnership: %v", err)
	}
	return id
}
