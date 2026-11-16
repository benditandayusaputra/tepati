package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
)

const noticeWithoutCertificate = "Dokumen elektronik ini ditandatangani secara elektronik tanpa sertifikat elektronik. Bila akan digunakan sebagai alat bukti di pengadilan, dokumen dapat dimeteraikan kemudian sesuai ketentuan bea meterai."

var partLabels = map[string]string{partOffer: "Penawaran", partAcceptance: "Penerimaan"}

type OfferView struct {
	Title       string        `json:"title"`
	Number      string        `json:"number"`
	DisplayZone string        `json:"display_zone"`
	Summary     []string      `json:"summary"`
	Sections    []sectionJSON `json:"sections"`
	Offerer     partyJSON     `json:"offerer"`
	Acceptor    *partyJSON    `json:"acceptor"`
}

type sectionJSON struct {
	Heading    string   `json:"heading"`
	Paragraphs []string `json:"paragraphs"`
}

type partyJSON struct {
	Role      string `json:"role"`
	OrgName   string `json:"org_name"`
	Address   string `json:"address"`
	OwnerName string `json:"owner_name"`
}

func decodeOffer(canonical string) (OfferView, error) {
	var view OfferView
	if err := json.Unmarshal([]byte(canonical), &view); err != nil {
		return OfferView{}, fmt.Errorf("decode offer: %w", err)
	}
	return view, nil
}

func (s *Service) issuePDF(ctx context.Context, repo Repository, actor Actor, document DocumentRecord) error {
	offer, err := decodeOffer(document.OfferCanonical)
	if err != nil {
		return err
	}
	signatures, err := repo.Signatures(ctx, document.ID)
	if err != nil {
		return fmt.Errorf("list signatures: %w", err)
	}
	output, err := s.Renderer.Render(renderInput(document, offer, signatures, s.checkURL(document.VerifyCode)))
	if err != nil {
		return fmt.Errorf("render pdf: %w", err)
	}
	sum := sha256.Sum256(output)
	return repo.AttachPDF(ctx, PDFAttachment{
		DocumentID: document.ID, FileID: s.IDs.NewID(), OwnerUserID: actor.UserID, Bytes: output, SHA256: sum[:], At: s.Clock.Now(),
	})
}

func renderInput(document DocumentRecord, offer OfferView, signatures []SignatureRecord, checkURL string) RenderInput {
	sections := make([]domain.Section, 0, len(offer.Sections))
	for _, section := range offer.Sections {
		sections = append(sections, domain.Section(section))
	}
	parties := []string{partyLine(offer.Offerer)}
	if offer.Acceptor != nil {
		parties = append(parties, partyLine(*offer.Acceptor))
	}
	return RenderInput{
		Title: offer.Title, Number: document.Number, VerifyCode: document.VerifyCode, CheckURL: checkURL,
		EffectiveAt: valueOr(document.EffectiveAt, document.CreatedAt), Summary: offer.Summary, Parties: parties,
		Sections: sections, Signatures: renderSignatures(signatures), OfferHash: hex.EncodeToString(document.OfferHash),
		AcceptanceHash: hex.EncodeToString(document.AcceptanceHash), DocumentHash: hex.EncodeToString(document.DocumentHash),
		Notice: noticeWithoutCertificate,
	}
}

func partyLine(party partyJSON) string {
	return fmt.Sprintf("%s: %s, %s, diwakili %s", party.Role, party.OrgName, party.Address, party.OwnerName)
}

func renderSignatures(signatures []SignatureRecord) []RenderSignature {
	rendered := make([]RenderSignature, 0, len(signatures))
	for _, signature := range signatures {
		rendered = append(rendered, RenderSignature{
			Label: partLabels[signature.Part], Name: signature.SignerName, Title: signature.SignerTitle,
			OrgName: signature.OrgName, SignedAt: domain.LocalTimeLabel(signature.SignedAt, signature.OrgTimezone),
			Method: string(signature.Method),
		})
	}
	return rendered
}

func valueOr(value *time.Time, fallback time.Time) time.Time {
	if value == nil {
		return fallback
	}
	return *value
}

type DocumentView struct {
	Record       DocumentRecord
	Offer        OfferView
	Signatures   []SignatureRecord
	CanAccept    bool
	IsSealIntact bool
}

