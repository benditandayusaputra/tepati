//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	disputedomain "github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func signer(actor usecase.Actor) disputeusecase.Actor {
	return disputeusecase.Actor{UserID: actor.UserID, IsVerified: true, HasFreshStepUp: true}
}

func (h *countHarness) disputeOf(countID uuid.UUID) disputeusecase.Record {
	h.t.Helper()
	page, _, err := h.disputes.List(h.ctx, signer(h.store), disputeusecase.Filter{SubjectID: &countID})
	records := page.Items
	if err != nil || len(records) != 1 {
		h.t.Fatalf("disputes of count = %d, %v", len(records), err)
	}
	return records[0]
}

func (h *countHarness) settlementAmounts() map[string]int64 {
	h.t.Helper()
	page, err := h.settlements.List(h.ctx, settlementusecase.Actor(h.store), settlementusecase.Filter{})
	summaries := page.Items
	if err != nil {
		h.t.Fatal(err)
	}
	amounts := map[string]int64{}
	for _, summary := range summaries {
		amounts[summary.Kind+":"+summary.Status] += summary.Bill.AmountDue
	}
	return amounts
}

func (h *countHarness) rejectReturned(countID uuid.UUID, returned int64) {
	h.t.Helper()
	err := h.counts.Reject(h.ctx, h.consignor, countID, usecase.RejectInput{
		Reason: "RETURNED_QTY_WRONG", Note: "Retur yang saya terima hanya satu roti.", Proposal: map[string]int64{h.rotiID.String(): returned},
	})
	if err != nil {
		h.t.Fatal(err)
	}
}

func TestE2E_05_AlurD_ReturnedCorrectionIssuesSupplementary(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	countID, err := h.count(h.store, rotiLine(h.rotiID, 20, 2, 2))
	if err != nil {
		t.Fatal(err)
	}
	h.rejectReturned(countID, 1)
	if amounts := h.settlementAmounts(); amounts["REGULAR:ISSUED"] != 31500 {
		t.Fatalf("settlement during dispute = %v, want 31500 payable", amounts)
	}
	dispute := h.disputeOf(countID)
	if err := h.disputes.Accept(h.ctx, signer(h.store), dispute.ID); err != nil {
		t.Fatal(err)
	}
	amounts := h.settlementAmounts()
	if amounts["REGULAR:ISSUED"] != 31500 || amounts["SUPPLEMENTARY:ISSUED"] != 1750 {
		t.Fatalf("after correction = %v, want 31500 and supplementary 1750", amounts)
	}
	detail, err := h.disputes.Get(h.ctx, signer(h.consignor), dispute.ID)
	if err != nil || detail.Record.State.Status != disputedomain.StatusAccepted || detail.Correction == nil || detail.Record.SealCode == "" {
		t.Fatalf("resolved dispute = %+v, %v", detail.Record, err)
	}
}

func TestBR_DSP_14_AcceptNeedsFreshStepUp(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	countID, err := h.count(h.store, rotiLine(h.rotiID, 20, 2, 2))
	if err != nil {
		t.Fatal(err)
	}
	h.rejectReturned(countID, 1)
	stale := disputeusecase.Actor{UserID: h.store.UserID, IsVerified: true}
	if err := h.disputes.Accept(h.ctx, stale, h.disputeOf(countID).ID); !errors.Is(err, kernel.ErrStepUpRequired) {
		t.Fatalf("accept without step up = %v", err)
	}
}

func TestBR_DSP_05_SilenceOnBoundedProposalIsDeemed(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	countID, err := h.count(h.store, rotiLine(h.rotiID, 20, 2, 2))
	if err != nil {
		t.Fatal(err)
	}
	h.rejectReturned(countID, 1)
	dispute := h.disputeOf(countID)
	h.clock.Set(h.clock.Now().Add(disputedomain.RespondWindow))
	if err := h.disputes.RespondDeadline(h.ctx, dispute.ID); err != nil {
		t.Fatal(err)
	}
	if got := h.disputeOf(countID); got.State.Status != disputedomain.StatusDeemed {
		t.Fatalf("status = %s, want deemed", got.State.Status)
	}
	if amounts := h.settlementAmounts(); amounts["SUPPLEMENTARY:ISSUED"] != 1750 {
		t.Fatalf("deemed correction settlements = %v", amounts)
	}
}

