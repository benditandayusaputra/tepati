//go:build integration

package usecase_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	disputedomain "github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

func (h *settlementHarness) signer(actor usecase.Actor) disputeusecase.Actor {
	return disputeusecase.Actor{UserID: actor.UserID, IsVerified: true, HasFreshStepUp: true}
}

func (h *settlementHarness) related(settlementID uuid.UUID, kind string) usecase.Related {
	h.t.Helper()
	for _, related := range h.detail(settlementID).Related {
		if related.Kind == kind {
			return related
		}
	}
	h.t.Fatalf("no %s settlement related to %s", kind, settlementID)
	return usecase.Related{}
}

func TestBR_STL_21_StoreValueDisputeBlocksPaymentThenReplaces(t *testing.T) {
	h := newSettlementHarness(t)
	id := h.sellThree()
	disputeID, err := h.service.DisputeValue(h.ctx, h.store, id, usecase.ValueDisputeInput{
		Reason: "AMOUNT_TOO_HIGH", Note: "Harga jual sudah turun sejak minggu lalu.", Amount: 687,
	})
	if err != nil {
		t.Fatal(err)
	}
	if h.detail(id).Status != domain.StatusDisputed {
		t.Fatal("store value dispute should mark settlement disputed")
	}
	_, err = h.service.RecordPayment(h.ctx, h.store, id, usecase.PaymentInput{Amount: 1000, Method: domain.MethodCash, IdempotencyKey: "kunci-bayar-sanggah"})
	if !errors.Is(err, domain.ErrNotPayable) {
		t.Fatalf("payment during dispute = %v", err)
	}
	if err := h.disputes.Accept(h.ctx, h.signer(h.consignor), disputeID); err != nil {
		t.Fatal(err)
	}
	if h.detail(id).Status != domain.StatusReplaced {
		t.Fatal("settlement should be replaced")
	}
	if replacement := h.related(id, domain.KindReplacement); replacement.AmountDue != 55000 {
		t.Fatalf("replacement = %+v, want 55000", replacement)
	}
}

func TestBR_STL_21_WithdrawnStoreDisputeReturnsToIssued(t *testing.T) {
	h := newSettlementHarness(t)
	id := h.sellThree()
	disputeID, err := h.service.DisputeValue(h.ctx, h.store, id, usecase.ValueDisputeInput{
		Reason: "AMOUNT_TOO_HIGH", Note: "Harga jual sudah turun sejak minggu lalu.", Amount: 687,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.disputes.Withdraw(h.ctx, h.signer(h.store), disputeID); err != nil {
		t.Fatal(err)
	}
	if detail := h.detail(id); detail.Status != domain.StatusIssued {
		t.Fatalf("status = %s, want issued", detail.Status)
	}
}

func TestFR_STL_11_ConsignorTermsDisputeStaysPayableAndAddsSupplementary(t *testing.T) {
	h := newSettlementHarness(t)
	id := h.sellThree()
	disputeID, err := h.service.DisputeValue(h.ctx, h.consignor, id, usecase.ValueDisputeInput{
		Reason: "TERMS_WRONG", Note: "Komisi di Kesepakatan 15 persen, bukan 17,5 persen.", Amount: 1688,
	})
	if err != nil {
		t.Fatal(err)
	}
	if detail := h.detail(id); detail.Status != domain.StatusIssued || !detail.CanReceiveCash {
		t.Fatalf("consignor dispute must keep settlement payable: %+v", detail.Summary)
	}
	if err := h.disputes.Accept(h.ctx, h.signer(h.store), disputeID); err != nil {
		t.Fatal(err)
	}
	if supplementary := h.related(id, domain.KindSupplementary); supplementary.AmountDue != 1688 {
		t.Fatalf("supplementary = %+v, want 1688", supplementary)
	}
	if detail, err := h.disputes.Get(h.ctx, h.signer(h.store), disputeID); err != nil || detail.Record.State.Status != disputedomain.StatusAccepted {
		t.Fatalf("dispute = %+v, %v", detail.Record.State, err)
	}
}

func TestBR_STL_18_PaidSettlementCannotBeDisputed(t *testing.T) {
	h := newSettlementHarness(t)
	id := h.sellThree()
	if _, err := h.service.ReceiveCash(h.ctx, h.consignor, id, usecase.PaymentInput{Amount: 10000}); err != nil {
		t.Fatal(err)
	}
	_, err := h.service.DisputeValue(h.ctx, h.consignor, id, usecase.ValueDisputeInput{
		Reason: "TERMS_WRONG", Note: "Komisi di Kesepakatan 15 persen, bukan 17,5 persen.", Amount: 1688,
	})
	if !errors.Is(err, domain.ErrNotDisputable) {
		t.Fatalf("dispute after confirmed payment = %v", err)
	}
}
