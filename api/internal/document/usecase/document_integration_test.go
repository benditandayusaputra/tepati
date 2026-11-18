//go:build integration

package usecase_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/document/adapter/pdfrender"
	"github.com/benditandayusaputra/tepati/api/internal/document/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
	"github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/files"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	"github.com/benditandayusaputra/tepati/api/internal/platform/random"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var signingAt = time.Date(2026, 12, 9, 3, 0, 0, 0, time.UTC)

type documentHarness struct {
	t         *testing.T
	ctx       context.Context
	pool      *pgxpool.Pool
	clock     *testkit.ManualClock
	service   *usecase.Service
	store     usecase.Actor
	consignor usecase.Actor
	storeID   uuid.UUID
	partnerID uuid.UUID
	ledgerID  uuid.UUID
}

func newDocumentHarness(t *testing.T) *documentHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	keyring, err := seal.NewKeyring(testkit.SealSeed)
	if err != nil {
		t.Fatal(err)
	}
	storage, err := files.NewDiskStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	documents, err := store.New(pool, seal.NewWriter(keyring, idgen.UUIDv7{}), storage)
	if err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(signingAt)
	h := &documentHarness{t: t, ctx: context.Background(), pool: pool, clock: clock}
	h.service = &usecase.Service{
		Store: documents, Clock: clock, IDs: idgen.UUIDv7{}, Random: random.Source{}, Hasher: store.CanonicalHasher{},
		Renderer: pdfrender.Renderer{}, AppBaseURL: "http://localhost:4173",
		Seals: seal.NewChecker(pool, keyring.PublicKeys(), slog.New(slog.NewTextHandler(io.Discard, nil))),
	}
	h.seedParties()
	return h
}

func (h *documentHarness) seedParties() {
	seed := testkit.Seeder{T: h.t, Pool: h.pool, At: signingAt}
	h.store = signer(seed.User("Sari Wulandari"), "PASSWORD")
	h.consignor = signer(seed.User("Rina Kartika"), "PASSKEY")
	h.storeID = seed.Organization(testkit.Organization{Owner: h.store.UserID, Type: "STORE", Name: "Warung Bu Sari", CityCode: testkit.CitySemarang})
	h.partnerID = seed.Organization(testkit.Organization{Owner: h.consignor.UserID, Type: "CONSIGNOR", Name: "Kue Rina", CityCode: testkit.CityDenpasar})
	h.ledgerID = seed.Partnership(testkit.Partnership{StoreID: h.storeID, ConsignorID: h.partnerID})
}

func signer(userID uuid.UUID, method string) usecase.Actor {
	return usecase.Actor{UserID: userID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: method, IP: "203.0.113.7", UserAgent: "uji"}
}

func (h *documentHarness) offerInput() usecase.OfferInput {
	acceptor := h.partnerID
	return usecase.OfferInput{
		Actor: h.store, OffererOrgID: h.storeID, AcceptorOrgID: &acceptor, Kind: domain.KindConsignmentAgreement,
		LedgerType: "PARTNERSHIP", LedgerID: h.ledgerID, Title: "Perjanjian Kerja Sama Titip Jual",
		Summary:  []string{"Satu.", "Dua.", "Tiga.", "Empat.", "Lima."},
		Sections: []domain.Section{{Heading: "Pasal 1", Paragraphs: []string{"Penitip menitipkan barang dagangan."}}},
	}
}

func (h *documentHarness) offer() uuid.UUID {
	h.t.Helper()
	id, err := h.service.Offer(h.ctx, h.offerInput())
	if err != nil {
		h.t.Fatalf("offer: %v", err)
	}
	return id
}

func (h *documentHarness) signedDocument() uuid.UUID {
	h.t.Helper()
	id := h.offer()
	h.clock.Set(signingAt.Add(time.Hour))
	if err := h.service.Accept(h.ctx, h.consignor, id, true); err != nil {
		h.t.Fatalf("accept: %v", err)
	}
	return id
}

