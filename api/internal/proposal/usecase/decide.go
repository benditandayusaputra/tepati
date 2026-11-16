package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
)

type openProposal struct {
	proposal ProposalRecord
	actorOrg Organization
	current  RevisionRecord
}

func (s *Service) lockForActor(ctx context.Context, repo Repository, actor Actor, proposalID uuid.UUID) (openProposal, error) {
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return openProposal{}, err
	}
	proposal, err := repo.LockProposal(ctx, proposalID)
	if err != nil {
		return openProposal{}, err
	}
	if own.ID != proposal.ConsignorID && own.ID != proposal.StoreID {
		return openProposal{}, kernel.ErrNotFound
	}
	revisions, err := repo.Revisions(ctx, proposal.ID)
	if err != nil || len(revisions) == 0 {
		return openProposal{}, fmt.Errorf("load revisions: %w", err)
	}
	return openProposal{proposal: proposal, actorOrg: own, current: revisions[len(revisions)-1]}, nil
}

func ensureResponder(ctx context.Context, repo Repository, open openProposal) error {
	err := open.proposal.turn().EnsureCanRespond(open.actorOrg.ID.String())
	if !errors.Is(err, domain.ErrNotYourTurn) {
		return err
	}
	awaiting, lookupErr := repo.Organization(ctx, open.proposal.AwaitingOrgID)
	if lookupErr != nil {
		return lookupErr
	}
	return domain.ErrNotYourTurn.With("pihak", awaiting.Name)
}

func (s *Service) Counter(ctx context.Context, actor Actor, proposalID uuid.UUID, offer OfferInput) error {
	if err := kernel.EnsureCanSign(kernel.Signer{IsVerified: actor.IsVerified, HasFreshStepUp: actor.HasFreshStepUp}); err != nil {
		return err
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockForActor(ctx, repo, actor, proposalID)
		if err != nil {
			return err
		}
		if err := ensureResponder(ctx, repo, open); err != nil {
			return err
		}
		if open.proposal.Kind == domain.KindAddProduct {
			offer.Terms = open.current.Terms
		}
		target, err := repo.Organization(ctx, open.proposal.otherParty(open.actorOrg.ID))
		if err != nil {
			return err
		}
		if err := s.Documents.Void(ctx, open.current.OfferDocumentID); err != nil {
			return fmt.Errorf("void previous offer: %w", err)
		}
		proposal := open.proposal
		proposal.FromOrgID, proposal.AwaitingOrgID, proposal.RevisionNo = open.actorOrg.ID, target.ID, open.current.No+1
		proposal.ExpiresAt, proposal.UpdatedAt = s.Clock.Now().Add(domain.ValidFor), s.Clock.Now()
		if err := repo.UpdateTurn(ctx, proposal); err != nil {
			return err
		}
		sides := parties{actor: open.actorOrg, target: target}
		return s.writeRevision(ctx, repo, revisionDraft{actor: actor, proposal: proposal, sides: sides, offer: offer, no: proposal.RevisionNo})
	})
}

func (s *Service) Accept(ctx context.Context, actor Actor, proposalID uuid.UUID, isStatementAccepted bool) error {
	if !isStatementAccepted {
		return kernel.Invalid("statement", "STATEMENT_REQUIRED")
	}
	if err := kernel.EnsureCanSign(kernel.Signer{IsVerified: actor.IsVerified, HasFreshStepUp: actor.HasFreshStepUp}); err != nil {
		return err
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockForActor(ctx, repo, actor, proposalID)
		if err != nil {
			return err
		}
		if err := ensureResponder(ctx, repo, open); err != nil {
			return err
		}
		if err := s.Documents.Accept(ctx, actor, open.current.OfferDocumentID); err != nil {
			return fmt.Errorf("accept agreement document: %w", err)
		}
		partnershipID, err := s.applyAgreement(ctx, repo, open)
		if err != nil {
			return err
		}
		now := s.Clock.Now()
		decision := Decision{ProposalID: proposalID, Status: domain.StatusAccepted, At: now, PartnershipID: &partnershipID}
		return s.finish(ctx, repo, open, decisionNotice{decision: decision, title: open.actorOrg.Name + " menerima ajuan " + open.proposal.Number})
	})
}

