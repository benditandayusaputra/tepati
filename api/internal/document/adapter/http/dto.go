package http

import (
	"encoding/hex"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
	"github.com/benditandayusaputra/tepati/api/internal/document/usecase"
)

type acceptRequest struct {
	IsStatementAccepted bool `json:"statement_accepted"`
}

type documentSummary struct {
	ID          string     `json:"id"`
	Number      string     `json:"number"`
	Kind        string     `json:"kind"`
	KindLabel   string     `json:"kind_label"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	EffectiveAt *time.Time `json:"effective_at"`
	OtherName   string     `json:"other_name"`
}

func summaryOf(record usecase.DocumentRecord) documentSummary {
	return documentSummary{
		ID: record.ID.String(), Number: record.Number, Kind: string(record.Kind), KindLabel: record.Kind.Label(),
		Status: string(record.Status), CreatedAt: record.CreatedAt, EffectiveAt: record.EffectiveAt,
		OtherName: record.OtherName,
	}
}

func summariesOf(records []usecase.DocumentRecord) []documentSummary {
	summaries := make([]documentSummary, 0, len(records))
	for _, record := range records {
		summaries = append(summaries, summaryOf(record))
	}
	return summaries
}

type signatureView struct {
	Part        string    `json:"part"`
	SignerName  string    `json:"signer_name"`
	SignerTitle string    `json:"signer_title"`
	OrgName     string    `json:"org_name"`
	Statement   string    `json:"statement"`
	SignedAt    time.Time `json:"signed_at"`
	SignedLabel string    `json:"signed_label"`
	Method      string    `json:"method"`
}

type documentDetail struct {
	documentSummary
	Offer               usecase.OfferView `json:"offer"`
	OfferCanonical      string            `json:"offer_canonical"`
	AcceptanceCanonical *string           `json:"acceptance_canonical"`
	OfferHash           string            `json:"offer_hash"`
	AcceptanceHash      string            `json:"acceptance_hash"`
	DocumentHash        string            `json:"document_hash"`
	PDFSHA256           string            `json:"pdf_sha256"`
	VerifyCode          string            `json:"verify_code"`
	HasPDF              bool              `json:"has_pdf"`
	CanAccept           bool              `json:"can_accept"`
	AcceptStatement     string            `json:"accept_statement"`
	IsSealIntact        bool              `json:"seal_intact"`
	Signatures          []signatureView   `json:"signatures"`
}

func detailOf(view usecase.DocumentView) documentDetail {
	record := view.Record
	detail := documentDetail{
		documentSummary: summaryOf(record), Offer: view.Offer, OfferCanonical: record.OfferCanonical,
		AcceptanceCanonical: record.AcceptanceCanonical, OfferHash: hex.EncodeToString(record.OfferHash),
		AcceptanceHash: hex.EncodeToString(record.AcceptanceHash), DocumentHash: hex.EncodeToString(record.DocumentHash),
		PDFSHA256: hex.EncodeToString(record.PDFSHA256), VerifyCode: record.VerifyCode, HasPDF: record.PDFFileID != nil,
		CanAccept: view.CanAccept, IsSealIntact: view.IsSealIntact, Signatures: signatureViewsOf(view.Signatures),
	}
	if view.Offer.Acceptor != nil {
		detail.AcceptStatement = domain.AcceptanceStatement(view.Offer.Acceptor.OrgName)
	}
	return detail
}

func signatureViewsOf(signatures []usecase.SignatureRecord) []signatureView {
	views := make([]signatureView, 0, len(signatures))
	for _, signature := range signatures {
		views = append(views, signatureView{
			Part: signature.Part, SignerName: signature.SignerName, SignerTitle: signature.SignerTitle,
			OrgName: signature.OrgName, Statement: signature.Statement, SignedAt: signature.SignedAt,
			SignedLabel: domain.LocalTimeLabel(signature.SignedAt, signature.OrgTimezone), Method: string(signature.Method),
		})
	}
	return views
}

type checkSignatureView struct {
	Label    string    `json:"label"`
	OrgName  string    `json:"org_name"`
	SignedAt time.Time `json:"signed_at"`
}

type checkView struct {
	Kind         string               `json:"kind"`
	KindLabel    string               `json:"kind_label"`
	Number       string               `json:"number"`
	Status       string               `json:"status"`
	PartyNames   []string             `json:"party_names"`
	Signatures   []checkSignatureView `json:"signatures"`
	DocumentHash string               `json:"document_hash"`
	PDFSHA256    string               `json:"pdf_sha256"`
	EffectiveAt  *time.Time           `json:"effective_at"`
}

func checkOf(view usecase.CheckView) checkView {
	signatures := make([]checkSignatureView, 0, len(view.Signatures))
	for _, signature := range view.Signatures {
		signatures = append(signatures, checkSignatureView(signature))
	}
	return checkView{
		Kind: string(view.Kind), KindLabel: view.Kind.Label(), Number: view.Number, Status: string(view.Status),
		PartyNames: view.PartyNames, Signatures: signatures, DocumentHash: hex.EncodeToString(view.DocumentHash),
		PDFSHA256: hex.EncodeToString(view.PDFSHA256), EffectiveAt: view.EffectiveAt,
	}
}
