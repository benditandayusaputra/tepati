//go:build integration

package usecase_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/canonical"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *dropHarness) consignorCode(key string, qty int) string {
	h.t.Helper()
	payload := map[string]any{
		"v": 1, "type": "DROP", "client_id": key, "partnership_id": h.partnershipID.String(),
		"lines": []any{map[string]any{"product_id": h.rotiID.String(), "qty": qty}},
	}
	_, hash, err := canonical.Hash(payload)
	if err != nil {
		h.t.Fatal(err)
	}
	secret := kernel.InPersonKey([]byte(testkit.InPersonMaster), h.consignor.UserID.String(), 1)
	return kernel.InPersonCode(secret, hash, kernel.InPersonStepOf(h.clock.Now()))
}

func (h *dropHarness) recordWithCode(key string, qty int, code string) uuid.UUID {
	h.t.Helper()
	id, err := h.service.RecordByStore(h.ctx, h.store, usecase.StoreRecordInput{
		PartnershipID: h.partnershipID, Lines: []usecase.LineInput{{ProductID: h.rotiID, Qty: qty}},
		PhotoFileIDs:   []uuid.UUID{h.seed.EvidenceFile(h.store.UserID, filesdomain.SourceCamera)},
		IdempotencyKey: key, InPersonCode: code,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return id
}

func TestFR_KLG_06_07_ValidCodeConfirmsDropForApprover(t *testing.T) {
	h := newDropHarness(t)
	key := "titipan-luring-0001"
	id := h.recordWithCode(key, 20, h.consignorCode(key, 20))
	detail, err := h.service.Get(h.ctx, h.consignor, id)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Drop.Status != domain.StatusConfirmed || detail.Drop.ConfirmMethod != domain.ConfirmInPerson {
		t.Fatalf("drop = %s by %s, want confirmed in person", detail.Drop.Status, detail.Drop.ConfirmMethod)
	}
}

func TestBR_KLG_03_05_ChangedQuantityLeavesDropWaiting(t *testing.T) {
	h := newDropHarness(t)
	key := "titipan-luring-0002"
	id := h.recordWithCode(key, 21, h.consignorCode(key, 20))
	if h.status(id) != domain.StatusRecorded {
		t.Fatalf("status = %s, want recorded and waiting", h.status(id))
	}
}
