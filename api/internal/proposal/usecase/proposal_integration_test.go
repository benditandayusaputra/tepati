//go:build integration

package usecase_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func TestE2E_03_AlurA_CounterThenAcceptCreatesPartnership(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	if err := h.service.Counter(h.ctx, h.store, id, h.rotiOffer(1750)); err != nil {
		t.Fatalf("counter: %v", err)
	}
	detail, err := h.service.Get(h.ctx, h.consignor, id)
	if err != nil {
		t.Fatal(err)
	}
	if !detail.IsMyTurn || len(detail.Revisions) != 2 {
		t.Fatalf("after counter: turn=%v revisions=%d", detail.IsMyTurn, len(detail.Revisions))
	}
	changes := detail.Revisions[1].ChangedItems
	if len(changes) != 1 || changes[0].Fields[0] != "deposit_price" {
		t.Fatalf("FR-PRP-06 diff = %+v", changes)
	}
	h.clock.Set(proposedAt.Add(time.Hour))
	if err := h.service.Accept(h.ctx, h.consignor, id, true); err != nil {
		t.Fatalf("accept: %v", err)
	}
	assertPartnershipOpened(t, h)
}

func assertPartnershipOpened(t *testing.T, h *proposalHarness) {
	t.Helper()
	if got := h.count(`SELECT count(*) FROM partnerships WHERE status = 'ACTIVE' AND consignor_org_id = $1`, h.consignorID); got != 1 {
		t.Fatalf("BR-PRP-03 active partnerships = %d", got)
	}
	query := `SELECT ai.deposit_price FROM agreement_items ai JOIN agreements a ON a.id = ai.agreement_id
		JOIN partnerships p ON p.id = a.partnership_id WHERE p.consignor_org_id = $1 AND a.version = 1 AND a.status = 'ACTIVE'`
	if got := h.count(query, h.consignorID); got != 1750 {
		t.Fatalf("agreement deposit = %d, want 1750", got)
	}
	if got := h.count(`SELECT count(*) FROM documents WHERE status = 'VOID'`); got != 1 {
		t.Fatalf("countered offer should be void, got %d", got)
	}
	if got := h.count(`SELECT count(*) FROM documents WHERE status = 'EFFECTIVE' AND pdf_sha256 IS NOT NULL AND number LIKE 'PKS-%'`); got != 1 {
		t.Fatalf("effective agreement documents = %d", got)
	}
	if got := h.count(`SELECT count(*) FROM notifications`); got != 3 {
		t.Fatalf("notifications = %d, want 3", got)
	}
}

func TestBR_PRP_02_AuthorWaitsForOtherParty(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	err := h.service.Accept(h.ctx, h.consignor, id, true)
	var rule kernel.RuleError
	if !errors.As(err, &rule) || rule.Code != "NOT_YOUR_TURN" || rule.Params["pihak"] != "Warung Bu Sri" {
		t.Fatalf("err = %v, want NOT_YOUR_TURN from Warung Bu Sri", err)
	}
}

