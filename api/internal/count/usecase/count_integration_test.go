//go:build integration

package usecase_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	settlementdomain "github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func TestFR_STL_01_AlurC_CountIssuesSettlementOnCount(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	countID, err := h.count(h.store, rotiLine(h.rotiID, 20, 2, 2))
	if err != nil {
		t.Fatal(err)
	}
	detail, err := h.counts.Get(h.ctx, h.consignor, countID)
	if err != nil {
		t.Fatal(err)
	}
	want := domain.Money{Gross: 36000, Store: 4500, Consignor: 31500}
	if detail.Total != want || detail.Lines[0].Sold != 18 || detail.Settlement == nil || detail.Count.Number != "HS-202612-0001" {
		t.Fatalf("detail total %+v lines %+v settlement %v", detail.Total, detail.Lines, detail.Settlement)
	}
	page, err := h.settlements.List(h.ctx, settlementusecase.Actor(h.consignor), settlementusecase.Filter{})
	summaries := page.Items
	if err != nil {
		t.Fatal(err)
	}
	if settlement := h.only(summaries); settlement.Bill.AmountDue != 31500 || settlement.Number != "ST-202612-0001" {
		t.Fatalf("settlement = %+v", settlement)
	}
	if err := h.counts.Confirm(h.ctx, h.consignor, countID); err != nil {
		t.Fatal(err)
	}
}

func TestBR_CNT_01_StockGuards(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	var rule kernel.RuleError
	if _, err := h.count(h.store, rotiLine(h.rotiID, 20, 21, 0)); !errors.As(err, &rule) || rule.Code != "COUNT_EXCEEDS_STOCK" || rule.Params["n"] != "20" {
		t.Fatalf("EC-11 err = %v", err)
	}
	if _, err := h.count(h.store, rotiLine(h.rotiID, 19, 2, 0)); !errors.Is(err, domain.ErrStockChanged) {
		t.Fatalf("stale sheet err = %v", err)
	}
}

func TestBR_CNT_ConcurrentCountsSecondGetsStockChanged(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	results := make([]error, 2)
	var wg sync.WaitGroup
	for index := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, results[index] = h.count(h.store, rotiLine(h.rotiID, 20, 12, 0))
		}()
	}
	wg.Wait()
	succeeded := 0
	for _, err := range results {
		if err == nil {
			succeeded++
		} else if !errors.Is(err, domain.ErrStockChanged) {
			t.Fatalf("unexpected err %v", err)
		}
	}
	if succeeded != 1 {
		t.Fatalf("succeeded = %d", succeeded)
	}
}

