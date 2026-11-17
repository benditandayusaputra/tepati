//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func TestFR_DRP_01_StoreRecordsTwentyAndStockRises(t *testing.T) {
	h := newDropHarness(t)
	id := h.storeRecord(20, "kunci-uji-0001")
	if got := h.stock(); got != 20 {
		t.Fatalf("stock = %d, want 20", got)
	}
	detail, err := h.service.Get(h.ctx, h.consignor, id)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Drop.Number != "TM-202612-0001" || !detail.CanConfirm || *detail.Items[0].ExpiresOn != time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC) {
		t.Fatalf("detail = %+v", detail.Drop)
	}
	if err := h.service.ConfirmByConsignor(h.ctx, h.consignor, id); err != nil {
		t.Fatal(err)
	}
	if h.status(id) != domain.StatusConfirmed {
		t.Fatal("drop should be confirmed")
	}
}

func TestBR_DRP_07_SameKeyCreatesOneDrop(t *testing.T) {
	h := newDropHarness(t)
	first := h.storeRecord(20, "kunci-uji-ganda")
	second := h.storeRecord(20, "kunci-uji-ganda")
	if first != second || h.stock() != 20 {
		t.Fatalf("idempotency broken: %s %s stock %d", first, second, h.stock())
	}
}

func TestFR_DRP_12_StoreCancelsWithinFifteenMinutes(t *testing.T) {
	h := newDropHarness(t)
	late := h.storeRecord(5, "kunci-uji-lambat")
	early := h.storeRecord(5, "kunci-uji-cepat")
	if err := h.service.CancelByStore(h.ctx, h.store, early); err != nil {
		t.Fatal(err)
	}
	h.clock.Set(tuesdayMorning.Add(16 * time.Minute))
	if err := h.service.CancelByStore(h.ctx, h.store, late); !errors.Is(err, domain.ErrCancelWindowClosed) {
		t.Fatalf("EC-07 late cancel err = %v", err)
	}
	if got := h.stock(); got != 5 {
		t.Fatalf("stock = %d, want 5", got)
	}
}

func TestBR_DRP_08_StoreRecordDeemedAfterFortyEightHours(t *testing.T) {
	h := newDropHarness(t)
	id := h.storeRecord(10, "kunci-uji-diam")
	h.clock.Set(tuesdayMorning.Add(domain.ConfirmWindow))
	if err := h.service.ConfirmByDeadline(h.ctx, id); err != nil {
		t.Fatal(err)
	}
	if h.status(id) != domain.StatusConfirmed {
		t.Fatal("drop should be deemed confirmed")
	}
}

func TestE2E_09_EC_82_WaybillShortfallOpensDispute(t *testing.T) {
	h := newDropHarness(t)
	id := h.waybill(20)
	if got := h.stock(); got != 0 {
		t.Fatalf("BR-DRP-03 stock before receipt = %d", got)
	}
	err := h.service.MarkArrived(h.ctx, h.consignor, id, usecase.ArrivalInput{
		PhotoFileID: h.seed.EvidenceFile(h.consignor.UserID, filesdomain.SourceCamera), IsByCourier: true,
	})
	if err != nil {
		t.Fatalf("mark arrived: %v", err)
	}
	err = h.service.SubmitReceipt(h.ctx, h.store, id, usecase.ReceiptInput{
		Lines:        []usecase.ReceiptLine{{ProductID: h.rotiID, QtyReceived: 17, Condition: "PACKAGING_DAMAGED"}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)},
	})
	if err != nil {
		t.Fatalf("submit receipt: %v", err)
	}
	if h.stock() != 17 || h.status(id) != domain.StatusDisputed {
		t.Fatalf("stock %d status %s", h.stock(), h.status(id))
	}
	assertDropTrail(t, h, id)
}

func assertDropTrail(t *testing.T, h *dropHarness, id uuid.UUID) {
	t.Helper()
	detail, err := h.service.Get(h.ctx, h.consignor, id)
	if err != nil {
		t.Fatal(err)
	}
	kinds := []string{}
	for _, event := range detail.Events {
		kinds = append(kinds, event.Kind)
	}
	want := []string{"CREATED", "DISPATCH_PHOTO", "ARRIVED", "RECEIPT", "DISPUTED"}
	if len(kinds) != len(want) {
		t.Fatalf("FR-DRP-19 events = %v, want %v", kinds, want)
	}
	stages := map[string]int{}
	for _, evidence := range detail.Evidence {
		stages[evidence.Stage]++
	}
	if stages["DISPATCH"] != 1 || stages["RECEIPT"] != 1 || stages["COURIER_HANDOVER"] != 1 {
		t.Fatalf("FR-DRP-20 evidence stages = %v", stages)
	}
	var reason string
	if err := h.pool.QueryRow(h.ctx, `SELECT reason FROM disputes WHERE subject_id = $1 AND respondent_side = 'CONSIGNOR'`, id).Scan(&reason); err != nil || reason != domain.ReasonDamagedOnArrival {
		t.Fatalf("dispute reason = %q err %v", reason, err)
	}
	if broken, err := h.checker.VerifyAllChains(h.ctx); err != nil || broken != 0 {
		t.Fatalf("BR-DRP-20 seal chain broken=%d err=%v", broken, err)
	}
}

func TestEC_83_GalleryPhotoRejectedForDispatch(t *testing.T) {
	h := newDropHarness(t)
	_, err := h.service.CreateWaybill(h.ctx, h.consignor, usecase.WaybillInput{
		PartnershipID: h.partnershipID, Lines: []usecase.LineInput{{ProductID: h.rotiID, Qty: 5}}, DeliveryMethod: domain.DeliverySelf,
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.consignor.UserID, filesdomain.SourceGallery)}, IdempotencyKey: "kunci-uji-galeri",
	})
	if !errors.Is(err, domain.ErrCameraRequired) {
		t.Fatalf("err = %v, want CAMERA_REQUIRED", err)
	}
}