func sha(text string) []byte {
	sum := sha256.Sum256([]byte(text))
	return sum[:]
}

func TestFR_DOC_05_TwoPartiesSignAndHashesMatch(t *testing.T) {
	h := newDocumentHarness(t)
	view, err := h.service.Get(h.ctx, h.store, h.signedDocument())
	if err != nil {
		t.Fatal(err)
	}
	record := view.Record
	if record.Status != domain.StatusEffective || len(view.Signatures) != 2 || !view.IsSealIntact {
		t.Fatalf("want effective with two intact signatures, got %+v", view)
	}
	if !bytes.Equal(record.OfferHash, sha(record.OfferCanonical)) || !bytes.Equal(record.AcceptanceHash, sha(*record.AcceptanceCanonical)) {
		t.Fatal("want stored hashes equal to SHA-256 of canonical content")
	}
	if !bytes.Equal(record.DocumentHash, domain.DocumentHash(record.OfferHash, record.AcceptanceHash)) {
		t.Fatal("want document hash derived from both parts")
	}
	if view.Signatures[1].Method != domain.MethodPasskeyStepUp {
		t.Fatalf("want passkey method recorded, got %s", view.Signatures[1].Method)
	}
}

func TestFR_DOC_06_OfficialPDFMatchesStoredHash(t *testing.T) {
	h := newDocumentHarness(t)
	id := h.signedDocument()
	content, err := h.service.PDF(h.ctx, h.consignor, id)
	if err != nil {
		t.Fatal(err)
	}
	check, err := h.service.Check(h.ctx, "")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want empty code rejected, got %+v %v", check, err)
	}
	view, err := h.service.Get(h.ctx, h.store, id)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content.Bytes)
	if !bytes.HasPrefix(content.Bytes, []byte("%PDF")) || !bytes.Equal(sum[:], view.Record.PDFSHA256) {
		t.Fatal("want official PDF whose SHA-256 equals stored pdf hash")
	}
}

func TestFR_DOC_08_CheckByCodeShowsPartiesAndHashes(t *testing.T) {
	h := newDocumentHarness(t)
	id := h.signedDocument()
	view, err := h.service.Get(h.ctx, h.store, id)
	if err != nil {
		t.Fatal(err)
	}
	typed := strings.ToLower(strings.ReplaceAll(view.Record.VerifyCode, "-", " "))
	check, err := h.service.Check(h.ctx, typed)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if check.Number != view.Record.Number || len(check.PartyNames) != 2 || len(check.Signatures) != 2 {
		t.Fatalf("want document details, got %+v", check)
	}
	if !bytes.Equal(check.PDFSHA256, view.Record.PDFSHA256) {
		t.Fatal("want pdf hash published for comparison")
	}
	if _, err := h.service.Check(h.ctx, "AAAA-BBBB-CCCC-DDDD"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound for unknown code, got %v", err)
	}
}

func TestFR_DOC_07_NumberIsSequentialPerKindAndMonth(t *testing.T) {
	h := newDocumentHarness(t)
	first, err := h.service.Get(h.ctx, h.store, h.offer())
	if err != nil {
		t.Fatal(err)
	}
	second, err := h.service.Get(h.ctx, h.store, h.offer())
	if err != nil {
		t.Fatal(err)
	}
	if first.Record.Number != "PKS-202612-00001" || second.Record.Number != "PKS-202612-00002" {
		t.Fatalf("want sequential PKS numbers, got %s and %s", first.Record.Number, second.Record.Number)
	}
}

