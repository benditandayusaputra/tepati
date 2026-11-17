package usecase

import (
	"context"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
)

const (
	partOffer             = "OFFER"
	partAcceptance        = "ACCEPTANCE"
	signerTitleOwner      = "Pemilik"
	eventOfferSigned      = "DOCUMENT_OFFER_SIGNED"
	eventAcceptanceSigned = "DOCUMENT_ACCEPTANCE_SIGNED"
	checkPath             = "/cek/"
)

type Service struct {
	Store      Store
	Clock      Clock
	IDs        IDGenerator
	Random     RandomSource
	Hasher     Hasher
	Renderer   Renderer
	Seals      SealVerifier
	AppBaseURL string
}

type OfferInput struct {
	Actor         Actor
	OffererOrgID  uuid.UUID
	AcceptorOrgID *uuid.UUID
	Kind          domain.Kind
	LedgerType    string
	LedgerID      uuid.UUID
	Title         string
	Summary       []string
	Sections      []domain.Section
}

func (s *Service) Offer(ctx context.Context, input OfferInput) (uuid.UUID, error) {
	if err := ensureCanSign(input.Actor); err != nil {
		return uuid.Nil, err
	}
	prefix, found := input.Kind.NumberPrefix()
	if !found {
		return uuid.Nil, domain.ErrUnknownKind
	}
	var documentID uuid.UUID
	err := s.Store.InTx(ctx, func(repo Repository) error {
		var err error
		documentID, err = s.offerIn(ctx, repo, input, prefix)
		return err
	})
	return documentID, err
}

func (s *Service) offerIn(ctx context.Context, repo Repository, input OfferInput, prefix string) (uuid.UUID, error) {
	offerer, err := s.signingParty(ctx, repo, input.Actor, input.OffererOrgID)
	if err != nil {
		return uuid.Nil, err
	}
	content, err := s.offerContent(ctx, repo, input, offerer, prefix)
	if err != nil {
		return uuid.Nil, err
	}
	return s.storeOffer(ctx, repo, input, offerer, content)
}

func (s *Service) Issue(ctx context.Context, input OfferInput) (uuid.UUID, error) {
	if err := ensureCanSign(input.Actor); err != nil {
		return uuid.Nil, err
	}
	prefix, found := input.Kind.NumberPrefix()
	if !found || input.AcceptorOrgID != nil {
		return uuid.Nil, domain.ErrUnknownKind
	}
	var documentID uuid.UUID
	err := s.Store.InTx(ctx, func(repo Repository) error {
		var err error
		if documentID, err = s.offerIn(ctx, repo, input, prefix); err != nil {
			return err
		}
		document, err := repo.Document(ctx, documentID)
		if err != nil {
			return err
		}
		now := s.Clock.Now()
		update := EffectiveUpdate{DocumentID: documentID, DocumentHash: domain.DocumentHash(document.OfferHash, nil), EffectiveAt: now}
		if err := repo.MarkEffective(ctx, update); err != nil {
			return fmt.Errorf("mark document effective: %w", err)
		}
		document.DocumentHash, document.EffectiveAt, document.Status = update.DocumentHash, &now, domain.StatusEffective
		return s.issuePDF(ctx, repo, input.Actor, document)
	})
	return documentID, err
}

func ensureCanSign(actor Actor) error {
	if !actor.IsVerified {
		return domain.ErrEmailNotVerified
	}
	if !actor.HasFreshStepUp {
		return domain.ErrStepUpRequired
	}
	return nil
}

func (s *Service) signingParty(ctx context.Context, repo Repository, actor Actor, orgID uuid.UUID) (PartyRecord, error) {
	isMember, err := repo.IsMember(ctx, actor.UserID, orgID)
	if err != nil {
		return PartyRecord{}, fmt.Errorf("check membership: %w", err)
	}
	if !isMember {
		return PartyRecord{}, domain.ErrNotFound
	}
	return repo.Party(ctx, orgID)
}

func (s *Service) offerContent(ctx context.Context, repo Repository, input OfferInput, offerer PartyRecord, prefix string) (domain.OfferContent, error) {
	now := s.Clock.Now()
	number, err := repo.NextNumber(ctx, prefix, now)
	if err != nil {
		return domain.OfferContent{}, err
	}
	content := domain.OfferContent{
		Kind: input.Kind, Number: number, Title: input.Title, IssuedAt: now, DisplayZone: offerer.Timezone.String(),
		Offerer: offerer.Party, Summary: input.Summary, Sections: input.Sections,
	}
	if input.AcceptorOrgID != nil {
		acceptor, err := repo.Party(ctx, *input.AcceptorOrgID)
		if err != nil {
			return domain.OfferContent{}, err
		}
		content.Acceptor = &acceptor.Party
	}
	return content, domain.ValidateOfferContent(content)
}

