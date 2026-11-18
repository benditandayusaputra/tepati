package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/document/adapter/store/documentdb"
	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
	"github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	filesstore "github.com/benditandayusaputra/tepati/api/internal/files/adapter/store"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	filesusecase "github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

const (
	pdfContentType   = "application/pdf"
	signaturePartKey = "document_signatures_part_key"
)

func (r repository) InsertDocument(ctx context.Context, document usecase.DocumentRecord) error {
	return r.queries.InsertDocument(ctx, documentdb.InsertDocumentParams{
		ID: document.ID, Number: document.Number, Kind: string(document.Kind), TemplateCode: string(document.Kind),
		TemplateVersion: domain.TemplateVersion, LedgerType: document.LedgerType, LedgerID: document.LedgerID,
		OffererOrgID: document.OffererOrgID, AcceptorOrgID: document.AcceptorOrgID, OfferCanonical: document.OfferCanonical,
		OfferHash: document.OfferHash, Status: string(document.Status), VerifyCode: document.VerifyCode, CreatedAt: document.CreatedAt,
	})
}

func (r repository) Document(ctx context.Context, id uuid.UUID) (usecase.DocumentRecord, error) {
	row, err := r.queries.GetDocument(ctx, id)
	if err != nil {
		return usecase.DocumentRecord{}, notFoundOr(err, "get document")
	}
	return documentRecord(row), nil
}

func (r repository) DocumentByCode(ctx context.Context, code string) (usecase.DocumentRecord, error) {
	row, err := r.queries.GetDocumentByVerifyCode(ctx, code)
	if err != nil {
		return usecase.DocumentRecord{}, notFoundOr(err, "get document by code")
	}
	return documentRecord(row), nil
}

func (r repository) DocumentsOfUser(ctx context.Context, query usecase.DocumentQuery) ([]usecase.DocumentRecord, error) {
	afterAt, afterID := database.AfterOf(query.After)
	rows, err := r.queries.ListDocumentsOfUser(ctx, documentdb.ListDocumentsOfUserParams{
		UserID: query.UserID, Status: query.Status, Query: query.Text, AfterAt: afterAt, AfterID: afterID, RowLimit: kernel.ListFetchLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	documents := make([]usecase.DocumentRecord, 0, len(rows))
	for _, row := range rows {
		document := documentRecord(row.Document)
		document.OtherName = row.OtherName
		documents = append(documents, document)
	}
	return documents, nil
}

func documentRecord(row documentdb.Document) usecase.DocumentRecord {
	return usecase.DocumentRecord{
		ID: row.ID, Number: row.Number, Kind: domain.Kind(row.Kind), LedgerType: row.LedgerType, LedgerID: row.LedgerID,
		OffererOrgID: row.OffererOrgID, AcceptorOrgID: row.AcceptorOrgID, OfferCanonical: row.OfferCanonical,
		OfferHash: row.OfferHash, AcceptanceCanonical: row.AcceptanceCanonical, AcceptanceHash: row.AcceptanceHash,
		DocumentHash: row.DocumentHash, Status: domain.Status(row.Status), EffectiveAt: row.EffectiveAt,
		VerifyCode: row.VerifyCode, PDFFileID: row.PdfFileID, PDFSHA256: row.PdfSha256, CreatedAt: row.CreatedAt,
	}
}

func (r repository) MarkEffective(ctx context.Context, update usecase.EffectiveUpdate) error {
	return r.queries.MarkDocumentEffective(ctx, documentdb.MarkDocumentEffectiveParams{
		AcceptanceCanonical: &update.AcceptanceCanonical, AcceptanceHash: update.AcceptanceHash,
		DocumentHash: update.DocumentHash, EffectiveAt: &update.EffectiveAt, ID: update.DocumentID,
	})
}

func (r repository) MarkVoid(ctx context.Context, documentID uuid.UUID, at time.Time) error {
	rows, err := r.queries.MarkDocumentVoid(ctx, documentdb.MarkDocumentVoidParams{UpdatedAt: at, ID: documentID})
	if err != nil {
		return fmt.Errorf("void document: %w", err)
	}
	if rows == 0 {
		return domain.ErrNotOpen
	}
	return nil
}

func (r repository) AttachPDF(ctx context.Context, attachment usecase.PDFAttachment) error {
	key := filesusecase.StorageKey(attachment.At, attachment.FileID, pdfContentType)
	if err := r.storage.Put(key, attachment.Bytes); err != nil {
		return fmt.Errorf("store pdf: %w", err)
	}
	err := filesstore.Insert(ctx, r.db, filesusecase.Record{
		ID: attachment.FileID, OwnerUserID: attachment.OwnerUserID, Purpose: filesdomain.PurposeDocumentPDF,
		Visibility: filesdomain.VisibilityPrivate, ContentType: pdfContentType, StorageKey: key, SHA256: attachment.SHA256,
		Source: filesdomain.SourceSystem, Size: len(attachment.Bytes), CreatedAt: attachment.At,
	})
	if err != nil {
		return fmt.Errorf("insert pdf file: %w", err)
	}
	return r.queries.SetDocumentPDF(ctx, documentdb.SetDocumentPDFParams{
		PdfFileID: &attachment.FileID, PdfSha256: attachment.SHA256, UpdatedAt: attachment.At, ID: attachment.DocumentID,
	})
}

func (r repository) ReadPDF(ctx context.Context, document usecase.DocumentRecord) ([]byte, error) {
	key, err := r.queries.GetFileStorageKey(ctx, *document.PDFFileID)
	if err != nil {
		return nil, notFoundOr(err, "get pdf storage key")
	}
	data, err := r.storage.Get(key)
	if err != nil {
		return nil, fmt.Errorf("read pdf: %w", err)
	}
	return data, nil
}

func (r repository) InsertSignature(ctx context.Context, signature usecase.SignatureRecord) error {
	err := r.queries.InsertSignature(ctx, documentdb.InsertSignatureParams{
		ID: signature.ID, DocumentID: signature.DocumentID, Part: signature.Part, UserID: signature.UserID,
		OrgID: signature.OrgID, SignerName: signature.SignerName, SignerTitle: signature.SignerTitle,
		Statement: signature.Statement, SignedAt: signature.SignedAt, Ip: signature.IP, UserAgent: signature.UserAgent,
		Method: string(signature.Method), SealID: signature.SealID,
	})
	if database.IsUniqueViolation(err, signaturePartKey) {
		return domain.ErrNotOpen
	}
	return err
}

func (r repository) Signatures(ctx context.Context, documentID uuid.UUID) ([]usecase.SignatureRecord, error) {
	rows, err := r.queries.ListSignatures(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("list signatures: %w", err)
	}
	signatures := make([]usecase.SignatureRecord, 0, len(rows))
	for _, row := range rows {
		zone, err := time.LoadLocation(row.OrgTimezone)
		if err != nil {
			return nil, fmt.Errorf("load zone %s: %w", row.OrgTimezone, err)
		}
		signatures = append(signatures, usecase.SignatureRecord{
			ID: row.ID, DocumentID: row.DocumentID, Part: row.Part, UserID: row.UserID, OrgID: row.OrgID,
			OrgName: row.OrgName, OrgTimezone: zone, SignerName: row.SignerName, SignerTitle: row.SignerTitle,
			Statement: row.Statement, SignedAt: row.SignedAt, IP: row.Ip, UserAgent: row.UserAgent,
			Method: domain.SignatureMethod(row.Method), SealID: row.SealID,
		})
	}
	return signatures, nil
}
