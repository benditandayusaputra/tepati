package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type ProposalInput struct {
	Proposal        map[string]int64
	Note            string
	EvidenceFileIDs []uuid.UUID
}

type step struct {
	move     domain.Move
	round    Round
	proposal map[string]int64
}

type party struct {
	actor  Actor
	side   string
	record Record
}

func (s *Service) Propose(ctx context.Context, actor Actor, disputeID uuid.UUID, input ProposalInput) error {
	if fields := domain.ValidateOptionalNote(input.Note); len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	return s.act(ctx, actor, disputeID, func(ctx context.Context, repo Repository, p party) (step, error) {
		if err := ensureOwnEvidence(ctx, repo, input.EvidenceFileIDs, actor.UserID); err != nil {
			return step{}, err
		}
		subject, err := s.subjectOf(p.record)
		if err != nil {
			return step{}, err
		}
		isBounded, err := subject.Assess(ctx, Claim{
			SubjectID: p.record.SubjectID, Reason: p.record.Reason, ClaimantSide: p.record.ClaimantSide, Proposal: input.Proposal,
		})
		if err != nil {
			return step{}, err
		}
		return step{
			move:     domain.Move{Action: domain.ActionPropose, IsBounded: isBounded},
			round:    Round{Proposal: input.Proposal, Note: input.Note, EvidenceFileIDs: input.EvidenceFileIDs},
			proposal: input.Proposal,
		}, nil
	})
}

func (s *Service) Accept(ctx context.Context, actor Actor, disputeID uuid.UUID) error {
	if err := kernel.EnsureCanSign(kernel.Signer{IsVerified: actor.IsVerified, HasFreshStepUp: actor.HasFreshStepUp}); err != nil {
		return err
	}
	return s.act(ctx, actor, disputeID, func(_ context.Context, _ Repository, p party) (step, error) {
		return step{move: domain.Move{Action: domain.ActionAccept}, round: Round{Proposal: p.record.Proposal}}, nil
	})
}

func (s *Service) Maintain(ctx context.Context, actor Actor, disputeID uuid.UUID, note string) error {
	if fields := domain.ValidateReasonNote(note); len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	return s.act(ctx, actor, disputeID, func(context.Context, Repository, party) (step, error) {
		return step{move: domain.Move{Action: domain.ActionMaintain}, round: Round{Note: note}}, nil
	})
}

func (s *Service) Withdraw(ctx context.Context, actor Actor, disputeID uuid.UUID) error {
	return s.act(ctx, actor, disputeID, func(context.Context, Repository, party) (step, error) {
		return step{move: domain.Move{Action: domain.ActionWithdraw}}, nil
	})
}

type stepBuilder func(ctx context.Context, repo Repository, p party) (step, error)

func (s *Service) act(ctx context.Context, actor Actor, disputeID uuid.UUID, build stepBuilder) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		p, err := s.lockAsParty(ctx, repo, actor, disputeID)
		if err != nil {
			return err
		}
		next, err := build(ctx, repo, p)
		if err != nil {
			return err
		}
		next.move.By, next.round.Side, next.round.ByUser = p.record.RoleOf(p.side), p.side, &actor.UserID
		return s.advance(ctx, repo, p.record, next)
	})
}

func (s *Service) lockAsParty(ctx context.Context, repo Repository, actor Actor, disputeID uuid.UUID) (party, error) {
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return party{}, err
	}
	partnershipID, err := repo.DisputePartnership(ctx, disputeID)
	if err != nil {
		return party{}, err
	}
	parties, err := repo.LockPartnership(ctx, partnershipID)
	if err != nil {
		return party{}, err
	}
	side, isParty := parties.SideOf(own.ID)
	if !isParty {
		return party{}, kernel.ErrNotFound
	}
	record, err := repo.Lock(ctx, disputeID)
	return party{actor: actor, side: side, record: record}, err
}

func (s *Service) RespondDeadline(ctx context.Context, disputeID uuid.UUID) error {
	return s.system(ctx, disputeID, func(record Record) bool {
		return record.RespondBy != nil && !s.Clock.Now().Before(*record.RespondBy) && record.State.Status != domain.StatusEscalated
	}, domain.ActionSilence)
}

func (s *Service) EscalationDeadline(ctx context.Context, disputeID uuid.UUID) error {
	return s.system(ctx, disputeID, func(record Record) bool {
		return record.EscalatedAt != nil && !s.Clock.Now().Before(record.EscalatedAt.Add(domain.EscalationWindow))
	}, domain.ActionEscalationExpired)
}

func (s *Service) system(ctx context.Context, disputeID uuid.UUID, isDue func(Record) bool, action domain.Action) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnershipID, err := repo.DisputePartnership(ctx, disputeID)
		if err != nil {
			return err
		}
		if _, err := repo.LockPartnership(ctx, partnershipID); err != nil {
			return err
		}
		record, err := repo.Lock(ctx, disputeID)
		if err != nil || !record.State.IsActive() || !isDue(record) {
			return err
		}
		return s.advance(ctx, repo, record, step{move: domain.Move{Action: action, By: domain.RoleSystem}})
	})
}

func (s *Service) advance(ctx context.Context, repo Repository, record Record, next step) error {
	state, err := domain.Next(record.State, next.move)
	if err != nil {
		return err
	}
	now := s.Clock.Now()
	next.round.ID, next.round.DisputeID, next.round.Action, next.round.At = s.IDs.NewID(), record.ID, next.move.Action, now
	if err := repo.AppendRound(ctx, next.round); err != nil {
		return err
	}
	previous := record.State
	record.State, record.UpdatedAt = state, now
	if next.proposal != nil {
		record.Proposal, record.ProposedBySide = next.proposal, next.round.Side
	}
	if err := s.settle(ctx, repo, &record, previous); err != nil {
		return err
	}
	return repo.Update(ctx, record)
}

func (s *Service) settle(ctx context.Context, repo Repository, record *Record, previous domain.State) error {
	switch {
	case record.State.Status == domain.StatusEscalated:
		return s.escalate(ctx, repo, record, previous)
	case record.State.IsActive():
		return s.awaitTurn(ctx, repo, record)
	default:
		return s.resolve(ctx, repo, record)
	}
}
