package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/org/adapter/store/orgdb"
	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
	"github.com/benditandayusaputra/tepati/api/internal/org/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/audit"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/mail"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) InTx(ctx context.Context, fn func(usecase.Repository) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(repository{db: tx, queries: orgdb.New(tx)})
	})
}

func (s *Store) Reader() usecase.Repository {
	return repository{db: s.pool, queries: orgdb.New(s.pool)}
}

type repository struct {
	db      orgdb.DBTX
	queries *orgdb.Queries
}

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return domain.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func (r repository) Province(ctx context.Context, code string) (usecase.Province, error) {
	row, err := r.queries.GetProvince(ctx, code)
	if err != nil {
		return usecase.Province{}, notFoundOr(err, "get province")
	}
	return usecase.Province(row), nil
}

func (r repository) Provinces(ctx context.Context) ([]usecase.Province, error) {
	rows, err := r.queries.ListProvinces(ctx)
	if err != nil {
		return nil, fmt.Errorf("list provinces: %w", err)
	}
	provinces := make([]usecase.Province, 0, len(rows))
	for _, row := range rows {
		provinces = append(provinces, usecase.Province(row))
	}
	return provinces, nil
}

func (r repository) Cities(ctx context.Context, provinceCode string) ([]usecase.City, error) {
	rows, err := r.queries.ListCitiesOfProvince(ctx, provinceCode)
	if err != nil {
		return nil, fmt.Errorf("list cities: %w", err)
	}
	cities := make([]usecase.City, 0, len(rows))
	for _, row := range rows {
		cities = append(cities, usecase.City(row))
	}
	return cities, nil
}

func (r repository) Categories(ctx context.Context) ([]usecase.Category, error) {
	rows, err := r.queries.ListCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	categories := make([]usecase.Category, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, usecase.Category{Code: row.Code, Name: row.Name, IsFood: row.IsFood})
	}
	return categories, nil
}

func (r repository) SlugsLike(ctx context.Context, base string) ([]string, error) {
	return r.queries.ListSlugsLike(ctx, base)
}

func (r repository) CreateOrganization(ctx context.Context, organization usecase.NewOrganization) error {
	base := organization.Base
	err := r.queries.CreateOrganization(ctx, orgdb.CreateOrganizationParams{
		ID: organization.ID, Type: string(organization.Type), Name: base.Name, Slug: organization.Slug,
		Description: base.Description, Whatsapp: base.WhatsApp, Address: base.Address, ProvinceCode: base.ProvinceCode,
		CityCode: base.CityCode, District: base.District, Timezone: organization.Timezone, CreatedAt: organization.At,
	})
	if err != nil {
		return fmt.Errorf("insert organization: %w", err)
	}
	return r.queries.CreateMembership(ctx, orgdb.CreateMembershipParams{
		OrganizationID: organization.ID, UserID: organization.OwnerID, CreatedAt: organization.At,
	})
}

func (r repository) OwnedOrganization(ctx context.Context, userID uuid.UUID) (usecase.Organization, error) {
	row, err := r.queries.GetOwnedOrganization(ctx, userID)
	if err != nil {
		return usecase.Organization{}, notFoundOr(err, "get owned organization")
	}
	organization := usecase.Organization{
		ID: row.ID, Type: domain.Type(row.Type), Slug: row.Slug, Timezone: row.Timezone,
		CityName: row.CityName, ProvinceName: row.ProvinceName, LogoFileID: row.LogoFileID,
		IsListed: row.IsListed, Status: row.Status,
		Base: domain.BaseProfile{
			Name: row.Name, Description: row.Description, WhatsApp: row.Whatsapp, Address: row.Address,
			ProvinceCode: row.ProvinceCode, CityCode: row.CityCode, District: row.District,
		},
	}
	if row.HasLocation {
		organization.Location = &domain.Coordinates{Latitude: row.Latitude, Longitude: row.Longitude}
	}
	return organization, nil
}

func (r repository) UpdateBase(ctx context.Context, update usecase.BaseUpdate) error {
	base := update.Base
	return r.queries.UpdateOrganizationBase(ctx, orgdb.UpdateOrganizationBaseParams{
		ID: update.OrgID, Name: base.Name, Description: base.Description, Whatsapp: base.WhatsApp,
		Address: base.Address, ProvinceCode: base.ProvinceCode, CityCode: base.CityCode, District: base.District,
		Timezone: update.Timezone, UpdatedAt: update.At,
	})
}

func (r repository) SetLocation(ctx context.Context, orgID uuid.UUID, exact, public domain.Coordinates, at time.Time) error {
	return r.queries.SetOrganizationLocation(ctx, orgdb.SetOrganizationLocationParams{
		ID: orgID, Latitude: exact.Latitude, Longitude: exact.Longitude,
		PublicLatitude: public.Latitude, PublicLongitude: public.Longitude, UpdatedAt: at,
	})
}

func (r repository) SetLogo(ctx context.Context, orgID, fileID uuid.UUID, at time.Time) error {
	return r.queries.SetOrganizationLogo(ctx, orgdb.SetOrganizationLogoParams{ID: orgID, LogoFileID: &fileID, UpdatedAt: at})
}

func (r repository) SetListed(ctx context.Context, orgID uuid.UUID, isListed bool, at time.Time) error {
	return r.queries.SetOrganizationListed(ctx, orgdb.SetOrganizationListedParams{ID: orgID, IsListed: isListed, UpdatedAt: at})
}

func (r repository) UserFilePurpose(ctx context.Context, fileID, userID uuid.UUID) (string, error) {
	purpose, err := r.queries.GetUserFilePurpose(ctx, orgdb.GetUserFilePurposeParams{ID: fileID, OwnerUserID: userID})
	if err != nil {
		return "", notFoundOr(err, "get file purpose")
	}
	return purpose, nil
}

func (r repository) OwnerContact(ctx context.Context, orgID uuid.UUID) (usecase.Owner, error) {
	row, err := r.queries.GetOwnerContact(ctx, orgID)
	if err != nil {
		return usecase.Owner{}, notFoundOr(err, "get owner contact")
	}
	return usecase.Owner{UserID: row.ID, Email: row.Email, FullName: row.FullName, IsVerified: row.EmailVerifiedAt != nil || row.IsDemo}, nil
}

func (r repository) ActiveProductCount(ctx context.Context, orgID uuid.UUID) (int, error) {
	count, err := r.queries.CountActiveProducts(ctx, orgID)
	if err != nil {
		return 0, fmt.Errorf("count active products: %w", err)
	}
	return int(count), nil
}

func (r repository) EnqueueEmail(ctx context.Context, email usecase.Email) error {
	return mail.Enqueue(ctx, r.db, mail.Outgoing(email))
}

func (r repository) RecordAudit(ctx context.Context, entry usecase.AuditEntry) error {
	return audit.Record(ctx, r.db, audit.Entry{
		ID: entry.ID, ActorID: entry.ActorID, OrgID: &entry.OrgID, Action: entry.Action,
		EntityType: entry.EntityType, EntityID: entry.EntityID, IP: entry.IP, At: entry.At,
	})
}
