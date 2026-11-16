package domain

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"
)

func sampleContent() OfferContent {
	return OfferContent{
		Kind: KindConsignmentAgreement, Number: "PKS-202612-00001", Title: "Perjanjian Kerja Sama Titip Jual",
		IssuedAt: time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC), DisplayZone: "Asia/Jakarta",
		Offerer:  Party{Role: "Penitip", OrgName: "Roti Mas Anton"},
		Summary:  []string{"a", "b", "c", "d", "e"},
		Sections: []Section{{Heading: "1. Para pihak", Paragraphs: []string{"Penitip dan toko."}}},
	}
}

func TestFR_DOC_03_SummaryHasFiveToEightPoints(t *testing.T) {
	content := sampleContent()
	if err := ValidateOfferContent(content); err != nil {
		t.Fatal(err)
	}
	content.Summary = content.Summary[:4]
	var validation ValidationError
	if !errors.As(ValidateOfferContent(content), &validation) {
		t.Fatal("want summary validation error")
	}
}

func TestBR_DOC_10_ForbiddenClausesRejected(t *testing.T) {
	for _, clause := range []string{
		"DP tidak dapat dikembalikan dengan alasan apa pun.",
		"Jastiper tidak bertanggung jawab atas kerusakan.",
		"Barang yang sudah dibeli tidak dapat dikembalikan.",
	} {
		content := sampleContent()
		content.Sections[0].Paragraphs = append(content.Sections[0].Paragraphs, clause)
		if !errors.Is(ValidateOfferContent(content), ErrForbiddenClause) {
			t.Errorf("%q: want ErrForbiddenClause", clause)
		}
	}
}

func TestBR_DOC_02_DocumentHashIsHashOfConcatenation(t *testing.T) {
	offer, acceptance := bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32)
	want := sha256.Sum256(append(append([]byte{}, offer...), acceptance...))
	if !bytes.Equal(DocumentHash(offer, acceptance), want[:]) {
		t.Fatal("unexpected document hash")
	}
	if bytes.Equal(DocumentHash(acceptance, offer), want[:]) {
		t.Fatal("order must matter")
	}
}

func TestFR_DOC_07_VerifyCodeSixteenCharactersGroupedByFour(t *testing.T) {
	code := FormatVerifyCode(bytes.Repeat([]byte{0xAB}, VerifyCodeBytes()))
	if len(code) != 19 || strings.Count(code, "-") != 3 {
		t.Fatalf("unexpected code %q", code)
	}
	if NormalizeVerifyCode(strings.ToLower(strings.ReplaceAll(code, "-", " "))) != code {
		t.Fatal("want normalization to accept lowercase and spaces")
	}
	if NormalizeVerifyCode("pendek") != "" {
		t.Fatal("want empty for invalid code")
	}
}

func TestBR_DOC_04_SignatureMethodFromStepUp(t *testing.T) {
	if SignatureMethodOf("PASSKEY") != MethodPasskeyStepUp || SignatureMethodOf("PASSWORD") != MethodPasswordStepUp {
		t.Fatal("unexpected method mapping")
	}
}

func Test7_1_NumberPrefixPerKind(t *testing.T) {
	if prefix, found := KindConsignmentAgreement.NumberPrefix(); !found || prefix != "PKS" {
		t.Fatal("want PKS")
	}
	if _, found := Kind("SURAT").NumberPrefix(); found {
		t.Fatal("want unknown kind")
	}
}

func TestBR_DOC_01_CanonicalContentHasOnlyStringsAndIntegers(t *testing.T) {
	canonical := sampleContent().Canonical()
	if canonical["issued_at"] != "2026-12-01T02:00:00Z" {
		t.Fatalf("want UTC ISO time, got %v", canonical["issued_at"])
	}
	if _, found := canonical["acceptor"]; found {
		t.Fatal("acceptor omitted when unknown")
	}
}

func TestLocalTimeLabelUsesZoneAbbreviation(t *testing.T) {
	at := time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC)
	jayapura, err := time.LoadLocation("Asia/Jayapura")
	if err != nil {
		t.Fatal(err)
	}
	if got := LocalTimeLabel(at, jayapura); got != "1 Des 2026 11.00 WIT" {
		t.Fatalf("got %q", got)
	}
}
