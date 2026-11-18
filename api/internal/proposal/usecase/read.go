package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
)

type Summary struct {
	ProposalRecord
	IsMyTurn   bool
	IsIncoming bool
	OtherName  string
}

func summaryOf(proposal ProposalRecord, ownID uuid.UUID) Summary {
	return Summary{
		ProposalRecord: proposal, OtherName: proposal.nameOf(proposal.otherParty(ownID)),
		IsMyTurn:   proposal.Status == domain.StatusOpen && proposal.AwaitingOrgID == ownID,
		IsIncoming: proposal.InitiatorOrgID != ownID,
	}
}

func (s *Service) List(ctx context.Context, actor Actor) ([]Summary, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	proposals, err := repo.ProposalsOf(ctx, own.ID)
	if err != nil {
		return nil, err
	}
	summaries := make([]Summary, 0, len(proposals))
	for _, proposal := range proposals {
		summaries = append(summaries, summaryOf(proposal, own.ID))
	}
	return summaries, nil
}

type RevisionView struct {
	RevisionRecord
	ChangedTerms []string
	ChangedItems []domain.ItemChange
}

type Detail struct {
	Summary
	Revisions []RevisionView
	Text      domain.AgreementText
	MySide    string
}

func (s *Service) Get(ctx context.Context, actor Actor, proposalID uuid.UUID) (Detail, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Detail{}, err
	}
	proposal, err := repo.Proposal(ctx, proposalID, own.ID)
	if err != nil {
		return Detail{}, err
	}
	revisions, err := repo.Revisions(ctx, proposal.ID)
	if err != nil {
		return Detail{}, err
	}
	if len(revisions) > 0 {
		proposal.InitiatorOrgID = revisions[0].AuthorOrgID
	}
	detail := Detail{Summary: summaryOf(proposal, own.ID), Revisions: revisionViews(revisions), MySide: own.Type}
	if len(revisions) > 0 {
		current := revisions[len(revisions)-1]
		detail.Text = domain.BuildAgreementText(current.Terms, current.domainItems())
	}
	return detail, nil
}

func revisionViews(revisions []RevisionRecord) []RevisionView {
	views := make([]RevisionView, 0, len(revisions))
	for index, revision := range revisions {
		view := RevisionView{RevisionRecord: revision, ChangedTerms: []string{}, ChangedItems: []domain.ItemChange{}}
		if index > 0 {
			previous := revisions[index-1]
			view.ChangedTerms = domain.ChangedTerms(previous.Terms, revision.Terms)
			view.ChangedItems = domain.ChangedItems(previous.domainItems(), revision.domainItems())
		}
		views = append(views, view)
	}
	return views
}

type PreviewInput struct {
	TargetOrgID uuid.UUID
	Offer       OfferInput
}

func (s *Service) Preview(ctx context.Context, actor Actor, input PreviewInput) (domain.AgreementText, error) {
	repo := s.Store.Reader()
	sides, err := s.partiesOf(ctx, repo, actor, input.TargetOrgID)
	if err != nil {
		return domain.AgreementText{}, err
	}
	items, err := s.resolveItems(ctx, repo, sides.consignor, input.Offer.Items)
	if err != nil {
		return domain.AgreementText{}, err
	}
	if err := validateOffer(input.Offer, items); err != nil {
		return domain.AgreementText{}, err
	}
	revision := RevisionRecord{Items: items}
	return domain.BuildAgreementText(input.Offer.Terms, revision.domainItems()), nil
}
