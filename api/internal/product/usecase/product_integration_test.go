//go:build integration

package usecase_test

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"testing"
	"time"

	"github.com/google/uuid"

	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/qrcode"
	"github.com/benditandayusaputra/tepati/api/internal/product/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/product/domain"
	"github.com/benditandayusaputra/tepati/api/internal/product/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var createdAt = time.Date(2026, 11, 30, 3, 0, 0, 0, time.UTC)

type productHarness struct {
	ctx       context.Context
	seed      testkit.Seeder
	service   *usecase.Service
	consignor usecase.Actor
}

func newProductHarness(t *testing.T) *productHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	h := &productHarness{ctx: context.Background(), seed: testkit.Seeder{T: t, Pool: pool, At: createdAt}}
	h.service = &usecase.Service{
		Store: store.New(pool), Clock: testkit.NewClock(createdAt), IDs: idgen.UUIDv7{}, QR: qrcode.Encoder{}, AppBaseURL: testkit.AppBaseURL,
	}
	h.consignor = usecase.Actor{UserID: h.seed.User("Anton Wijaya")}
	h.seed.Organization(testkit.Organization{Owner: h.consignor.UserID, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	return h
}

func roti(name string) usecase.ProductInput {
	shelfLife, retail, deposit := 2, int64(2000), int64(1750)
	return usecase.ProductInput{Draft: domain.Draft{
		Name: name, CategoryCode: "ROTI_KUE_BASAH", Unit: "bungkus", ShelfLifeDays: &shelfLife, SuggestedRetail: &retail, SuggestedDeposit: &deposit,
	}}
}

func TestFR_PRD_02_AutomaticSKUAndPerishableFlag(t *testing.T) {
	h := newProductHarness(t)
	first, err := h.service.Create(h.ctx, h.consignor, roti("Roti Manis"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := h.service.Create(h.ctx, h.consignor, roti("Roti Sobek"))
	if err != nil {
		t.Fatal(err)
	}
	if first.Draft.SKU != "ROT-0001" || second.Draft.SKU != "ROT-0002" || !first.IsPerishable {
		t.Fatalf("skus %s %s perishable %v", first.Draft.SKU, second.Draft.SKU, first.IsPerishable)
	}
	duplicate := roti("Roti Keju")
	duplicate.Draft.SKU = "ROT-0001"
	var validation kernel.ValidationError
	if _, err := h.service.Create(h.ctx, h.consignor, duplicate); !errors.As(err, &validation) || validation.Fields[0].Code != "SKU_TAKEN" {
		t.Fatalf("BR-PRD-01 duplicate sku err = %v", err)
	}
}

func TestFR_PRD_03_04_ArchiveRestoreAndSeeking(t *testing.T) {
	h := newProductHarness(t)
	product, err := h.service.Create(h.ctx, h.consignor, roti("Roti Manis"))
	if err != nil {
		t.Fatal(err)
	}
	if err := h.service.StartSeeking(h.ctx, h.consignor, product.ID); err != nil {
		t.Fatal(err)
	}
	if err := h.service.Archive(h.ctx, h.consignor, product.ID); err != nil {
		t.Fatal(err)
	}
	if err := h.service.StartSeeking(h.ctx, h.consignor, product.ID); !errors.Is(err, domain.ErrArchived) {
		t.Fatalf("seeking archived err = %v", err)
	}
	active, err := h.service.List(h.ctx, h.consignor, usecase.Filter{})
	if err != nil || len(active) != 0 {
		t.Fatalf("archived product listed: %v %v", active, err)
	}
	if err := h.service.Restore(h.ctx, h.consignor, product.ID); err != nil {
		t.Fatal(err)
	}
	if err := h.service.StopSeeking(h.ctx, h.consignor, product.ID); err != nil {
		t.Fatal(err)
	}
	updated := roti("Roti Manis Cokelat")
	updated.PhotoFileID = pointerTo(h.seed.File(h.consignor.UserID, filesdomain.PurposeProduct, filesdomain.SourceGallery))
	record, err := h.service.Update(h.ctx, h.consignor, product.ID, updated)
	if err != nil || record.Draft.Name != "Roti Manis Cokelat" || record.Draft.SKU != "ROT-0001" {
		t.Fatalf("update = %+v err %v", record.Draft, err)
	}
}

func pointerTo(id uuid.UUID) *uuid.UUID {
	return &id
}

func TestFR_PRD_07_QRCodeOpensPublicProduct(t *testing.T) {
	h := newProductHarness(t)
	product, err := h.service.Create(h.ctx, h.consignor, roti("Roti Manis"))
	if err != nil {
		t.Fatal(err)
	}
	data, record, err := h.service.QRCode(h.ctx, h.consignor, product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("qr is not png: %v", err)
	}
	view, err := h.service.Public(h.ctx, record.ConsignorSlug, record.Draft.SKU)
	if err != nil || view.ConsignorName != "Roti Mas Anton" || len(view.Stores) != 0 {
		t.Fatalf("public view = %+v err %v", view, err)
	}
	stranger := usecase.Actor{UserID: h.seed.User("Sri Rahayu")}
	h.seed.Organization(testkit.Organization{Owner: stranger.UserID, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	if _, err := h.service.Get(h.ctx, stranger, product.ID); !errors.Is(err, kernel.ErrForbidden) {
		t.Fatalf("store reading product err = %v", err)
	}
}