func (s *Service) Get(ctx context.Context, actor Actor, documentID uuid.UUID) (DocumentView, error) {
	repo := s.Store.Reader()
	document, err := s.partyDocument(ctx, repo, actor, documentID)
	if err != nil {
		return DocumentView{}, err
	}
	offer, err := decodeOffer(document.OfferCanonical)
	if err != nil {
		return DocumentView{}, err
	}
	signatures, err := repo.Signatures(ctx, document.ID)
	if err != nil {
		return DocumentView{}, fmt.Errorf("list signatures: %w", err)
	}
	canAccept, err := s.canAccept(ctx, repo, actor, document)
	if err != nil {
		return DocumentView{}, err
	}
	isSealIntact := s.Seals.VerifyEntity(ctx, "document", document.ID) == nil
	return DocumentView{Record: document, Offer: offer, Signatures: signatures, CanAccept: canAccept, IsSealIntact: isSealIntact}, nil
}

func (s *Service) partyDocument(ctx context.Context, repo Repository, actor Actor, documentID uuid.UUID) (DocumentRecord, error) {
	document, err := repo.Document(ctx, documentID)
	if err != nil {
		return DocumentRecord{}, err
	}
	for _, orgID := range partiesOf(document) {
		isMember, err := repo.IsMember(ctx, actor.UserID, orgID)
		if err != nil {
			return DocumentRecord{}, fmt.Errorf("check membership: %w", err)
		}
		if isMember {
			return document, nil
		}
	}
	return DocumentRecord{}, domain.ErrNotFound
}

func partiesOf(document DocumentRecord) []uuid.UUID {
	parties := []uuid.UUID{document.OffererOrgID}
	if document.AcceptorOrgID != nil {
		parties = append(parties, *document.AcceptorOrgID)
	}
	return parties
}

func (s *Service) canAccept(ctx context.Context, repo Repository, actor Actor, document DocumentRecord) (bool, error) {
	if document.Status != domain.StatusOffered || document.AcceptorOrgID == nil {
		return false, nil
	}
	return repo.IsMember(ctx, actor.UserID, *document.AcceptorOrgID)
}

func (s *Service) List(ctx context.Context, actor Actor) ([]DocumentRecord, error) {
	return s.Store.Reader().DocumentsOfUser(ctx, actor.UserID)
}

type PDFContent struct {
	Number string
	Bytes  []byte
}

func (s *Service) PDF(ctx context.Context, actor Actor, documentID uuid.UUID) (PDFContent, error) {
	repo := s.Store.Reader()
	document, err := s.partyDocument(ctx, repo, actor, documentID)
	if err != nil {
		return PDFContent{}, err
	}
	if document.PDFFileID == nil {
		return PDFContent{}, domain.ErrNotFound
	}
	data, err := repo.ReadPDF(ctx, document)
	if err != nil {
		return PDFContent{}, err
	}
	return PDFContent{Number: document.Number, Bytes: data}, nil
}

type CheckSignature struct {
	Label    string
	OrgName  string
	SignedAt time.Time
}

type CheckView struct {
	Kind         domain.Kind
	Number       string
	Status       domain.Status
	PartyNames   []string
	Signatures   []CheckSignature
	DocumentHash []byte
	PDFSHA256    []byte
	EffectiveAt  *time.Time
}

func (s *Service) Check(ctx context.Context, code string) (CheckView, error) {
	normalized := domain.NormalizeVerifyCode(code)
	if normalized == "" {
		return CheckView{}, domain.ErrNotFound
	}
	repo := s.Store.Reader()
	document, err := repo.DocumentByCode(ctx, normalized)
	if err != nil {
		return CheckView{}, err
	}
	names, err := partyNames(ctx, repo, document)
	if err != nil {
		return CheckView{}, err
	}
	signatures, err := repo.Signatures(ctx, document.ID)
	if err != nil {
		return CheckView{}, fmt.Errorf("list signatures: %w", err)
	}
	view := CheckView{
		Kind: document.Kind, Number: document.Number, Status: document.Status, PartyNames: names,
		DocumentHash: document.DocumentHash, PDFSHA256: document.PDFSHA256, EffectiveAt: document.EffectiveAt,
	}
	for _, signature := range signatures {
		view.Signatures = append(view.Signatures, CheckSignature{Label: partLabels[signature.Part], OrgName: signature.OrgName, SignedAt: signature.SignedAt})
	}
	return view, nil
}

func partyNames(ctx context.Context, repo Repository, document DocumentRecord) ([]string, error) {
	names := []string{}
	for _, orgID := range partiesOf(document) {
		name, err := repo.OrganizationName(ctx, orgID)
		if err != nil {
			return nil, fmt.Errorf("load party name: %w", err)
		}
		names = append(names, name)
	}
	return names, nil
}
