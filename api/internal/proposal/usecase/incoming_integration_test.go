//go:build integration

package usecase_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
)

func (h *proposalHarness) isIncoming(actor usecase.Actor, proposalID uuid.UUID) bool {
	h.t.Helper()
	summaries, err := h.service.List(h.ctx, actor)
	if err != nil || len(summaries) != 1 || summaries[0].ID != proposalID {
		h.t.Fatalf("summaries = %+v err %v", summaries, err)
	}
	detail, err := h.service.Get(h.ctx, actor, proposalID)
	if err != nil || detail.IsIncoming != summaries[0].IsIncoming {
		h.t.Fatalf("detail incoming %v differs from list %v, err %v", detail.IsIncoming, summaries[0].IsIncoming, err)
	}
	return summaries[0].IsIncoming
}

func TestFR_PRP_08_ListKeepsDirectionAfterRevision(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	if err := h.service.Counter(h.ctx, h.store, id, h.rotiOffer(1750)); err != nil {
		t.Fatal(err)
	}
	if h.isIncoming(h.consignor, id) {
		t.Fatal("the consignor wrote the first revision, so the proposal is outgoing for the consignor")
	}
	if !h.isIncoming(h.store, id) {
		t.Fatal("the store received the proposal, so it stays incoming after the store counters")
	}
}