func TestBR_DOC_05_EC_04_SigningNeedsFreshStepUp(t *testing.T) {
	h := newDocumentHarness(t)
	id := h.offer()
	stale := h.consignor
	stale.HasFreshStepUp = false
	if err := h.service.Accept(h.ctx, stale, id, true); !errors.Is(err, domain.ErrStepUpRequired) {
		t.Fatalf("want ErrStepUpRequired, got %v", err)
	}
	unverified := h.consignor
	unverified.IsVerified = false
	if err := h.service.Accept(h.ctx, unverified, id, true); !errors.Is(err, domain.ErrEmailNotVerified) {
		t.Fatalf("want ErrEmailNotVerified, got %v", err)
	}
}

func TestFR_DOC_04_StatementMustBeChecked(t *testing.T) {
	h := newDocumentHarness(t)
	var validation domain.ValidationError
	if err := h.service.Accept(h.ctx, h.consignor, h.offer(), false); !errors.As(err, &validation) {
		t.Fatalf("want validation error, got %v", err)
	}
}

func TestBR_DOC_05_OneSignaturePerParty(t *testing.T) {
	h := newDocumentHarness(t)
	id := h.signedDocument()
	if err := h.service.Accept(h.ctx, h.consignor, id, true); !errors.Is(err, domain.ErrNotOpen) {
		t.Fatalf("want ErrNotOpen, got %v", err)
	}
}

func TestFR_DOC_10_OnlyPartiesSeeDocument(t *testing.T) {
	h := newDocumentHarness(t)
	id := h.signedDocument()
	seed := testkit.Seeder{T: t, Pool: h.pool, At: signingAt}
	stranger := signer(seed.User("Budi"), "PASSWORD")
	if _, err := h.service.Get(h.ctx, stranger, id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound on get, got %v", err)
	}
	if _, err := h.service.PDF(h.ctx, stranger, id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound on pdf, got %v", err)
	}
	if err := h.service.Accept(h.ctx, stranger, h.offer(), true); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound on accept, got %v", err)
	}
	page, err := h.service.List(h.ctx, h.consignor, usecase.Filter{})
	listed := page.Items
	if err != nil || len(listed) != 2 {
		t.Fatalf("want two documents for party, got %d err=%v", len(listed), err)
	}
}

func TestFR_DOC_10_OfferHasNoPDFUntilAccepted(t *testing.T) {
	h := newDocumentHarness(t)
	id := h.offer()
	if _, err := h.service.PDF(h.ctx, h.store, id); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound before acceptance, got %v", err)
	}
	view, err := h.service.Get(h.ctx, h.consignor, id)
	if err != nil || !view.CanAccept {
		t.Fatalf("want acceptor able to accept, got %+v err=%v", view, err)
	}
}

func TestBR_DOC_03_SignedOfferAndPDFAreFrozen(t *testing.T) {
	h := newDocumentHarness(t)
	id := h.signedDocument()
	statements := []string{
		"UPDATE documents SET offer_canonical = '{}' WHERE id = $1",
		"UPDATE documents SET pdf_sha256 = '\\x00' WHERE id = $1",
	}
	for _, statement := range statements {
		if _, err := h.pool.Exec(h.ctx, statement, id); err == nil {
			t.Fatalf("want rejected: %s", statement)
		}
	}
}

func TestBR_DOC_10_ForbiddenClauseIsRejected(t *testing.T) {
	h := newDocumentHarness(t)
	input := h.offerInput()
	input.Sections[0].Paragraphs = []string{"Toko tidak bertanggung jawab atas kerusakan barang."}
	if _, err := h.service.Offer(h.ctx, input); !errors.Is(err, domain.ErrForbiddenClause) {
		t.Fatalf("want ErrForbiddenClause, got %v", err)
	}
}

func TestFR_DOC_03_SummaryNeedsFiveToEightPoints(t *testing.T) {
	h := newDocumentHarness(t)
	input := h.offerInput()
	input.Summary = input.Summary[:4]
	var validation domain.ValidationError
	if _, err := h.service.Offer(h.ctx, input); !errors.As(err, &validation) {
		t.Fatalf("want validation error, got %v", err)
	}
}