func (s *Service) storeOffer(ctx context.Context, repo Repository, input OfferInput, offerer PartyRecord, content domain.OfferContent) (uuid.UUID, error) {
	encoded, hash, err := s.Hasher.Canonical(content.Canonical())
	if err != nil {
		return uuid.Nil, fmt.Errorf("canonical offer: %w", err)
	}
	document := DocumentRecord{
		ID: s.IDs.NewID(), Number: content.Number, Kind: input.Kind, LedgerType: input.LedgerType, LedgerID: input.LedgerID,
		OffererOrgID: input.OffererOrgID, AcceptorOrgID: input.AcceptorOrgID, OfferCanonical: string(encoded),
		OfferHash: hash, Status: domain.StatusOffered, VerifyCode: domain.FormatVerifyCode(s.Random.Bytes(domain.VerifyCodeBytes())),
		CreatedAt: content.IssuedAt,
	}
	if err := repo.InsertDocument(ctx, document); err != nil {
		return uuid.Nil, fmt.Errorf("insert document: %w", err)
	}
	signature := signatureDraft{part: partOffer, event: eventOfferSigned, statement: domain.OfferStatement(offerer.Party.OrgName), contentHash: hash}
	return document.ID, s.sign(ctx, repo, input.Actor, document, signature, input.OffererOrgID)
}

type signatureDraft struct {
	part        string
	event       string
	statement   string
	contentHash []byte
}

func (s *Service) sign(ctx context.Context, repo Repository, actor Actor, document DocumentRecord, draft signatureDraft, orgID uuid.UUID) error {
	now := s.Clock.Now()
	sealID, err := repo.AppendSeal(ctx, SealInput{
		LedgerType: document.LedgerType, LedgerID: document.LedgerID, EventType: draft.event, DocumentID: document.ID,
		Number: document.Number, ContentHash: draft.contentHash, ActorUserID: actor.UserID, ActorOrgID: orgID, At: now,
	})
	if err != nil {
		return fmt.Errorf("seal signature: %w", err)
	}
	name, err := repo.UserName(ctx, actor.UserID)
	if err != nil {
		return fmt.Errorf("load signer name: %w", err)
	}
	err = repo.InsertSignature(ctx, SignatureRecord{
		ID: s.IDs.NewID(), DocumentID: document.ID, Part: draft.part, UserID: actor.UserID, OrgID: orgID,
		SignerName: name, SignerTitle: signerTitleOwner, Statement: draft.statement, SignedAt: now, IP: actor.IP,
		UserAgent: actor.UserAgent, Method: domain.SignatureMethodOf(actor.StepUpMethod), SealID: sealID,
	})
	if err != nil {
		return fmt.Errorf("insert signature: %w", err)
	}
	return repo.RecordAudit(ctx, AuditEntry{
		ID: s.IDs.NewID(), ActorID: actor.UserID, OrgID: orgID, Action: draft.event, EntityType: "document",
		EntityID: document.ID, IP: actor.IP, At: now,
	})
}

func (s *Service) Accept(ctx context.Context, actor Actor, documentID uuid.UUID, isStatementAccepted bool) error {
	if !isStatementAccepted {
		return domain.ValidationError{Fields: []domain.FieldError{{Field: "statement", Code: "STATEMENT_REQUIRED"}}}
	}
	if err := ensureCanSign(actor); err != nil {
		return err
	}
	return s.Store.InTx(ctx, func(repo Repository) error {
		document, err := repo.Document(ctx, documentID)
		if err != nil {
			return err
		}
		if document.AcceptorOrgID == nil {
			return domain.ErrNotFound
		}
		acceptor, err := s.signingParty(ctx, repo, actor, *document.AcceptorOrgID)
		if err != nil {
			return err
		}
		if document.Status != domain.StatusOffered {
			return domain.ErrNotOpen
		}
		return s.completeAcceptance(ctx, repo, actor, document, acceptor)
	})
}

func (s *Service) completeAcceptance(ctx context.Context, repo Repository, actor Actor, document DocumentRecord, acceptor PartyRecord) error {
	now := s.Clock.Now()
	acceptance := domain.Acceptance{
		OfferHashHex: hex.EncodeToString(document.OfferHash), Acceptor: acceptor.Party,
		Statement: domain.AcceptanceStatement(acceptor.Party.OrgName), AcceptedAt: now,
	}
	encoded, hash, err := s.Hasher.Canonical(acceptance.Canonical())
	if err != nil {
		return fmt.Errorf("canonical acceptance: %w", err)
	}
	update := EffectiveUpdate{
		DocumentID: document.ID, AcceptanceCanonical: string(encoded), AcceptanceHash: hash,
		DocumentHash: domain.DocumentHash(document.OfferHash, hash), EffectiveAt: now,
	}
	if err := repo.MarkEffective(ctx, update); err != nil {
		return fmt.Errorf("mark document effective: %w", err)
	}
	draft := signatureDraft{part: partAcceptance, event: eventAcceptanceSigned, statement: acceptance.Statement, contentHash: hash}
	if err := s.sign(ctx, repo, actor, document, draft, *document.AcceptorOrgID); err != nil {
		return err
	}
	document.AcceptanceHash, document.DocumentHash, document.EffectiveAt, document.Status = hash, update.DocumentHash, &now, domain.StatusEffective
	return s.issuePDF(ctx, repo, actor, document)
}

func (s *Service) Void(ctx context.Context, documentID uuid.UUID) error {
	return s.Store.InTx(ctx, func(repo Repository) error {
		return repo.MarkVoid(ctx, documentID, s.Clock.Now())
	})
}

func (s *Service) checkURL(verifyCode string) string {
	return s.AppBaseURL + checkPath + verifyCode
}