func TestBR_PRP_11_EC_01_ConcurrentAcceptsProcessOnce(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	var wg sync.WaitGroup
	results := make([]error, 2)
	for index := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[index] = h.service.Accept(h.ctx, h.store, id, true)
		}()
	}
	wg.Wait()
	succeeded := 0
	for _, err := range results {
		if err == nil {
			succeeded++
		} else if !errors.Is(err, domain.ErrAlreadyDecided) {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 {
		t.Fatalf("succeeded = %d, want 1", succeeded)
	}
}

func TestBR_PRP_04_05_OnePairOneOpenProposalAndPartnership(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	_, err := h.service.Submit(h.ctx, h.store, usecase.SubmitInput{TargetOrgID: h.consignorID, Kind: domain.KindNew, Offer: h.rotiOffer(1700)})
	if !errors.Is(err, domain.ErrAlreadyOpen) {
		t.Fatalf("second open proposal err = %v", err)
	}
	if err := h.service.Accept(h.ctx, h.store, id, true); err != nil {
		t.Fatal(err)
	}
	_, err = h.service.Submit(h.ctx, h.consignor, usecase.SubmitInput{TargetOrgID: h.storeID, Kind: domain.KindNew, Offer: h.rotiOffer(1700)})
	if !errors.Is(err, domain.ErrPartnershipExists) {
		t.Fatalf("proposal with active partnership err = %v", err)
	}
}

func TestBR_PRP_06_DeclineStartsSevenDayCooldown(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	if err := h.service.Decline(h.ctx, h.store, id, "Rak roti sudah penuh."); err != nil {
		t.Fatal(err)
	}
	_, err := h.service.Submit(h.ctx, h.consignor, usecase.SubmitInput{TargetOrgID: h.storeID, Kind: domain.KindNew, Offer: h.rotiOffer(1800)})
	if !errors.Is(err, domain.ErrCooldown) {
		t.Fatalf("err = %v, want cooldown", err)
	}
	h.clock.Set(proposedAt.Add(domain.DeclineCooldown + time.Minute))
	if _, err := h.service.Submit(h.ctx, h.consignor, usecase.SubmitInput{TargetOrgID: h.storeID, Kind: domain.KindNew, Offer: h.rotiOffer(1800)}); err != nil {
		t.Fatalf("after cooldown: %v", err)
	}
}

func TestFR_PRP_07_OnlyLastAuthorWithdraws(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	if err := h.service.Withdraw(h.ctx, h.store, id); !errors.Is(err, kernel.ErrForbidden) {
		t.Fatalf("target withdraw err = %v", err)
	}
	if err := h.service.Withdraw(h.ctx, h.consignor, id); err != nil {
		t.Fatal(err)
	}
	if err := h.service.Decline(h.ctx, h.store, id, "Sudah ditarik."); !errors.Is(err, domain.ErrAlreadyDecided) {
		t.Fatalf("decide after withdraw err = %v", err)
	}
}

func TestBR_PRP_08_ExpiresFourteenDaysAfterLastRevision(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	h.clock.Set(proposedAt.Add(domain.ValidFor - time.Minute))
	if err := h.service.Expire(h.ctx, id); err != nil {
		t.Fatal(err)
	}
	if got := h.count(`SELECT count(*) FROM proposals WHERE status = 'OPEN'`); got != 1 {
		t.Fatal("proposal expired too early")
	}
	h.clock.Set(proposedAt.Add(domain.ValidFor))
	if err := h.service.Expire(h.ctx, id); err != nil {
		t.Fatal(err)
	}
	if got := h.count(`SELECT count(*) FROM proposals WHERE status = 'EXPIRED'`); got != 1 {
		t.Fatal("proposal should be expired")
	}
	if got := h.count(`SELECT count(*) FROM documents WHERE status = 'VOID'`); got != 1 {
		t.Fatal("expired offer should be void")
	}
}

func TestBR_PRP_10_SigningNeedsVerifiedFreshStepUp(t *testing.T) {
	h := newProposalHarness(t)
	stale := h.consignor
	stale.HasFreshStepUp = false
	_, err := h.service.Submit(h.ctx, stale, usecase.SubmitInput{TargetOrgID: h.storeID, Kind: domain.KindNew, Offer: h.rotiOffer(1800)})
	if !errors.Is(err, kernel.ErrStepUpRequired) {
		t.Fatalf("err = %v, want step-up", err)
	}
	unverified := h.consignor
	unverified.IsVerified = false
	_, err = h.service.Submit(h.ctx, unverified, usecase.SubmitInput{TargetOrgID: h.storeID, Kind: domain.KindNew, Offer: h.rotiOffer(1800)})
	if !errors.Is(err, kernel.ErrEmailNotVerified) {
		t.Fatalf("err = %v, want email not verified", err)
	}
}

func TestBR_PRP_IsolationOtherBusinessGetsNotFound(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	stranger := signer(h.seed.User("Dewi Lestari"))
	h.seed.Organization(testkit.Organization{Owner: stranger.UserID, Type: "STORE", Name: "Toko Dewi", CityCode: testkit.CitySemarang})
	if _, err := h.service.Get(h.ctx, stranger, id); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("stranger get err = %v", err)
	}
	if err := h.service.Accept(h.ctx, stranger, id, true); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("stranger accept err = %v", err)
	}
}

