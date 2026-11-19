//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var partneredAt = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

type partnershipHarness struct {
	ctx           context.Context
	seed          testkit.Seeder
	service       *usecase.Service
	store         usecase.Actor
	consignor     usecase.Actor
	partnershipID uuid.UUID
	storeOrgID    uuid.UUID
	rotiID        uuid.UUID
}

func newPartnershipHarness(t *testing.T) *partnershipHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	h := &partnershipHarness{ctx: context.Background(), seed: testkit.Seeder{T: t, Pool: pool, At: partneredAt}}
	h.service = &usecase.Service{Store: store.New(pool, idgen.UUIDv7{}), Clock: testkit.NewClock(partneredAt)}
	h.store = usecase.Actor{UserID: h.seed.User("Sri Rahayu")}
	h.consignor = usecase.Actor{UserID: h.seed.User("Anton Wijaya")}
	storeID := h.seed.Organization(testkit.Organization{Owner: h.store.UserID, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	consignorID := h.seed.Organization(testkit.Organization{Owner: h.consignor.UserID, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	h.storeOrgID = storeID
	h.partnershipID = h.seed.Partnership(testkit.Partnership{StoreID: storeID, ConsignorID: consignorID})
	h.rotiID = h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	h.seed.Terms(h.partnershipID, "ON_COUNT", testkit.Term{ProductID: h.rotiID, Model: "FIXED_DEPOSIT", RetailPrice: 2000, DepositPrice: 1750})
	return h
}

func TestFR_PRT_01_02_ListAndDetail(t *testing.T) {
	h := newPartnershipHarness(t)
	summaries, err := h.service.List(h.ctx, h.consignor)
	if err != nil || len(summaries) != 1 || summaries[0].PartnerName(summaries[0].MyOrgID) != "Warung Bu Sri" {
		t.Fatalf("summaries = %+v err %v", summaries, err)
	}
	detail, err := h.service.Get(h.ctx, h.store, h.partnershipID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Agreements) != 1 || len(detail.Agreements[0].Lines) != 1 || len(detail.Blockers) != 0 {
		t.Fatalf("FR-AGR-01 detail = %+v", detail)
	}
	stranger := usecase.Actor{UserID: h.seed.User("Dewi Lestari")}
	h.seed.Organization(testkit.Organization{Owner: stranger.UserID, Type: "STORE", Name: "Toko Dewi", CityCode: testkit.CitySemarang})
	if _, err := h.service.Get(h.ctx, stranger, h.partnershipID); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("stranger err = %v", err)
	}
}

func TestFR_PRT_01_PartnerImagePrefersLogoThenFirstPhoto(t *testing.T) {
	h := newPartnershipHarness(t)
	if image := h.partnerImage(t, h.store); image != nil {
		t.Fatalf("consignor without logo image = %v", image)
	}
	photo := h.seed.File(h.store.UserID, filesdomain.PurposeOrgPhoto, filesdomain.SourceGallery)
	h.exec(t, "INSERT INTO org_photos (organization_id, file_id, position, created_at) VALUES ($1, $2, 1, $3)", h.storeOrgID, photo, partneredAt)
	if image := h.partnerImage(t, h.consignor); image == nil || *image != photo {
		t.Fatalf("first photo image = %v, want %s", image, photo)
	}
	logo := h.seed.File(h.store.UserID, filesdomain.PurposeOrgLogo, filesdomain.SourceGallery)
	h.exec(t, "UPDATE organizations SET logo_file_id = $1 WHERE id = $2", logo, h.storeOrgID)
	if image := h.partnerImage(t, h.consignor); image == nil || *image != logo {
		t.Fatalf("logo image = %v, want %s", image, logo)
	}
}

func (h *partnershipHarness) partnerImage(t *testing.T, actor usecase.Actor) *uuid.UUID {
	t.Helper()
	summaries, err := h.service.List(h.ctx, actor)
	if err != nil || len(summaries) != 1 {
		t.Fatalf("summaries = %+v err %v", summaries, err)
	}
	return summaries[0].PartnerImage(summaries[0].MyOrgID)
}

func (h *partnershipHarness) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := h.seed.Pool.Exec(h.ctx, sql, args...); err != nil {
		t.Fatal(err)
	}
}

func TestFR_PRT_03_OnlyStoreTogglesPublicListing(t *testing.T) {
	h := newPartnershipHarness(t)
	if err := h.service.ShowOnPublic(h.ctx, h.consignor, h.partnershipID); !errors.Is(err, kernel.ErrForbidden) {
		t.Fatalf("consignor toggle err = %v", err)
	}
	if err := h.service.ShowOnPublic(h.ctx, h.store, h.partnershipID); err != nil {
		t.Fatal(err)
	}
	if err := h.service.HideFromPublic(h.ctx, h.store, h.partnershipID); err != nil {
		t.Fatal(err)
	}
}

func TestFR_PRT_04_RequestAndWithdrawEnding(t *testing.T) {
	h := newPartnershipHarness(t)
	tooSoon := domain.EndingRequest{EffectiveOn: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC), Reason: "Pindah lokasi usaha."}
	var validation kernel.ValidationError
	if err := h.service.RequestEnding(h.ctx, h.consignor, h.partnershipID, tooSoon); !errors.As(err, &validation) {
		t.Fatalf("BR-PRT-02 too soon err = %v", err)
	}
	request := domain.EndingRequest{EffectiveOn: time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC), Reason: "Pindah lokasi usaha."}
	if err := h.service.RequestEnding(h.ctx, h.consignor, h.partnershipID, request); err != nil {
		t.Fatal(err)
	}
	if err := h.service.WithdrawEnding(h.ctx, h.store, h.partnershipID); !errors.Is(err, kernel.ErrForbidden) {
		t.Fatalf("other party withdraw err = %v", err)
	}
	if err := h.service.WithdrawEnding(h.ctx, h.consignor, h.partnershipID); err != nil {
		t.Fatal(err)
	}
	detail, err := h.service.Get(h.ctx, h.consignor, h.partnershipID)
	if err != nil || detail.Status != domain.StatusActive {
		t.Fatalf("status = %s err %v", detail.Status, err)
	}
}

func TestFR_PRT_04_BlockersListRemainingSteps(t *testing.T) {
	blockers := domain.BlockersOf(domain.Balances{StockUnits: 5, UnpaidAmount: 31500, OpenDisputes: 1})
	if len(blockers) != 3 || blockers[0].Kind != domain.BlockerStock {
		t.Fatalf("blockers = %+v", blockers)
	}
}
