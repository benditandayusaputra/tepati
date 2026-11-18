//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var bookStart = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

type ledgerHarness struct {
	t             *testing.T
	ctx           context.Context
	pool          *pgxpool.Pool
	clock         *testkit.ManualClock
	seed          testkit.Seeder
	ledger        *usecase.Service
	counts        *countusecase.Service
	drops         *dropusecase.Service
	disputes      *disputeusecase.Service
	store         usecase.Actor
	consignor     usecase.Actor
	partnershipID uuid.UUID
	rotiID        uuid.UUID
}

func newLedgerHarness(t *testing.T, at time.Time) *ledgerHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(at)
	h := &ledgerHarness{t: t, ctx: context.Background(), pool: pool, clock: clock, seed: testkit.Seeder{T: t, Pool: pool, At: at}}
	ops := testkit.NewOperations(t, pool, clock)
	h.ledger, h.counts, h.drops, h.disputes = ops.Ledger, ops.Counts, ops.Drops, ops.Disputes
	h.store = usecase.Actor{UserID: h.seed.User("Sri Rahayu")}
	h.consignor = usecase.Actor{UserID: h.seed.User("Anton Wijaya")}
	storeID := h.seed.Organization(testkit.Organization{Owner: h.store.UserID, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	consignorID := h.seed.Organization(testkit.Organization{Owner: h.consignor.UserID, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	h.partnershipID = h.seed.Partnership(testkit.Partnership{StoreID: storeID, ConsignorID: consignorID})
	h.rotiID = h.seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	h.seed.Terms(h.partnershipID, "ON_COUNT", testkit.Term{ProductID: h.rotiID, Model: "FIXED_DEPOSIT", RetailPrice: 2000, DepositPrice: 1750})
	return h
}

func (h *ledgerHarness) enable(actor usecase.Actor, startedOn time.Time) {
	h.t.Helper()
	err := h.ledger.Enable(h.ctx, actor, usecase.EnableInput{StartedOn: startedOn, TaxpayerForm: "INDIVIDUAL", Method: "STRAIGHT_LINE", Capitalization: 500_000})
	if err != nil {
		h.t.Fatalf("enable book: %v", err)
	}
}

type materialSpec struct {
	name     string
	unit     string
	kind     string
	content  int64
	price    int64
	perBatch int64
	perUnit  bool
}

var rotiMaterials = []materialSpec{
	{"Tepung terigu", "GRAM", "RAW", 25000, 312500, 1000, false},
	{"Gula pasir", "GRAM", "RAW", 1000, 18000, 150, false},
	{"Margarin", "GRAM", "RAW", 1000, 40000, 100, false},
	{"Telur", "PIECE", "RAW", 16, 30400, 2, false},
	{"Ragi instan", "GRAM", "RAW", 500, 45000, 11, false},
	{"Susu bubuk", "GRAM", "RAW", 1000, 120000, 30, false},
	{"Garam", "GRAM", "RAW", 1000, 10000, 5, false},
	{"Selai", "GRAM", "RAW", 1000, 35000, 400, false},
	{"Kemasan plastik", "SHEET", "PACKAGING", 100, 15000, 1, true},
}

func (h *ledgerHarness) produceRoti() {
	h.t.Helper()
	items := make([]usecase.RecipeItemInput, 0, len(rotiMaterials))
	for _, spec := range rotiMaterials {
		id, err := h.ledger.CreateMaterial(h.ctx, h.consignor, usecase.Material{Name: spec.name, Unit: spec.unit, Kind: spec.kind})
		if err != nil {
			h.t.Fatalf("material %s: %v", spec.name, err)
		}
		err = h.ledger.Purchase(h.ctx, h.consignor, usecase.PurchaseInput{MaterialID: id, Packages: 1, Content: spec.content, Price: spec.price, PaidFrom: "CASH", At: h.clock.Now()})
		if err != nil {
			h.t.Fatalf("purchase %s: %v", spec.name, err)
		}
		items = append(items, usecase.RecipeItemInput{MaterialID: id, Qty: spec.perBatch, IsPerUnit: spec.perUnit})
	}
	if err := h.ledger.SaveRecipe(h.ctx, h.consignor, usecase.RecipeInput{ProductID: h.rotiID, Yield: 40, Conversion: 4000, Items: items}); err != nil {
		h.t.Fatalf("recipe: %v", err)
	}
	_, err := h.ledger.Produce(h.ctx, h.consignor, usecase.ProductionInput{ProductID: h.rotiID, Batches: 1, ActualYield: 40, Conversion: 4000, PaidFrom: "CASH", ProducedOn: h.clock.Now()})
	if err != nil {
		h.t.Fatalf("produce: %v", err)
	}
}

func (h *ledgerHarness) drop(qty int) uuid.UUID {
	h.t.Helper()
	dropID, err := h.drops.RecordByStore(h.ctx, dropusecase.Actor(h.store), dropusecase.StoreRecordInput{
		PartnershipID: h.partnershipID, Lines: []dropusecase.LineInput{{ProductID: h.rotiID, Qty: qty}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		h.t.Fatalf("drop: %v", err)
	}
	return dropID
}

func (h *ledgerHarness) count(remaining, returned int) uuid.UUID {
	h.t.Helper()
	line := countusecase.LineInput{ProductID: h.rotiID, ExpectedQty: 20, RemainingQty: remaining, ReturnedQty: returned, ReturnReason: "UNSOLD"}
	id, err := h.counts.Record(h.ctx, countusecase.Actor(h.store), countusecase.RecordInput{PartnershipID: h.partnershipID, Lines: []countusecase.LineInput{line}, IdempotencyKey: uuid.NewString()})
	if err != nil {
		h.t.Fatalf("count: %v", err)
	}
	return id
}

func (h *ledgerHarness) balances(actor usecase.Actor) map[string]int64 {
	h.t.Helper()
	statements, err := h.ledger.Statements(h.ctx, actor, usecase.Period{From: bookStart.AddDate(0, -1, 0), To: bookStart.AddDate(1, 0, 0)})
	if err != nil {
		h.t.Fatalf("statements: %v", err)
	}
	if statements.Trial.TotalDebit != statements.Trial.TotalCredit || statements.Position.TotalAssets != statements.Position.TotalLiabilitiesEquity {
		h.t.Fatalf("AK-12 not balanced: trial %d/%d position %d/%d", statements.Trial.TotalDebit, statements.Trial.TotalCredit, statements.Position.TotalAssets, statements.Position.TotalLiabilitiesEquity)
	}
	nets := map[string]int64{}
	for _, row := range statements.Trial.Rows {
		nets[row.Code] = row.Debit - row.Credit
	}
	return nets
}

func expectNets(t *testing.T, got, want map[string]int64) {
	t.Helper()
	for account, amount := range want {
		if got[account] != amount {
			t.Errorf("%s = %d, want %d (all %v)", account, got[account], amount, got)
		}
	}
}

func (h *ledgerHarness) enableAs(actor usecase.Actor, form string) {
	h.t.Helper()
	err := h.ledger.Enable(h.ctx, actor, usecase.EnableInput{StartedOn: bookStart, TaxpayerForm: form, Method: "STRAIGHT_LINE", Capitalization: 500_000})
	if err != nil {
		h.t.Fatalf("enable book: %v", err)
	}
}

func (h *ledgerHarness) material(name string) uuid.UUID {
	h.t.Helper()
	materials, err := h.ledger.Materials(h.ctx, h.consignor)
	if err != nil {
		h.t.Fatalf("materials: %v", err)
	}
	for _, material := range materials {
		if material.Name == name {
			return material.ID
		}
	}
	h.t.Fatalf("material %s not found", name)
	return uuid.Nil
}

func stepUpSigner(actor usecase.Actor) usecase.Signer {
	return usecase.Signer{UserID: actor.UserID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: "PASSWORD", IP: "127.0.0.1"}
}

func (h *ledgerHarness) capital(actor usecase.Actor, cashAccount string, amount int64) uuid.UUID {
	h.t.Helper()
	id, err := h.ledger.PostQuick(h.ctx, actor, usecase.QuickInput{Type: usecase.QuickCapital, Amount: amount, Date: h.clock.Now(), Description: "Setor modal", CashAccount: cashAccount})
	if err != nil {
		h.t.Fatalf("capital: %v", err)
	}
	return id
}
