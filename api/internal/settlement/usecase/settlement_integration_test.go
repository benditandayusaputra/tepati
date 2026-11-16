//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	countstore "github.com/benditandayusaputra/tepati/api/internal/count/adapter/store"
	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	dropstore "github.com/benditandayusaputra/tepati/api/internal/drop/adapter/store"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	schedulestore "github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var issuedAt = time.Date(2026, 12, 2, 4, 0, 0, 0, time.UTC)

type settlementHarness struct {
	t           *testing.T
	ctx         context.Context
	clock       *testkit.ManualClock
	seed        testkit.Seeder
	service     *usecase.Service
	counts      *countusecase.Service
	drops       *dropusecase.Service
	store       usecase.Actor
	consignor   usecase.Actor
	partnership uuid.UUID
	kueID       uuid.UUID
}

func newSettlementHarness(t *testing.T) *settlementHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(issuedAt)
	writer := testkit.NewSealWriter(t)
	h := &settlementHarness{t: t, ctx: context.Background(), clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: issuedAt}}
	h.service = &usecase.Service{Store: store.New(pool, idgen.UUIDv7{}), Clock: clock, IDs: idgen.UUIDv7{}}
	counts, err := countstore.New(pool, idgen.UUIDv7{})
	if err != nil {
		t.Fatal(err)
	}
	h.counts = &countusecase.Service{Store: counts, Settlements: h.service, Clock: clock, IDs: idgen.UUIDv7{}}
	drops, err := dropstore.New(pool, writer, idgen.UUIDv7{})
	if err != nil {
		t.Fatal(err)
	}
	calendar := &scheduleusecase.Service{Store: schedulestore.New(pool, writer), Clock: clock, IDs: idgen.UUIDv7{}}
	h.drops = &dropusecase.Service{Store: drops, Calendar: calendar, Clock: clock, IDs: idgen.UUIDv7{}}
	h.store = usecase.Actor{UserID: h.seed.User("Dedi Kurniawan")}
	h.consignor = usecase.Actor{UserID: h.seed.User("Rina Kartika")}
	storeID := h.seed.Organization(testkit.Organization{Owner: h.store.UserID, Type: "STORE", Name: "Toko Pak Dedi", CityCode: testkit.CityDenpasar})
	consignorID := h.seed.Organization(testkit.Organization{Owner: h.consignor.UserID, Type: "CONSIGNOR", Name: "Kue Rina", CityCode: testkit.CityDenpasar})
	h.partnership = h.seed.Partnership(testkit.Partnership{StoreID: storeID, ConsignorID: consignorID})
	h.kueID = h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Kue Bawang 250 g", SKU: "KUE-0001", Category: "KUE_KERING_CAMILAN", ShelfLifeDays: 30})
	h.seed.Terms(h.partnership, "ON_COUNT", testkit.Term{ProductID: h.kueID, Model: "COMMISSION", RetailPrice: 22500, CommissionBPS: 1750})
	return h
}