func (s *Service) applyAgreement(ctx context.Context, repo Repository, open openProposal) (uuid.UUID, error) {
	now := s.Clock.Now()
	version := AgreementVersion{
		ID: s.IDs.NewID(), PartnershipID: open.proposal.LedgerID, Version: 1, SourceDocumentID: open.current.OfferDocumentID,
		Terms: open.current.Terms, Items: open.current.Items, At: now,
	}
	if open.proposal.Kind == domain.KindNew {
		err := repo.OpenPartnership(ctx, PartnershipOpening{
			ID: open.proposal.LedgerID, ConsignorID: open.proposal.ConsignorID, StoreID: open.proposal.StoreID,
			DocumentID: open.current.OfferDocumentID, At: now,
		})
		if err != nil {
			return uuid.Nil, err
		}
		return version.PartnershipID, repo.ActivateAgreement(ctx, version)
	}
	current, err := repo.ActivePartnership(ctx, Pair{ConsignorID: open.proposal.ConsignorID, StoreID: open.proposal.StoreID})
	if err != nil {
		return uuid.Nil, domain.ErrNotActive
	}
	version.PartnershipID, version.Version, version.PreviousID = current.ID, current.Version+1, &current.AgreementID
	return current.ID, repo.ActivateAgreement(ctx, version)
}

type decisionNotice struct {
	decision Decision
	title    string
}

func (s *Service) finish(ctx context.Context, repo Repository, open openProposal, notice decisionNotice) error {
	if err := repo.Decide(ctx, notice.decision); err != nil {
		return err
	}
	if err := repo.CancelExpiry(ctx, open.proposal.ID, notice.decision.At); err != nil {
		return err
	}
	return repo.Notify(ctx, open.proposal.otherParty(open.actorOrg.ID), Notice{
		Type: "PROPOSAL_" + notice.decision.Status, Title: notice.title, Link: proposalLink + open.proposal.ID.String(), At: notice.decision.At,
	})
}

func (s *Service) Decline(ctx context.Context, actor Actor, proposalID uuid.UUID, reason string) error {
	if fields := domain.ValidateDeclineReason(reason); len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockForActor(ctx, repo, actor, proposalID)
		if err != nil {
			return err
		}
		if err := ensureResponder(ctx, repo, open); err != nil {
			return err
		}
		return s.close(ctx, repo, open, decisionNotice{
			decision: Decision{ProposalID: proposalID, Status: domain.StatusDeclined, Reason: reason, At: s.Clock.Now()},
			title:    open.actorOrg.Name + " menolak ajuan " + open.proposal.Number,
		})
	})
}

func (s *Service) Withdraw(ctx context.Context, actor Actor, proposalID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockForActor(ctx, repo, actor, proposalID)
		if err != nil {
			return err
		}
		if err := open.proposal.turn().EnsureCanWithdraw(open.actorOrg.ID.String()); err != nil {
			return err
		}
		return s.close(ctx, repo, open, decisionNotice{
			decision: Decision{ProposalID: proposalID, Status: domain.StatusWithdrawn, At: s.Clock.Now()},
			title:    open.actorOrg.Name + " menarik ajuan " + open.proposal.Number,
		})
	})
}

func (s *Service) close(ctx context.Context, repo Repository, open openProposal, notice decisionNotice) error {
	if err := s.Documents.Void(ctx, open.current.OfferDocumentID); err != nil {
		return fmt.Errorf("void offer: %w", err)
	}
	return s.finish(ctx, repo, open, notice)
}

func (s *Service) Expire(ctx context.Context, proposalID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		proposal, err := repo.LockProposal(ctx, proposalID)
		if err != nil {
			return err
		}
		if proposal.Status != domain.StatusOpen || s.Clock.Now().Before(proposal.ExpiresAt) {
			return nil
		}
		return s.expire(ctx, repo, proposal)
	})
}

func (s *Service) expire(ctx context.Context, repo Repository, proposal ProposalRecord) error {
	now := s.Clock.Now()
	revisions, err := repo.Revisions(ctx, proposal.ID)
	if err != nil || len(revisions) == 0 {
		return fmt.Errorf("load revisions: %w", err)
	}
	if err := s.Documents.Void(ctx, revisions[len(revisions)-1].OfferDocumentID); err != nil {
		return fmt.Errorf("void expired offer: %w", err)
	}
	if err := repo.Decide(ctx, Decision{ProposalID: proposal.ID, Status: domain.StatusExpired, At: now}); err != nil {
		return err
	}
	notice := Notice{Type: "PROPOSAL_EXPIRED", Title: "Ajuan " + proposal.Number + " kedaluwarsa", Link: proposalLink + proposal.ID.String(), At: now}
	if err := repo.Notify(ctx, proposal.ConsignorID, notice); err != nil {
		return err
	}
	return repo.Notify(ctx, proposal.StoreID, notice)
}
