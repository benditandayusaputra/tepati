package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
)

const (
	documentAgreement = "CONSIGNMENT_AGREEMENT"
	documentAddendum  = "CONSIGNMENT_ADDENDUM"
	proposalLink      = "/app/ajuan/"
)

type Service struct {
	Store     Store
	Documents Documents
	Clock     Clock
	IDs       IDGenerator
}

type ItemInput struct {
	ProductID     uuid.UUID
	PricingModel  string
	RetailPrice   int64
	DepositPrice  *int64
	CommissionBPS *int
}

type OfferInput struct {
	Terms   domain.Terms
	Items   []ItemInput
	Message string
}

type SubmitInput struct {
	TargetOrgID uuid.UUID
	Kind        string
	Offer       OfferInput
}

type parties struct {
	actor     Organization
	target    Organization
	consignor uuid.UUID
	store     uuid.UUID
}

func (s *Service) Submit(ctx context.Context, actor Actor, input SubmitInput) (uuid.UUID, error) {
	if err := kernel.EnsureCanSign(kernel.Signer{IsVerified: actor.IsVerified, HasFreshStepUp: actor.HasFreshStepUp}); err != nil {
		return uuid.Nil, err
	}
	proposalID := s.IDs.NewID()
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		sides, err := s.partiesOf(ctx, repo, actor, input.TargetOrgID)
		if err != nil {
			return err
		}
		proposal, err := s.newProposal(ctx, repo, sides, input)
		if err != nil {
			return err
		}
		proposal.ID = proposalID
		if input.Kind == domain.KindAddProduct {
			if input.Offer.Terms, err = repo.ActiveTerms(ctx, *proposal.PartnershipID); err != nil {
				return err
			}
		}
		if err := repo.InsertProposal(ctx, proposal); err != nil {
			return err
		}
		return s.writeRevision(ctx, repo, revisionDraft{actor: actor, proposal: proposal, sides: sides, offer: input.Offer, no: 1})
	})
	return proposalID, err
}

func (s *Service) partiesOf(ctx context.Context, repo Repository, actor Actor, targetID uuid.UUID) (parties, error) {
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return parties{}, err
	}
	target, err := repo.Organization(ctx, targetID)
	if err != nil {
		return parties{}, err
	}
	if !domain.ArePartnerTypes(own.Type, target.Type) {
		return parties{}, kernel.ErrForbidden
	}
	sides := parties{actor: own, target: target, consignor: own.ID, store: target.ID}
	if own.Type == domain.StoreType {
		sides.consignor, sides.store = target.ID, own.ID
	}
	return sides, nil
}

func (s *Service) newProposal(ctx context.Context, repo Repository, sides parties, input SubmitInput) (ProposalRecord, error) {
	now := s.Clock.Now()
	pair := Pair{ConsignorID: sides.consignor, StoreID: sides.store, InitiatorID: sides.actor.ID}
	proposal := ProposalRecord{
		Kind: input.Kind, ConsignorID: sides.consignor, StoreID: sides.store, FromOrgID: sides.actor.ID,
		AwaitingOrgID: sides.target.ID, LedgerID: s.IDs.NewID(), Status: domain.StatusOpen, RevisionNo: 1,
		ExpiresAt: now.Add(domain.ValidFor), UpdatedAt: now, ConsignorName: sides.nameOf(sides.consignor), StoreName: sides.nameOf(sides.store),
	}
	switch input.Kind {
	case domain.KindNew:
		if err := s.ensureCanPropose(ctx, repo, pair, sides.actor); err != nil {
			return ProposalRecord{}, err
		}
	case domain.KindAddProduct:
		partnership, err := s.addProductPartnership(ctx, repo, pair, sides.actor, input)
		if err != nil {
			return ProposalRecord{}, err
		}
		proposal.LedgerID, proposal.PartnershipID = partnership.ID, &partnership.ID
	default:
		return ProposalRecord{}, kernel.Invalid("kind", "OPTION_UNKNOWN")
	}
	number, err := repo.NextNumber(ctx, now)
	proposal.Number = number
	return proposal, err
}

func (p parties) nameOf(orgID uuid.UUID) string {
	if orgID == p.actor.ID {
		return p.actor.Name
	}
	return p.target.Name
}

func (s *Service) ensureCanPropose(ctx context.Context, repo Repository, pair Pair, actor Organization) error {
	hasPartnership, err := repo.HasOpenPartnership(ctx, pair)
	if err != nil {
		return err
	}
	if hasPartnership {
		return domain.ErrPartnershipExists
	}
	now := s.Clock.Now()
	isCoolingDown, err := repo.HasRecentDecline(ctx, pair, now.Add(-domain.DeclineCooldown))
	if err != nil {
		return err
	}
	if isCoolingDown {
		return domain.ErrCooldown
	}
	local := now.In(actor.Timezone)
	startOfDay := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, actor.Timezone)
	sent, err := repo.CountNewSince(ctx, actor.ID, startOfDay)
	if err != nil {
		return err
	}
	if sent >= domain.MaxNewPerDay {
		return domain.ErrLimitReached
	}
	return nil
}

