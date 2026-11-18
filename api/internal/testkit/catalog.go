package testkit

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/document/adapter/pdfrender"
	documentstore "github.com/benditandayusaputra/tepati/api/internal/document/adapter/store"
	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/files"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/random"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
	"github.com/benditandayusaputra/tepati/api/internal/testhooks/testhooksdb"
)

const AppBaseURL = "http://localhost:4173"

func NewDocuments(t *testing.T, pool *pgxpool.Pool, clock documentusecase.Clock) *documentusecase.Service {
	t.Helper()
	keyring, err := seal.NewKeyring(SealSeed)
	if err != nil {
		t.Fatal(err)
	}
	storage, err := files.NewDiskStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store, err := documentstore.New(pool, seal.NewWriter(keyring, idgen.UUIDv7{}), storage)
	if err != nil {
		t.Fatal(err)
	}
	return &documentusecase.Service{
		Store: store, Clock: clock, IDs: idgen.UUIDv7{}, Random: random.Source{}, Hasher: documentstore.CanonicalHasher{},
		Renderer: pdfrender.Renderer{}, AppBaseURL: AppBaseURL,
		Seals: seal.NewChecker(pool, keyring.PublicKeys(), slog.New(slog.NewTextHandler(io.Discard, nil))),
	}
}

func NewSealWriter(t *testing.T) seal.Writer {
	t.Helper()
	keyring, err := seal.NewKeyring(SealSeed)
	if err != nil {
		t.Fatal(err)
	}
	return seal.NewWriter(keyring, idgen.UUIDv7{})
}

type Product struct {
	ConsignorID   uuid.UUID
	Name          string
	SKU           string
	Category      string
	ShelfLifeDays int32
}

func (s Seeder) Product(spec Product) uuid.UUID {
	s.T.Helper()
	if spec.Category == "" {
		spec.Category = "ROTI_KUE_BASAH"
	}
	id := uuid.New()
	err := testhooksdb.New(s.Pool).InsertProduct(context.Background(), testhooksdb.InsertProductParams{
		ID: id, ConsignorOrgID: spec.ConsignorID, Sku: spec.SKU, Name: spec.Name, CategoryCode: spec.Category, Unit: "bungkus",
		ShelfLifeDays: &spec.ShelfLifeDays, IsPerishable: spec.ShelfLifeDays <= 3, CreatedAt: s.At,
	})
	if err != nil {
		s.T.Fatalf("seed product: %v", err)
	}
	return id
}

type Term struct {
	ProductID     uuid.UUID
	Model         string
	RetailPrice   int64
	DepositPrice  int64
	CommissionBPS int32
}

func (s Seeder) DailySchedule(partnershipID uuid.UUID, cutoffMinute int32) {
	s.T.Helper()
	params := testhooksdb.SetDailyScheduleParams{SettlementCutoffMinute: &cutoffMinute, PartnershipID: partnershipID}
	if err := testhooksdb.New(s.Pool).SetDailySchedule(context.Background(), params); err != nil {
		s.T.Fatalf("seed daily schedule: %v", err)
	}
}

func (s Seeder) Terms(partnershipID uuid.UUID, schedule string, terms ...Term) uuid.UUID {
	s.T.Helper()
	ctx := context.Background()
	queries := testhooksdb.New(s.Pool)
	agreementID, err := queries.ActiveAgreementID(ctx, partnershipID)
	if err == nil {
		err = queries.SetAgreementSchedule(ctx, testhooksdb.SetAgreementScheduleParams{SettlementSchedule: schedule, PartnershipID: partnershipID})
	}
	for _, term := range terms {
		if err != nil {
			break
		}
		params := testhooksdb.InsertAgreementItemParams{
			ID: uuid.New(), AgreementID: agreementID, ProductID: term.ProductID, PricingModel: term.Model, RetailPrice: term.RetailPrice,
		}
		if term.Model == "COMMISSION" {
			params.CommissionBps = &term.CommissionBPS
		} else {
			params.DepositPrice = &term.DepositPrice
		}
		err = queries.InsertAgreementItem(ctx, params)
	}
	if err != nil {
		s.T.Fatalf("seed terms: %v", err)
	}
	return agreementID
}

type ListedStore struct {
	ID        uuid.UUID
	Kind      string
	Latitude  float64
	Longitude float64
	Category  string
}

func (s Seeder) ListStore(spec ListedStore) {
	s.T.Helper()
	ctx := context.Background()
	queries := testhooksdb.New(s.Pool)
	err := queries.InsertStoreProfile(ctx, testhooksdb.InsertStoreProfileParams{OrganizationID: spec.ID, StoreKind: &spec.Kind, UpdatedAt: s.At})
	if err == nil && spec.Category != "" {
		err = queries.InsertStoreCategory(ctx, testhooksdb.InsertStoreCategoryParams{OrganizationID: spec.ID, CategoryCode: spec.Category})
	}
	if err == nil {
		err = queries.SetOrganizationLocation(ctx, testhooksdb.SetOrganizationLocationParams{
			Longitude: spec.Longitude, Latitude: spec.Latitude, IsListed: true, ID: spec.ID,
		})
	}
	if err != nil {
		s.T.Fatalf("seed listed store: %v", err)
	}
}

func (s Seeder) PlaceOrganization(id uuid.UUID, latitude, longitude float64) {
	s.T.Helper()
	err := testhooksdb.New(s.Pool).SetOrganizationLocation(context.Background(), testhooksdb.SetOrganizationLocationParams{
		Longitude: longitude, Latitude: latitude, IsListed: true, ID: id,
	})
	if err != nil {
		s.T.Fatalf("seed organization location: %v", err)
	}
}
