//go:build integration

package usecase_test

import (
	"testing"

	"github.com/google/uuid"

	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *partnershipHarness) disputedCount(t *testing.T, ops disputeOps) uuid.UUID {
	t.Helper()
	_, err := ops.drops.RecordByStore(h.ctx, dropusecase.Actor(h.store), dropusecase.StoreRecordInput{
		PartnershipID: h.partnershipID, Lines: []dropusecase.LineInput{{ProductID: h.rotiID, Qty: 10}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)}, IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		t.Fatal(err)
	}
	countID, err := ops.counts.Record(h.ctx, countusecase.Actor(h.store), countusecase.RecordInput{
		PartnershipID: h.partnershipID, IdempotencyKey: uuid.NewString(),
		Lines: []countusecase.LineInput{{ProductID: h.rotiID, ExpectedQty: 10, RemainingQty: 4}},
	})
	if err != nil {
		t.Fatal(err)
	}
	err = ops.counts.Reject(h.ctx, countusecase.Actor(h.consignor), countID, countusecase.RejectInput{
		Reason: "REMAINING_QTY_WRONG", Note: "Sisa roti di rak tinggal dua.", Proposal: map[string]int64{h.rotiID.String(): 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	page, _, err := ops.disputes.List(h.ctx, disputeActor(h.store), disputeusecase.Filter{SubjectID: &countID})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("disputes of count = %+v, %v", page.Items, err)
	}
	return page.Items[0].ID
}

type disputeOps struct {
	drops    *dropusecase.Service
	counts   *countusecase.Service
	disputes *disputeusecase.Service
}

func disputeActor(actor usecase.Actor) disputeusecase.Actor {
	return disputeusecase.Actor{UserID: actor.UserID, IsVerified: true, HasFreshStepUp: true}
}

func (h *partnershipHarness) openDisputes(t *testing.T) int64 {
	t.Helper()
	summaries, err := h.service.List(h.ctx, h.consignor)
	if err != nil || len(summaries) != 1 {
		t.Fatalf("summaries = %+v err %v", summaries, err)
	}
	return summaries[0].Balances.OpenDisputes
}

func TestFR_PRT_01_OpenDisputesCountEscalatedNotWithdrawn(t *testing.T) {
	h := newPartnershipHarness(t)
	all := testkit.NewOperations(t, h.seed.Pool, testkit.NewClock(partneredAt))
	ops := disputeOps{drops: all.Drops, counts: all.Counts, disputes: all.Disputes}
	disputeID := h.disputedCount(t, ops)
	if open := h.openDisputes(t); open != 1 {
		t.Fatalf("open dispute counts %d, want 1", open)
	}
	if err := ops.disputes.Maintain(h.ctx, disputeActor(h.store), disputeID, "Sisa sudah dihitung bersama pegawai."); err != nil {
		t.Fatal(err)
	}
	if open := h.openDisputes(t); open != 1 {
		t.Fatalf("escalated dispute counts %d, want 1", open)
	}
	if err := ops.disputes.Withdraw(h.ctx, disputeActor(h.consignor), disputeID); err != nil {
		t.Fatal(err)
	}
	if open := h.openDisputes(t); open != 0 {
		t.Fatalf("withdrawn dispute counts %d, want 0", open)
	}
}
