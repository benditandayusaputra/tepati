//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/org/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
	"github.com/benditandayusaputra/tepati/api/internal/org/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/mail/maildb"
	"github.com/benditandayusaputra/tepati/api/internal/platform/random"
	"github.com/benditandayusaputra/tepati/api/internal/platform/secretbox"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

type silentMail struct{}

func (silentMail) Wake() {}

type orgHarness struct {
	t       *testing.T
	ctx     context.Context
	pool    *pgxpool.Pool
	clock   *testkit.ManualClock
	seed    testkit.Seeder
	service *usecase.Service
}

func newOrgHarness(t *testing.T) *orgHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	at := time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC)
	cipher, err := secretbox.New(testkit.PaymentKey, random.Source{})
	if err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(at)
	service := usecase.NewService(usecase.Dependencies{
		Store: store.New(pool), Clock: clock, IDs: idgen.UUIDv7{}, Cipher: cipher, Mail: silentMail{},
		AppBaseURL: "http://localhost:4173",
	})
	return &orgHarness{
		t: t, ctx: context.Background(), pool: pool, clock: clock,
		seed: testkit.Seeder{T: t, Pool: pool, At: at}, service: service,
	}
}

func (h *orgHarness) owner(name string) usecase.Actor {
	return usecase.Actor{UserID: h.seed.User(name), IsVerified: true, IP: "203.0.113.7"}
}

func sampleBase(name, cityCode string) domain.BaseProfile {
	return domain.BaseProfile{
		Name: name, Description: "Usaha contoh untuk uji.", WhatsApp: "081234567890",
		Address: "Jl. Contoh No. 1", ProvinceCode: cityCode[:2], CityCode: cityCode, District: "Kecamatan Contoh",
	}
}

func (h *orgHarness) create(actor usecase.Actor, orgType domain.Type, name, cityCode string) usecase.Organization {
	h.t.Helper()
	created, err := h.service.Create(h.ctx, actor, usecase.CreateInput{Type: orgType, Base: sampleBase(name, cityCode)})
	if err != nil {
		h.t.Fatalf("create organization: %v", err)
	}
	return created
}

