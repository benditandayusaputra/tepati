package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type Allowed struct {
	Accept   bool
	Propose  bool
	Maintain bool
	Withdraw bool
}

type Detail struct {
	Record           Record
	MySide           string
	Subject          Description
	Rounds           []Round
	Correction       *CorrectionRecord
	Allowed          Allowed
	EscalationEndsAt *time.Time
}

func (s *Service) Get(ctx context.Context, actor Actor, disputeID uuid.UUID) (Detail, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Detail{}, err
	}
	record, err := repo.Get(ctx, disputeID, own.ID)
	if err != nil {
		return Detail{}, err
	}
	side, isParty := record.Parties.SideOf(own.ID)
	if !isParty {
		return Detail{}, kernel.ErrNotFound
	}
	detail := Detail{Record: record, MySide: side, Allowed: allowedFor(record.State, record.RoleOf(side))}
	if detail.Subject, err = s.describe(ctx, record); err != nil {
		return Detail{}, err
	}
	if detail.Rounds, err = repo.Rounds(ctx, disputeID); err != nil {
		return Detail{}, err
	}
	if record.EscalatedAt != nil && record.State.Status == domain.StatusEscalated {
		ends := record.EscalatedAt.Add(domain.EscalationWindow)
		detail.EscalationEndsAt = &ends
	}
	detail.Correction, err = repo.CorrectionOf(ctx, disputeID)
	return detail, err
}

func (s *Service) describe(ctx context.Context, record Record) (Description, error) {
	subject, err := s.subjectOf(record)
	if err != nil {
		return Description{}, err
	}
	return subject.Describe(ctx, Claim{SubjectID: record.SubjectID, Reason: record.Reason, ClaimantSide: record.ClaimantSide})
}

func allowedFor(state domain.State, role domain.Role) Allowed {
	can := func(action domain.Action) bool {
		_, err := domain.Next(state, domain.Move{Action: action, By: role})
		return err == nil
	}
	return Allowed{
		Accept: can(domain.ActionAccept), Propose: can(domain.ActionPropose),
		Maintain: can(domain.ActionMaintain), Withdraw: can(domain.ActionWithdraw),
	}
}

func (s *Service) List(ctx context.Context, actor Actor, filter Filter) ([]Record, uuid.UUID, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	records, err := repo.List(ctx, own.ID, filter)
	return records, own.ID, err
}