func (s *Service) addProductPartnership(ctx context.Context, repo Repository, pair Pair, actor Organization, input SubmitInput) (PartnershipRef, error) {
	if actor.Type != domain.ConsignorType {
		return PartnershipRef{}, kernel.ErrForbidden
	}
	if len(input.Offer.Items) != 1 {
		return PartnershipRef{}, kernel.Invalid("items", "ITEMS_REQUIRED")
	}
	return repo.ActivePartnership(ctx, pair)
}

type revisionDraft struct {
	actor    Actor
	proposal ProposalRecord
	sides    parties
	offer    OfferInput
	no       int
}

func (s *Service) writeRevision(ctx context.Context, repo Repository, draft revisionDraft) error {
	items, err := s.resolveItems(ctx, repo, draft.proposal.ConsignorID, draft.offer.Items)
	if err != nil {
		return err
	}
	if err := validateOffer(draft.offer, items); err != nil {
		return err
	}
	revision, err := s.revisionOf(ctx, repo, draft, items)
	if err != nil {
		return err
	}
	revision.OfferDocumentID, err = s.Documents.Offer(ctx, AgreementOffer{
		Actor: draft.actor, OffererOrgID: draft.sides.actor.ID, AcceptorOrgID: draft.sides.target.ID,
		Kind: documentKindOf(draft.proposal.Kind), LedgerID: draft.proposal.LedgerID,
		Text: domain.BuildAgreementText(draft.offer.Terms, revision.domainItems()),
	})
	if err != nil {
		return fmt.Errorf("offer agreement document: %w", err)
	}
	if err := repo.InsertRevision(ctx, revision); err != nil {
		return err
	}
	if err := repo.ScheduleExpiry(ctx, draft.proposal.ID, draft.proposal.ExpiresAt); err != nil {
		return err
	}
	title := "Ajuan kerja sama dari " + draft.sides.actor.Name
	if draft.no > 1 {
		title = draft.sides.actor.Name + " menawar ajuan " + draft.proposal.Number
	}
	return repo.Notify(ctx, draft.sides.target.ID, Notice{Type: "PROPOSAL_RECEIVED", Title: title, Link: proposalLink + draft.proposal.ID.String(), At: s.Clock.Now()})
}

func documentKindOf(kind string) string {
	if kind == domain.KindAddProduct {
		return documentAddendum
	}
	return documentAgreement
}

func validateOffer(offer OfferInput, items []ItemRecord) error {
	domainItems := make([]domain.Item, 0, len(items))
	for _, item := range items {
		domainItems = append(domainItems, item.Item)
	}
	fields := append(domain.ValidateTerms(offer.Terms), domain.ValidateItems(domainItems)...)
	if domain.MessageHasContact(offer.Message) {
		fields = append(fields, kernel.FieldError{Field: "message", Code: "MESSAGE_CONTACT"})
	}
	if len([]rune(offer.Message)) > maxMessageLength {
		fields = append(fields, kernel.FieldError{Field: "message", Code: "TEXT_TOO_LONG"})
	}
	if len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	return nil
}

const maxMessageLength = 500

func (s *Service) resolveItems(ctx context.Context, repo Repository, consignorID uuid.UUID, inputs []ItemInput) ([]ItemRecord, error) {
	ids := make([]uuid.UUID, 0, len(inputs))
	for _, input := range inputs {
		ids = append(ids, input.ProductID)
	}
	products, err := repo.Products(ctx, consignorID, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[uuid.UUID]ProductRef, len(products))
	for _, product := range products {
		byID[product.ID] = product
	}
	items := make([]ItemRecord, 0, len(inputs))
	for index, input := range inputs {
		product, found := byID[input.ProductID]
		if !found {
			return nil, kernel.Invalid(fmt.Sprintf("items.%d.product_id", index), "OPTION_UNKNOWN")
		}
		items = append(items, ItemRecord{ProductID: product.ID, Item: itemOf(product, input)})
	}
	return items, nil
}

func itemOf(product ProductRef, input ItemInput) domain.Item {
	return domain.Item{
		ProductKey: product.ID.String(), ProductName: product.Name, SKU: product.SKU, Unit: product.Unit,
		ShelfLifeDays: product.ShelfLifeDays, PricingModel: input.PricingModel, RetailPrice: input.RetailPrice,
		DepositPrice: input.DepositPrice, CommissionBPS: input.CommissionBPS,
	}
}

func (s *Service) revisionOf(ctx context.Context, repo Repository, draft revisionDraft, items []ItemRecord) (RevisionRecord, error) {
	author, err := repo.Identity(ctx, draft.sides.actor.ID)
	if err != nil {
		return RevisionRecord{}, err
	}
	target, err := repo.Identity(ctx, draft.sides.target.ID)
	if err != nil {
		return RevisionRecord{}, err
	}
	return RevisionRecord{
		ID: s.IDs.NewID(), ProposalID: draft.proposal.ID, No: draft.no, AuthorOrgID: draft.sides.actor.ID,
		AuthorUserID: draft.actor.UserID, Terms: draft.offer.Terms, Message: draft.offer.Message,
		AuthorIdentity: author, TargetIdentity: target, CreatedAt: s.Clock.Now(), Items: items,
	}, nil
}