func (h *settlementHarness) sellThree() uuid.UUID {
	h.t.Helper()
	_, err := h.drops.RecordByStore(h.ctx, dropusecase.Actor(h.store), dropusecase.StoreRecordInput{
		PartnershipID: h.partnership, Lines: []dropusecase.LineInput{{ProductID: h.kueID, Qty: 3}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	_, err = h.counts.Record(h.ctx, countusecase.Actor(h.store), countusecase.RecordInput{
		PartnershipID: h.partnership, IdempotencyKey: uuid.NewString(),
		Lines: []countusecase.LineInput{{ProductID: h.kueID, ExpectedQty: 3, RemainingQty: 0}},
	})
	if err != nil {
		h.t.Fatal(err)
	}
	summaries, err := h.service.List(h.ctx, h.store, nil)
	if err != nil {
		h.t.Fatal(err)
	}
	return summaries[0].ID
}

func (h *settlementHarness) detail(settlementID uuid.UUID) usecase.Detail {
	h.t.Helper()
	detail, err := h.service.Get(h.ctx, h.consignor, settlementID)
	if err != nil {
		h.t.Fatal(err)
	}
	return detail
}

func TestBR_STL_08_CashOverpaymentBecomesCreditForNextSettlement(t *testing.T) {
	h := newSettlementHarness(t)
	first := h.sellThree()
	if due := h.detail(first).Bill.AmountDue; due != 55687 {
		t.Fatalf("amount due = %d, want 55687", due)
	}
	if _, err := h.service.ReceiveCash(h.ctx, h.consignor, first, usecase.PaymentInput{Amount: 55700}); err != nil {
		t.Fatal(err)
	}
	if h.detail(first).Status != domain.StatusPaid {
		t.Fatal("cash 55.700 should pay the settlement")
	}
	h.clock.Set(issuedAt.Add(time.Hour))
	second := h.sellThree()
	if second == first {
		second = h.otherSettlement(first)
	}
	if detail := h.detail(second); detail.Bill.CreditApplied != 13 || detail.Bill.AmountDue != 55674 {
		t.Fatalf("FR-STL-10 credit not applied: %+v", detail.Bill)
	}
}

func (h *settlementHarness) otherSettlement(first uuid.UUID) uuid.UUID {
	summaries, err := h.service.List(h.ctx, h.store, nil)
	if err != nil {
		h.t.Fatal(err)
	}
	for _, summary := range summaries {
		if summary.ID != first {
			return summary.ID
		}
	}
	h.t.Fatal("second settlement missing")
	return uuid.Nil
}

func TestBR_STL_09_ShortCashClosedWithWriteOff(t *testing.T) {
	h := newSettlementHarness(t)
	id := h.sellThree()
	if _, err := h.service.ReceiveCash(h.ctx, h.consignor, id, usecase.PaymentInput{Amount: 55500}); err != nil {
		t.Fatal(err)
	}
	if detail := h.detail(id); detail.Status != domain.StatusPartiallyPaid || !detail.CanWriteOff {
		t.Fatalf("detail = %+v", detail.Summary)
	}
	if err := h.service.WriteOff(h.ctx, h.store, id); !errors.Is(err, kernel.ErrForbidden) {
		t.Fatalf("store write off err = %v", err)
	}
	if err := h.service.WriteOff(h.ctx, h.consignor, id); err != nil {
		t.Fatal(err)
	}
	if detail := h.detail(id); detail.Status != domain.StatusPaid || detail.PaidTotal != 55687 {
		t.Fatalf("after write off = %+v", detail.Summary)
	}
}

func TestBR_STL_06_TransferAboveRemainingRejected(t *testing.T) {
	h := newSettlementHarness(t)
	id := h.sellThree()
	proof := h.seed.File(h.store.UserID, filesdomain.PurposePayment, filesdomain.SourceCamera)
	_, err := h.service.RecordPayment(h.ctx, h.store, id, usecase.PaymentInput{Amount: 55700, Method: domain.MethodCash, ProofFileID: &proof, IdempotencyKey: "bayar-lebih"})
	if err != nil {
		t.Fatalf("cash within tolerance: %v", err)
	}
	_, err = h.service.RecordPayment(h.ctx, h.store, id, usecase.PaymentInput{Amount: 1, Method: domain.MethodCash, IdempotencyKey: "bayar-lagi"})
	if !errors.Is(err, domain.ErrExceedsRemaining) {
		t.Fatalf("payment above remaining err = %v", err)
	}
}

func TestBR_STL_12_ConsignorRejectsThenConfirms(t *testing.T) {
	h := newSettlementHarness(t)
	id := h.sellThree()
	rejected, err := h.service.RecordPayment(h.ctx, h.store, id, usecase.PaymentInput{Amount: 30000, Method: domain.MethodCash, IdempotencyKey: "bayar-a"})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.service.RejectPayment(h.ctx, h.consignor, rejected, "NOT_RECEIVED", "Uang belum saya terima."); err != nil {
		t.Fatal(err)
	}
	accepted, err := h.service.RecordPayment(h.ctx, h.store, id, usecase.PaymentInput{Amount: 55687, Method: domain.MethodCash, IdempotencyKey: "bayar-b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.service.ConfirmPayment(h.ctx, h.store, accepted); !errors.Is(err, kernel.ErrForbidden) {
		t.Fatalf("store confirming own payment err = %v", err)
	}
	if err := h.service.ConfirmPayment(h.ctx, h.consignor, accepted); err != nil {
		t.Fatal(err)
	}
	if detail := h.detail(id); detail.Status != domain.StatusPaid {
		t.Fatalf("status = %s", detail.Status)
	}
}
