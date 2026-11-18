//go:build integration

package usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
	"github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *documentHarness) list(actor usecase.Actor, filter usecase.Filter) []usecase.DocumentRecord {
	h.t.Helper()
	page, err := h.service.List(h.ctx, actor, filter)
	if err != nil {
		h.t.Fatal(err)
	}
	return page.Items
}

func (h *documentHarness) signedThenOffered() (usecase.DocumentRecord, usecase.DocumentRecord) {
	h.t.Helper()
	signed := h.signedDocument()
	h.clock.Set(signingAt.Add(2 * time.Hour))
	offered := h.offer()
	all := h.list(h.store, usecase.Filter{})
	if len(all) != 2 || all[0].ID != offered || all[1].ID != signed {
		h.t.Fatalf("documents = %+v, want the offer first", all)
	}
	return all[1], all[0]
}

func TestFR_DOC_09_ListFiltersStatusAndShowsOtherParty(t *testing.T) {
	h := newDocumentHarness(t)
	signed, offered := h.signedThenOffered()
	if got := h.list(h.store, usecase.Filter{Status: string(domain.StatusOffered)}); len(got) != 1 || got[0].ID != offered.ID {
		t.Fatalf("offered = %+v", got)
	}
	byNumber := usecase.Filter{List: kernel.ListFilter{Text: signed.Number}}
	if got := h.list(h.consignor, byNumber); len(got) != 1 || got[0].ID != signed.ID {
		t.Fatalf("by number = %+v", got)
	}
	if got := h.list(h.store, usecase.Filter{List: kernel.ListFilter{Text: "kue rina"}}); len(got) != 2 {
		t.Fatalf("by party name = %d documents, want 2", len(got))
	}
	if signed.OtherName != "Kue Rina" {
		t.Fatalf("store sees other party %q", signed.OtherName)
	}
	if got := h.list(h.consignor, byNumber); got[0].OtherName != "Warung Bu Sari" {
		t.Fatalf("consignor sees other party %q", got[0].OtherName)
	}
}

func TestSpec26_8_DocumentListAfterCursorSkipsNewer(t *testing.T) {
	h := newDocumentHarness(t)
	signed, offered := h.signedThenOffered()
	after := kernel.Cursor{At: offered.CreatedAt, ID: offered.ID}
	got := h.list(h.consignor, usecase.Filter{List: kernel.ListFilter{After: &after}})
	if len(got) != 1 || got[0].ID != signed.ID {
		t.Fatalf("after newer = %+v, want only the signed document", got)
	}
}

func TestBR_AUTHZ_02_DocumentListShowsOnlyMemberDocuments(t *testing.T) {
	h := newDocumentHarness(t)
	h.signedThenOffered()
	seed := testkit.Seeder{T: t, Pool: h.pool, At: signingAt}
	outsider := signer(seed.User("Tono Saputra"), "PASSWORD")
	seed.Organization(testkit.Organization{Owner: outsider.UserID, Type: "STORE", Name: "Toko Tono", CityCode: testkit.CitySemarang})
	if got := h.list(outsider, usecase.Filter{}); len(got) != 0 {
		t.Fatalf("outsider sees %d documents", len(got))
	}
	if got := h.list(outsider, usecase.Filter{List: kernel.ListFilter{Text: "Kue Rina"}}); len(got) != 0 {
		t.Fatalf("outsider search sees %d documents", len(got))
	}
	if ids := h.list(signer(uuid.New(), "PASSWORD"), usecase.Filter{}); len(ids) != 0 {
		t.Fatalf("unknown user sees %d documents", len(ids))
	}
}