func TestBR_DSP_07_ValueSilenceEscalatesThenClosesUnresolved(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	countID, err := h.count(h.store, rotiLine(h.rotiID, 20, 10, 0))
	if err != nil {
		t.Fatal(err)
	}
	err = h.counts.Reject(h.ctx, h.consignor, countID, usecase.RejectInput{
		Reason: "REMAINING_QTY_WRONG", Note: "Sisa di rak saat saya datang hanya dua.", Proposal: map[string]int64{h.rotiID.String(): 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	before := h.settlementAmounts()
	dispute := h.disputeOf(countID)
	h.clock.Set(h.clock.Now().Add(disputedomain.RespondWindow))
	if err := h.disputes.RespondDeadline(h.ctx, dispute.ID); err != nil {
		t.Fatal(err)
	}
	if got := h.disputeOf(countID); got.State.Status != disputedomain.StatusEscalated {
		t.Fatalf("status = %s, want escalated", got.State.Status)
	}
	h.clock.Set(h.clock.Now().Add(disputedomain.EscalationWindow))
	if err := h.disputes.EscalationDeadline(h.ctx, dispute.ID); err != nil {
		t.Fatal(err)
	}
	if got := h.disputeOf(countID); got.State.Status != disputedomain.StatusUnresolved {
		t.Fatalf("status = %s, want closed unresolved", got.State.Status)
	}
	if after := h.settlementAmounts(); after["REGULAR:ISSUED"] != before["REGULAR:ISSUED"] || after["SUPPLEMENTARY:ISSUED"] != 0 {
		t.Fatalf("original record must stand: before %v after %v", before, after)
	}
}

func TestBR_STL_22_StoreRejectionReplacesWeeklySettlement(t *testing.T) {
	h := newCountHarness(t, "WEEKLY")
	h.drop(20)
	if _, err := h.count(h.store, rotiLine(h.rotiID, 20, 15, 0)); err != nil {
		t.Fatal(err)
	}
	byConsignor, err := h.count(h.consignor, rotiLine(h.rotiID, 15, 12, 0))
	if err != nil {
		t.Fatal(err)
	}
	h.clock.Set(time.Date(2026, 12, 6, 17, 10, 0, 0, time.UTC))
	if err := h.settlements.IssuePeriodic(h.ctx, "Asia/Jakarta"); err != nil {
		t.Fatal(err)
	}
	err = h.counts.Reject(h.ctx, h.store, byConsignor, usecase.RejectInput{
		Reason: "REMAINING_QTY_WRONG", Note: "Sisa di rak masih tiga belas bungkus.", Proposal: map[string]int64{h.rotiID.String(): 13},
	})
	if err != nil {
		t.Fatal(err)
	}
	amounts := h.settlementAmounts()
	if amounts["REPLACEMENT:ISSUED"] != 5*1750 || amounts["REGULAR:REPLACED"] != 8*1750 {
		t.Fatalf("after store rejection = %v", amounts)
	}
	if err := h.disputes.Withdraw(h.ctx, signer(h.store), h.disputeOf(byConsignor).ID); err != nil {
		t.Fatal(err)
	}
	if amounts := h.settlementAmounts(); amounts["SUPPLEMENTARY:ISSUED"] != 3*1750 {
		t.Fatalf("released hold settlements = %v", amounts)
	}
}

func TestBR_DSP_09_NextCountSupersedesRemainingDispute(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	countID, err := h.count(h.store, rotiLine(h.rotiID, 20, 10, 0))
	if err != nil {
		t.Fatal(err)
	}
	err = h.counts.Reject(h.ctx, h.consignor, countID, usecase.RejectInput{
		Reason: "REMAINING_QTY_WRONG", Note: "Sisa di rak saat saya datang hanya sembilan.", Proposal: map[string]int64{h.rotiID.String(): 9},
	})
	if err != nil {
		t.Fatal(err)
	}
	h.clock.Set(h.clock.Now().Add(time.Hour))
	if _, err := h.count(h.store, rotiLine(h.rotiID, 10, 6, 0)); err != nil {
		t.Fatal(err)
	}
	if got := h.disputeOf(countID); got.State.Status != disputedomain.StatusSuperseded {
		t.Fatalf("status = %s, want superseded", got.State.Status)
	}
}

func TestBR_DSP_IsolationStrangerGetsNotFound(t *testing.T) {
	h := newCountHarness(t, "ON_COUNT")
	h.drop(20)
	countID, err := h.count(h.store, rotiLine(h.rotiID, 20, 2, 2))
	if err != nil {
		t.Fatal(err)
	}
	h.rejectReturned(countID, 1)
	stranger := disputeusecase.Actor{UserID: h.seed.User("Dewi Lestari"), IsVerified: true, HasFreshStepUp: true}
	h.seed.Organization(testkit.Organization{Owner: stranger.UserID, Type: "STORE", Name: "Toko Dewi", CityCode: testkit.CitySemarang})
	if _, err := h.disputes.Get(h.ctx, stranger, h.disputeOf(countID).ID); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("stranger get = %v", err)
	}
	if err := h.disputes.Withdraw(h.ctx, stranger, h.disputeOf(countID).ID); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("stranger withdraw = %v", err)
	}
}