func TestBR_DRP_10_EC_10_PendingWaybillBlocksStoreCount(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(10)
	h.seed.StoreHours(h.partnershipStore(), testkit.Hours{OpenFrom: 0, OpenUntil: 1440, ReceiveFrom: 0, ReceiveUntil: 1440})
	_, err := h.drops.CreateWaybill(h.ctx, dropusecase.Actor(h.consignor), dropusecase.WaybillInput{
		PartnershipID: h.partnershipID, Lines: []dropusecase.LineInput{{ProductID: h.rotiID, Qty: 5}}, DeliveryMethod: "SELF",
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.consignor.UserID, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.count(h.store, rotiLine(h.rotiID, 10, 5, 0)); !errors.Is(err, domain.ErrPendingDropFirst) {
		t.Fatalf("err = %v", err)
	}
	if _, err := h.count(h.consignor, rotiLine(h.rotiID, 10, 5, 0)); err != nil {
		t.Fatalf("BR-CNT-12 consignor count: %v", err)
	}
}

func (h *countHarness) partnershipStore() uuid.UUID {
	var storeID uuid.UUID
	if err := h.pool.QueryRow(h.ctx, `SELECT store_org_id FROM partnerships WHERE id = $1`, h.partnershipID).Scan(&storeID); err != nil {
		h.t.Fatal(err)
	}
	return storeID
}

func TestFR_CNT_08_DeemedAndRejected(t *testing.T) {
	h := newCountHarness(t, "WEEKLY")
	h.drop(20)
	first, err := h.count(h.store, rotiLine(h.rotiID, 20, 10, 0))
	if err != nil {
		t.Fatal(err)
	}
	h.clock.Set(countingAt.Add(domain.ConfirmWindow))
	if err := h.counts.ConfirmByDeadline(h.ctx, first); err != nil {
		t.Fatal(err)
	}
	second, err := h.count(h.consignor, rotiLine(h.rotiID, 10, 4, 0))
	if err != nil {
		t.Fatal(err)
	}
	err = h.counts.Reject(h.ctx, h.store, second, usecase.RejectInput{
		Reason: "REMAINING_QTY_WRONG", Note: "Sisa di rak masih lima bungkus roti.", Proposal: map[string]int64{h.rotiID.String(): 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	var held int
	if err := h.pool.QueryRow(h.ctx, `SELECT count(*) FROM sale_allocations WHERE held_by_dispute_id IS NOT NULL`).Scan(&held); err != nil || held == 0 {
		t.Fatalf("store rejection should hold allocations, held=%d err=%v", held, err)
	}
	detail, err := h.counts.Get(h.ctx, h.store, first)
	if err != nil || detail.Count.Status != domain.StatusConfirmed || detail.Count.ConfirmMethod != "AUTO" {
		t.Fatalf("deemed count = %+v err %v", detail.Count, err)
	}
}

func TestFR_STL_02_WeeklySettlementIssuedMondayAfterPeriod(t *testing.T) {
	h := newCountHarness(t, "WEEKLY")
	h.drop(20)
	if _, err := h.count(h.store, rotiLine(h.rotiID, 20, 2, 2)); err != nil {
		t.Fatal(err)
	}
	page, _ := h.settlements.List(h.ctx, settlementusecase.Actor(h.store), settlementusecase.Filter{})
	summaries := page.Items
	if len(summaries) != 0 {
		t.Fatal("weekly schedule must not issue on count")
	}
	h.clock.Set(time.Date(2026, 12, 6, 17, 10, 0, 0, time.UTC))
	if err := h.settlements.IssuePeriodic(h.ctx, "Asia/Jakarta"); err != nil {
		t.Fatal(err)
	}
	page, err := h.settlements.List(h.ctx, settlementusecase.Actor(h.store), settlementusecase.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if settlement := h.only(page.Items); settlement.Bill.AmountDue != 31500 {
		t.Fatalf("weekly settlement = %+v", settlement)
	}
}

func TestBR_STL_14_DailySettlementIssuedAtCutoffHour(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.seed.DailySchedule(h.partnershipID, 7*60)
	h.drop(20)
	if _, err := h.count(h.store, rotiLine(h.rotiID, 20, 2, 2)); err != nil {
		t.Fatal(err)
	}
	wib := time.FixedZone("WIB", 7*3600)
	beforeCutoff := time.Date(2026, 12, 2, 6, 10, 0, 0, wib)
	if got := h.issueAt(beforeCutoff); len(got) != 0 {
		t.Fatalf("daily schedule must wait for the cutoff hour, got %+v", got)
	}
	issued := h.only(h.issueAt(beforeCutoff.Add(time.Hour)))
	detail, err := h.settlements.Get(h.ctx, settlementusecase.Actor(h.store), issued.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Bill.AmountDue != 31500 || !detail.Period.End.Equal(time.Date(2026, 12, 2, 7, 0, 0, 0, wib)) {
		t.Fatalf("daily settlement = %+v", detail.SettlementRecord)
	}
	if again := h.issueAt(beforeCutoff.Add(2 * time.Hour)); len(again) != 1 {
		t.Fatalf("next hourly run must not issue again, got %d", len(again))
	}
}

func TestBR_STL_10_PaymentFlow(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	if _, err := h.count(h.store, rotiLine(h.rotiID, 20, 2, 2)); err != nil {
		t.Fatal(err)
	}
	page, _ := h.settlements.List(h.ctx, settlementusecase.Actor(h.store), settlementusecase.Filter{})
	summaries := page.Items
	settlementID := h.only(summaries).ID
	_, err := h.settlements.RecordPayment(h.ctx, settlementusecase.Actor(h.store), settlementID, settlementusecase.PaymentInput{
		Amount: 31500, Method: "QRIS", IdempotencyKey: "bayar-tanpa-bukti",
	})
	if err == nil {
		t.Fatal("unknown method or missing proof must fail")
	}
	paymentID, err := h.settlements.RecordPayment(h.ctx, settlementusecase.Actor(h.store), settlementID, settlementusecase.PaymentInput{
		Amount: 20000, Method: settlementdomain.MethodCash, IdempotencyKey: "bayar-tunai-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	h.clock.Set(countingAt.Add(settlementdomain.PaymentReviewSpan))
	if err := h.settlements.DeemPayment(h.ctx, paymentID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.settlements.ReceiveCash(h.ctx, settlementusecase.Actor(h.consignor), settlementID, settlementusecase.PaymentInput{Amount: 11500}); err != nil {
		t.Fatal(err)
	}
	detail, err := h.settlements.Get(h.ctx, settlementusecase.Actor(h.consignor), settlementID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Status != settlementdomain.StatusPaid || detail.Payments[0].ConfirmMethod != "AUTO" {
		t.Fatalf("settlement %s payments %+v", detail.Status, detail.Payments)
	}
}

func TestBR_STL_IsolationOtherBusinessGetsNotFound(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	countID, err := h.count(h.store, rotiLine(h.rotiID, 20, 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	stranger := usecase.Actor{UserID: h.seed.User("Dewi Lestari")}
	h.seed.Organization(testkit.Organization{Owner: stranger.UserID, Type: "CONSIGNOR", Name: "Kue Dewi", CityCode: testkit.CitySemarang})
	if _, err := h.counts.Get(h.ctx, stranger, countID); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("count err = %v", err)
	}
	page, _ := h.settlements.List(h.ctx, settlementusecase.Actor(h.store), settlementusecase.Filter{})
	summaries := page.Items
	if _, err := h.settlements.Get(h.ctx, settlementusecase.Actor(stranger), h.only(summaries).ID); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("settlement err = %v", err)
	}
}