func TestFR_PRP_11_AddProductCreatesAddendumAndNextVersion(t *testing.T) {
	h := newProposalHarness(t)
	id := h.submit()
	if err := h.service.Accept(h.ctx, h.store, id, true); err != nil {
		t.Fatal(err)
	}
	addition := usecase.OfferInput{Items: []usecase.ItemInput{
		{ProductID: h.keripikID, PricingModel: domain.ModelCommission, RetailPrice: 15000, CommissionBPS: pointer(2000)},
	}}
	addID, err := h.service.Submit(h.ctx, h.consignor, usecase.SubmitInput{TargetOrgID: h.storeID, Kind: domain.KindAddProduct, Offer: addition})
	if err != nil {
		t.Fatalf("submit add product: %v", err)
	}
	if err := h.service.Accept(h.ctx, h.store, addID, true); err != nil {
		t.Fatalf("accept add product: %v", err)
	}
	query := `SELECT count(*) FROM agreement_items ai JOIN agreements a ON a.id = ai.agreement_id WHERE a.version = 2 AND a.status = 'ACTIVE'`
	if got := h.count(query); got != 2 {
		t.Fatalf("version 2 items = %d, want 2", got)
	}
	if got := h.count(`SELECT count(*) FROM documents WHERE number LIKE 'ADD-%' AND status = 'EFFECTIVE'`); got != 1 {
		t.Fatal("addendum should be effective")
	}
}

func TestFR_PRP_03_PreviewBuildsFullAgreement(t *testing.T) {
	h := newProposalHarness(t)
	text, err := h.service.Preview(h.ctx, h.consignor, usecase.PreviewInput{TargetOrgID: h.storeID, Offer: h.rotiOffer(1800)})
	if err != nil {
		t.Fatal(err)
	}
	if len(text.Clauses) != 19 || len(text.Summary) < 5 {
		t.Fatalf("preview clauses=%d summary=%d", len(text.Clauses), len(text.Summary))
	}
	invalid := h.rotiOffer(2500)
	if _, err := h.service.Preview(h.ctx, h.consignor, usecase.PreviewInput{TargetOrgID: h.storeID, Offer: invalid}); err == nil {
		t.Fatal("deposit above retail should fail validation")
	}
}

func TestBR_PRP_06_TenNewProposalsPerDay(t *testing.T) {
	h := newProposalHarness(t)
	for index := range domain.MaxNewPerDay {
		owner := signer(h.seed.User("Pemilik Toko"))
		storeID := h.seed.Organization(testkit.Organization{Owner: owner.UserID, Type: "STORE", Name: "Toko Uji " + string(rune('A'+index)), CityCode: testkit.CitySemarang})
		if _, err := h.service.Submit(h.ctx, h.consignor, usecase.SubmitInput{TargetOrgID: storeID, Kind: domain.KindNew, Offer: h.rotiOffer(1800)}); err != nil {
			t.Fatalf("proposal %d: %v", index, err)
		}
	}
	_, err := h.service.Submit(h.ctx, h.consignor, usecase.SubmitInput{TargetOrgID: h.storeID, Kind: domain.KindNew, Offer: h.rotiOffer(1800)})
	if !errors.Is(err, domain.ErrLimitReached) {
		t.Fatalf("eleventh proposal err = %v", err)
	}
}