func TestBR_ORG_01_OneAccountOwnsOneBusiness(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	h.create(actor, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	_, err := h.service.Create(h.ctx, actor, usecase.CreateInput{Type: domain.TypeConsignor, Base: sampleBase("Kue Sari", testkit.CitySemarang)})
	if !errors.Is(err, domain.ErrAlreadyOwnsBusiness) {
		t.Fatalf("want ErrAlreadyOwnsBusiness, got %v", err)
	}
}

func TestBR_ORG_02_SlugClashGetsSuffix(t *testing.T) {
	h := newOrgHarness(t)
	first := h.create(h.owner("Sari"), domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	second := h.create(h.owner("Sari Lain"), domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	if first.Slug != "warung-bu-sari" || second.Slug != "warung-bu-sari-2" {
		t.Fatalf("want distinct slugs, got %q and %q", first.Slug, second.Slug)
	}
}

func TestFR_ORG_04_TimezoneFollowsProvince(t *testing.T) {
	cases := []struct {
		name     string
		cityCode string
		want     string
	}{
		{"Jawa Tengah memakai WIB", testkit.CitySemarang, "Asia/Jakarta"},
		{"Bali memakai WITA", testkit.CityDenpasar, "Asia/Makassar"},
		{"Papua memakai WIT", testkit.CityJayapura, "Asia/Jayapura"},
	}
	h := newOrgHarness(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			created := h.create(h.owner("Pemilik"), domain.TypeStore, "Toko "+tc.name, tc.cityCode)
			if created.Timezone != tc.want {
				t.Fatalf("want %s, got %s", tc.want, created.Timezone)
			}
		})
	}
}

func TestFR_ORG_01_CityMustBelongToProvince(t *testing.T) {
	h := newOrgHarness(t)
	base := sampleBase("Toko Salah Kota", testkit.CitySemarang)
	base.ProvinceCode = "51"
	_, err := h.service.Create(h.ctx, h.owner("Rudi"), usecase.CreateInput{Type: domain.TypeStore, Base: base})
	var validation domain.ValidationError
	if !errors.As(err, &validation) || validation.Fields[0].Code != "CITY_OUTSIDE_PROVINCE" {
		t.Fatalf("want CITY_OUTSIDE_PROVINCE, got %v", err)
	}
}

func TestBR_ORG_05_ListingNeedsCompleteProfile(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	h.create(actor, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	var incomplete domain.ProfileIncompleteError
	if err := h.service.SetListed(h.ctx, actor, true); !errors.As(err, &incomplete) {
		t.Fatalf("want ProfileIncompleteError, got %v", err)
	}
	if err := h.service.SetListed(h.ctx, actor, false); err != nil {
		t.Fatalf("want unlisting allowed, got %v", err)
	}
}

func TestFR_ORG_05_StoreProfileAndLocationAreSaved(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	h.create(actor, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	profile := domain.StoreProfile{StoreKind: "WARUNG", AcceptedModels: []string{"COMMISSION"}, AcceptedCategoryCodes: []string{"ROTI_KUE_BASAH"}}
	if err := h.service.SaveStoreProfile(h.ctx, actor, profile); err != nil {
		t.Fatalf("save store profile: %v", err)
	}
	if err := h.service.SetLocation(h.ctx, actor, domain.Coordinates{Latitude: -6.98, Longitude: 110.41}); err != nil {
		t.Fatalf("set location: %v", err)
	}
	mine, err := h.service.Mine(h.ctx, actor)
	if err != nil || mine.StoreProfile == nil || mine.Organization.Location == nil {
		t.Fatalf("want profile and location saved, got %+v err=%v", mine, err)
	}
}

func TestBR_ORG_01_ProfileOfOtherTypeIsRejected(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	h.create(actor, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	err := h.service.SaveConsignorProfile(h.ctx, actor, domain.ConsignorProfile{TargetStoreKinds: []string{"WARUNG"}})
	if !errors.Is(err, domain.ErrTypeMismatch) {
		t.Fatalf("want ErrTypeMismatch, got %v", err)
	}
}

func TestFR_ORG_01_RegionsAndCategoriesAreListed(t *testing.T) {
	h := newOrgHarness(t)
	provinces, err := h.service.Provinces(h.ctx)
	if err != nil || len(provinces) != 38 {
		t.Fatalf("want 38 provinces, got %d err=%v", len(provinces), err)
	}
	cities, err := h.service.Cities(h.ctx, "33")
	if err != nil || len(cities) != 35 {
		t.Fatalf("want 35 cities in Jawa Tengah, got %d err=%v", len(cities), err)
	}
	categories, err := h.service.Categories(h.ctx)
	if err != nil || len(categories) != 13 {
		t.Fatalf("want 13 categories, got %d err=%v", len(categories), err)
	}
}

func bankTransfer() usecase.PaymentMethodInput {
	return usecase.PaymentMethodInput{
		Kind: domain.PaymentBankTransfer, BankName: "BRI", AccountNumber: "0123456789", AccountHolder: "Sari Wulandari",
	}
}

func TestBR_ORG_09_PaymentChangeNeedsStepUp(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	h.create(actor, domain.TypeConsignor, "Kue Sari", testkit.CitySemarang)
	if _, err := h.service.AddPaymentMethod(h.ctx, actor, bankTransfer()); !errors.Is(err, domain.ErrStepUpRequired) {
		t.Fatalf("want ErrStepUpRequired, got %v", err)
	}
}

func TestBR_ORG_09_EC_29_NewBankAccountCoolsDownAndNotifiesOwner(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	actor.HasFreshStepUp = true
	h.create(actor, domain.TypeConsignor, "Kue Sari", testkit.CitySemarang)
	if _, err := h.service.AddPaymentMethod(h.ctx, actor, bankTransfer()); err != nil {
		t.Fatalf("add payment method: %v", err)
	}
	methods, err := h.service.PaymentMethods(h.ctx, actor)
	if err != nil || len(methods) != 1 || !methods[0].IsCooling || methods[0].MaskedAccount != "•••• 6789" {
		t.Fatalf("want one cooling masked method, got %+v err=%v", methods, err)
	}
	emails, err := maildb.New(h.pool).ListEmailsTo(h.ctx, "uji-"+actor.UserID.String()+"@contoh.id")
	if err != nil || len(emails) != 1 || emails[0].Template != "payment_method_changed" {
		t.Fatalf("want one payment email, got %d err=%v", len(emails), err)
	}
}

func TestFR_ORG_08_StoreHasNoPaymentMethods(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	actor.HasFreshStepUp = true
	h.create(actor, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	if _, err := h.service.AddPaymentMethod(h.ctx, actor, bankTransfer()); !errors.Is(err, domain.ErrTypeMismatch) {
		t.Fatalf("want ErrTypeMismatch, got %v", err)
	}
}

func TestFR_ORG_08_OtherBusinessCannotRemovePaymentMethod(t *testing.T) {
	h := newOrgHarness(t)
	owner := h.owner("Sari")
	owner.HasFreshStepUp = true
	h.create(owner, domain.TypeConsignor, "Kue Sari", testkit.CitySemarang)
	methodID, err := h.service.AddPaymentMethod(h.ctx, owner, bankTransfer())
	if err != nil {
		t.Fatal(err)
	}
	intruder := h.owner("Budi")
	intruder.HasFreshStepUp = true
	h.create(intruder, domain.TypeConsignor, "Kue Budi", testkit.CitySemarang)
	if err := h.service.RemovePaymentMethod(h.ctx, intruder, methodID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := h.service.RemovePaymentMethod(h.ctx, owner, methodID); err != nil {
		t.Fatalf("owner remove: %v", err)
	}
}

func TestFR_ORG_01_AccountWithoutBusinessGetsNotFound(t *testing.T) {
	h := newOrgHarness(t)
	_, err := h.service.Mine(h.ctx, usecase.Actor{UserID: uuid.New()})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestBR_ORG_08_MovingProvinceChangesTimezone(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	h.create(actor, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	if err := h.service.UpdateBase(h.ctx, actor, sampleBase("Warung Bu Sari", testkit.CityJayapura)); err != nil {
		t.Fatalf("update base: %v", err)
	}
	mine, err := h.service.Mine(h.ctx, actor)
	if err != nil || mine.Organization.Timezone != "Asia/Jayapura" {
		t.Fatalf("want Asia/Jayapura, got %+v err=%v", mine.Organization, err)
	}
}

func TestBR_ORG_06_LogoMustBeOwnUploadedLogo(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	h.create(actor, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	var validation domain.ValidationError
	if err := h.service.SetLogo(h.ctx, actor, uuid.New()); !errors.As(err, &validation) {
		t.Fatalf("want FILE_PURPOSE validation, got %v", err)
	}
	if err := h.service.AddPhoto(h.ctx, actor, uuid.New()); !errors.As(err, &validation) {
		t.Fatalf("want FILE_PURPOSE validation for photo, got %v", err)
	}
}

func TestFR_ORG_07_JastiperProfileIsSaved(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Dewi")
	h.create(actor, domain.TypeJastiper, "Jastip Dewi", testkit.CityDenpasar)
	profile := domain.JastiperProfile{HomeCityCode: testkit.CityDenpasar, FrequentCityCodes: []string{testkit.CitySemarang}, Categories: []string{"ROTI_KUE_BASAH"}}
	if err := h.service.SaveJastiperProfile(h.ctx, actor, profile); err != nil {
		t.Fatalf("save jastiper profile: %v", err)
	}
	mine, err := h.service.Mine(h.ctx, actor)
	if err != nil || mine.JastiperProfile == nil {
		t.Fatalf("want jastiper profile, got %+v err=%v", mine, err)
	}
}
