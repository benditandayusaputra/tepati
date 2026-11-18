//go:build integration

package usecase_test

import (
	"testing"

	"github.com/google/uuid"

	disputedomain "github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
)

func (h *dropHarness) shortReceipt(declared, received int) (uuid.UUID, uuid.UUID) {
	h.t.Helper()
	id := h.waybill(declared)
	err := h.service.MarkArrived(h.ctx, h.consignor, id, usecase.ArrivalInput{PhotoFileID: h.seed.EvidenceFile(h.consignor.UserID, filesdomain.SourceCamera)})
	if err != nil {
		h.t.Fatal(err)
	}
	err = h.service.SubmitReceipt(h.ctx, h.store, id, usecase.ReceiptInput{
		Lines:        []usecase.ReceiptLine{{ProductID: h.rotiID, QtyReceived: received, Condition: "PACKAGING_DAMAGED"}},
		PhotoFileIDs: []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)},
	})
	if err != nil {
		h.t.Fatal(err)
	}
	page, _, err := h.disputes.List(h.ctx, disputeusecase.Actor{UserID: h.store.UserID}, disputeusecase.Filter{SubjectID: &id})
	records := page.Items
	if err != nil || len(records) != 1 {
		h.t.Fatalf("receipt disputes = %d, %v", len(records), err)
	}
	return id, records[0].ID
}

func TestDSP_15_6_AcceptedShortfallKeepsReceivedStock(t *testing.T) {
	h := newDropHarness(t)
	id, disputeID := h.shortReceipt(20, 18)
	consignor := disputeusecase.Actor{UserID: h.consignor.UserID, IsVerified: true, HasFreshStepUp: true}
	if err := h.disputes.Accept(h.ctx, consignor, disputeID); err != nil {
		t.Fatal(err)
	}
	if h.stock() != 18 || h.status(id) != domain.StatusResolved {
		t.Fatalf("stock %d status %s", h.stock(), h.status(id))
	}
}

func TestBR_DSP_07_UnresolvedShortfallRestoresWaybillQuantity(t *testing.T) {
	h := newDropHarness(t)
	id, disputeID := h.shortReceipt(20, 10)
	consignor := disputeusecase.Actor{UserID: h.consignor.UserID}
	if err := h.disputes.Maintain(h.ctx, consignor, disputeID, "Saya menyerahkan dua puluh roti utuh ke kurir."); err != nil {
		t.Fatal(err)
	}
	h.clock.Set(h.clock.Now().Add(disputedomain.EscalationWindow))
	if err := h.disputes.EscalationDeadline(h.ctx, disputeID); err != nil {
		t.Fatal(err)
	}
	if h.stock() != 20 || h.status(id) != domain.StatusResolved {
		t.Fatalf("original waybill must stand: stock %d status %s", h.stock(), h.status(id))
	}
}