func TestEC_84_WaybillSixHoursBeforeReceivingRejected(t *testing.T) {
	h := newDropHarness(t)
	h.clock.Set(time.Date(2026, 12, 1, 17, 0, 0, 0, time.UTC))
	_, err := h.service.CreateWaybill(h.ctx, h.consignor, usecase.WaybillInput{
		PartnershipID: h.partnershipID, Lines: []usecase.LineInput{{ProductID: h.rotiID, Qty: 5}}, DeliveryMethod: domain.DeliverySelf,
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.consignor.UserID, filesdomain.SourceCamera)}, IdempotencyKey: "kunci-uji-awal",
	})
	var rule kernel.RuleError
	if !errors.As(err, &rule) || rule.Code != "WAYBILL_TOO_EARLY" || rule.Params["jam"] != "06.00" {
		t.Fatalf("err = %v, want WAYBILL_TOO_EARLY at 06.00", err)
	}
}

func TestEC_80_WaybillNeverArrivesCancelledAfterSeventyTwoHours(t *testing.T) {
	h := newDropHarness(t)
	id := h.waybill(10)
	h.clock.Set(tuesdayMorning.Add(domain.TransitCancel))
	if err := h.service.CancelStaleWaybill(h.ctx, id); err != nil {
		t.Fatal(err)
	}
	if h.status(id) != domain.StatusCancelled || h.stock() != 0 {
		t.Fatalf("status %s stock %d", h.status(id), h.stock())
	}
}

func TestBR_DRP_15_DeemedReceiptSkipsSunday(t *testing.T) {
	h := newDropHarness(t)
	h.clock.Set(time.Date(2026, 12, 4, 23, 30, 0, 0, time.UTC))
	id := h.waybill(8)
	if err := h.service.OpenReceipt(h.ctx, h.store, id); err != nil {
		t.Fatal(err)
	}
	h.clock.Set(time.Date(2026, 12, 6, 23, 30, 0, 0, time.UTC))
	if err := h.service.ConfirmByDeadline(h.ctx, id); err != nil {
		t.Fatal(err)
	}
	if h.status(id) != domain.StatusArrived {
		t.Fatal("deadline must not run on Sunday")
	}
	h.clock.Set(time.Date(2026, 12, 7, 23, 30, 0, 0, time.UTC))
	if err := h.service.ConfirmByDeadline(h.ctx, id); err != nil {
		t.Fatal(err)
	}
	if h.status(id) != domain.StatusConfirmed || h.stock() != 8 {
		t.Fatalf("EC-09 status %s stock %d", h.status(id), h.stock())
	}
}

func TestEC_85_InPersonReceiptConfirmsShortfallWithoutDispute(t *testing.T) {
	h := newDropHarness(t)
	id := h.waybill(20)
	err := h.service.SubmitReceipt(h.ctx, h.store, id, usecase.ReceiptInput{
		Lines: []usecase.ReceiptLine{{ProductID: h.rotiID, QtyReceived: 18, Condition: domain.ConditionGood}}, IsInPerson: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if h.status(id) != domain.StatusConfirmed || h.stock() != 18 {
		t.Fatalf("status %s stock %d", h.status(id), h.stock())
	}
}

func TestBR_DRP_14_MarkArrivedOnClosedDayRejected(t *testing.T) {
	h := newDropHarness(t)
	id := h.waybill(5)
	h.clock.Set(time.Date(2026, 12, 6, 2, 0, 0, 0, time.UTC))
	err := h.service.MarkArrived(h.ctx, h.consignor, id, usecase.ArrivalInput{PhotoFileID: h.seed.EvidenceFile(h.consignor.UserID, filesdomain.SourceCamera)})
	if !errors.Is(err, domain.ErrStoreClosed) {
		t.Fatalf("err = %v, want STORE_CLOSED", err)
	}
}

func TestBR_DRP_01_RulesAndIsolation(t *testing.T) {
	h := newDropHarness(t)
	id := h.storeRecord(3, "kunci-uji-isolasi")
	stranger := usecase.Actor{UserID: h.seed.User("Dewi Lestari")}
	h.seed.Organization(testkit.Organization{Owner: stranger.UserID, Type: "STORE", Name: "Toko Dewi", CityCode: testkit.CitySemarang})
	if _, err := h.service.Get(h.ctx, stranger, id); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("stranger err = %v", err)
	}
	_, err := h.service.RecordByStore(h.ctx, h.store, usecase.StoreRecordInput{
		PartnershipID: h.partnershipID, Lines: []usecase.LineInput{{ProductID: uuid.New(), Qty: 3}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)}, IdempotencyKey: "kunci-uji-produk",
	})
	if !errors.Is(err, domain.ErrNotInAgreement) {
		t.Fatalf("unknown product err = %v", err)
	}
	if err := h.service.RejectByConsignor(h.ctx, h.consignor, id, usecase.RejectInput{
		Rejection: domain.Rejection{Reason: domain.ReasonQtyMismatch, Note: "Saya menitipkan empat bungkus roti hari ini."},
		Proposal:  map[string]int64{h.rotiID.String(): 4},
	}); err != nil {
		t.Fatal(err)
	}
	if h.status(id) != domain.StatusDisputed {
		t.Fatal("rejected drop should be disputed")
	}
}
