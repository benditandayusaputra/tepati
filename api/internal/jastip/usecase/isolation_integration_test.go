//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/files/adapter/store/filesdb"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

func validSessionInput() usecase.SessionInput {
	return usecase.SessionInput{SessionInput: domain.SessionInput{
		Title: "Jastip Malang ke Jakarta", OrderDeadline: jastipNow.Add(2 * time.Hour), ShopStart: jastipNow.Add(3 * time.Hour),
		ShopEnd: jastipNow.Add(27 * time.Hour), ArriveFrom: time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), ArriveTo: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		Handover: domain.HandMeetup, Schemes: []string{domain.SchemeFull}, OrderQuota: 5, UnitQuota: 20,
		Terms: domain.Terms{FeeModel: domain.FeePercent, FeeBPS: 1000},
	}}
}

type isolationCase struct {
	name string
	call func(usecase.Actor) error
}

func (h *harness) jastiperCalls(orderID, paymentID uuid.UUID) []isolationCase {
	reason := "Bukti transfer tidak terbaca"
	return []isolationCase{
		{"UpdateDraft", func(a usecase.Actor) error { return h.jastip.UpdateDraft(h.ctx, a, h.session, validSessionInput()) }},
		{"AdjustSession", func(a usecase.Actor) error {
			return h.jastip.AdjustSession(h.ctx, a, usecase.AdjustInput{SessionID: h.session})
		}},
		{"CloseSession", func(a usecase.Actor) error { return h.jastip.CloseSession(h.ctx, a, h.session) }},
		{"CancelSession", func(a usecase.Actor) error {
			return h.jastip.CancelSession(h.ctx, signer(a.UserID), usecase.CancelSessionInput{SessionID: h.session, Reason: reason})
		}},
		{"DuplicateSession", func(a usecase.Actor) error { _, err := h.jastip.DuplicateSession(h.ctx, a, h.session); return err }},
		{"UpdateItem", func(a usecase.Actor) error {
			return h.jastip.UpdateItem(h.ctx, a, usecase.Item{ID: h.items[0], Name: "Apel Batu", Estimate: 30_000})
		}},
		{"DeleteItem", func(a usecase.Actor) error { return h.jastip.DeleteItem(h.ctx, a, h.items[0]) }},
		{"ShoppingList", func(a usecase.Actor) error { _, err := h.jastip.ShoppingList(h.ctx, a, h.session); return err }},
		{"DeclareDefault", func(a usecase.Actor) error { return h.jastip.DeclareDefault(h.ctx, a, orderID) }},
		{"ReplyReview", func(a usecase.Actor) error { return h.jastip.ReplyReview(h.ctx, a, orderID, "Terima kasih.") }},
		{"RejectPayment", func(a usecase.Actor) error {
			return h.jastip.RejectPayment(h.ctx, a, usecase.RejectInput{PaymentID: paymentID, Reason: reason})
		}},
		{"CancelOrder", func(a usecase.Actor) error { return h.cancelOrder(a, orderID) }},
	}
}

func TestBR_AUTHZ_02_JastipManageEndpointsReturnNotFoundToOthers(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.j1Order(buyer.UserID)
	paymentID := h.pay(buyer.UserID, orderID)
	other, _ := h.secondJastiper()
	stranger := usecase.Actor{UserID: h.seed.User("Orang Lain")}
	anotherBuyer := usecase.Actor{UserID: h.seed.User("Ayu Lestari")}
	calls := append(h.jastiperCalls(orderID, paymentID), h.buyerCalls(h.view(buyer, orderID).Order.Lines[0].ID, orderID, paymentID)...)
	for _, call := range calls {
		for _, outsider := range []usecase.Actor{other, stranger, anotherBuyer} {
			if err := call.call(outsider); !errors.Is(err, kernel.ErrNotFound) {
				t.Fatalf("%s by outsider err = %v", call.name, err)
			}
		}
	}
	h.expectOwnListsOnly(other, stranger)
	if status := h.view(buyer, orderID).Order.Status; status != domain.OrderAgreed {
		t.Fatalf("order changed by outsiders: %s", status)
	}
}

func (h *harness) buyerCalls(lineID, orderID, paymentID uuid.UUID) []isolationCase {
	return []isolationCase{
		{"CancelLine", func(a usecase.Actor) error { return h.jastip.CancelLine(h.ctx, a, lineID) }},
		{"RejectRefund", func(a usecase.Actor) error {
			return h.jastip.RejectRefund(h.ctx, a, usecase.RejectInput{PaymentID: paymentID, Reason: "Uang belum masuk"})
		}},
		{"CancelOrderAsBuyer", func(a usecase.Actor) error { return h.cancelOrder(a, orderID) }},
	}
}

func (h *harness) expectOwnListsOnly(other, stranger usecase.Actor) {
	t := h.t
	t.Helper()
	if orders, err := h.jastip.JastiperOrders(h.ctx, other); err != nil || len(orders) != 0 {
		t.Fatalf("other jastiper orders = %d %v", len(orders), err)
	}
	if money, err := h.jastip.Money(h.ctx, other); err != nil || len(money.Payments) != 0 || len(money.RefundsOwed) != 0 {
		t.Fatalf("other jastiper money = %+v %v", money, err)
	}
	if _, err := h.jastip.Money(h.ctx, stranger); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("stranger money err = %v", err)
	}
	if _, err := h.jastip.JastiperOrders(h.ctx, stranger); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("stranger orders err = %v", err)
	}
}

func (h *harness) isShared(fileID, userID uuid.UUID) bool {
	h.t.Helper()
	shared, err := filesdb.New(h.pool).IsFileSharedWithUser(h.ctx, filesdb.IsFileSharedWithUserParams{FileID: fileID, UserID: userID})
	h.must(err)
	return shared
}

func TestBR_AUTHZ_02_JastipProofSharedOnlyWithParties(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	buyer := usecase.Actor{UserID: h.seed.User("Dimas Saputra")}
	orderID := h.j1Order(buyer.UserID)
	proof := h.seed.EvidenceFile(buyer.UserID, filesdomain.SourceCamera)
	paymentID, err := h.jastip.Pay(h.ctx, buyer, usecase.PaymentInput{OrderID: orderID, Method: "BANK_TRANSFER", ProofFileID: &proof})
	h.must(err)
	other, _ := h.secondJastiper()
	anotherBuyer, stranger := h.seed.User("Ayu Lestari"), h.seed.User("Orang Lain")
	if !h.isShared(proof, h.jastiper.UserID) || h.isShared(proof, other.UserID) || h.isShared(proof, anotherBuyer) || h.isShared(proof, stranger) {
		t.Fatal("payment proof shared with the wrong people")
	}
	h.must(h.jastip.ConfirmPayment(h.ctx, h.jastiper, paymentID))
	h.must(h.cancelOrder(buyer, orderID))
	refundProof := h.seed.EvidenceFile(h.jastiper.UserID, filesdomain.SourceCamera)
	_, err = h.jastip.RecordRefund(h.ctx, h.jastiper, usecase.PaymentInput{OrderID: orderID, Method: "BANK_TRANSFER", ProofFileID: &refundProof})
	h.must(err)
	if !h.isShared(refundProof, buyer.UserID) || h.isShared(refundProof, anotherBuyer) {
		t.Fatal("refund proof not shared with the buyer only")
	}
}
