package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
)

type ProposalInput struct {
	StartLocal string
	EndLocal   string
}

func (s *Service) Confirm(ctx context.Context, actor Actor, planID uuid.UUID) error {
	return s.answer(ctx, actor, planID, func(ctx context.Context, repo Repository, open *openPlan) (decision, error) {
		if err := s.transition(&open.plan, domain.ActionConfirm); err != nil {
			return decision{}, err
		}
		return decision{event: "PLAN_CONFIRMED", notify: open.plan.ConsignorID, title: open.plan.StoreName + " siap menerima rencana antar " + open.plan.Number}, nil
	})
}

func (s *Service) Propose(ctx context.Context, actor Actor, planID uuid.UUID, input ProposalInput) error {
	return s.answer(ctx, actor, planID, func(ctx context.Context, repo Repository, open *openPlan) (decision, error) {
		window, err := windowOf(input.StartLocal, input.EndLocal, open.partnership.Zone)
		if err != nil {
			return decision{}, err
		}
		day, err := s.dayOf(ctx, open.partnership, window.Start)
		if err != nil {
			return decision{}, err
		}
		if err := domain.ValidateDay(window, day); err != nil {
			return decision{}, err
		}
		if err := s.transition(&open.plan, domain.ActionPropose); err != nil {
			return decision{}, err
		}
		open.plan.Proposed = &window
		err = repo.ScheduleDeadline(ctx, Deadline{Kind: DeadlineProposal, SubjectType: SubjectPlan, SubjectID: open.plan.ID, DueAt: window.Start})
		return decision{event: "PLAN_RESCHEDULE_PROPOSED", notify: open.plan.ConsignorID, title: open.plan.StoreName + " mengusulkan jam lain untuk " + open.plan.Number}, err
	})
}

func (s *Service) Decline(ctx context.Context, actor Actor, planID uuid.UUID, reason string) error {
	if err := validReason(reason); err != nil {
		return err
	}
	return s.answer(ctx, actor, planID, func(ctx context.Context, repo Repository, open *openPlan) (decision, error) {
		if err := s.transition(&open.plan, domain.ActionDecline); err != nil {
			return decision{}, err
		}
		open.plan.DeclineReason = reason
		return decision{event: "PLAN_DECLINED", notify: open.plan.ConsignorID, title: open.plan.StoreName + " tidak bisa menerima " + open.plan.Number}, nil
	})
}

type answerStep func(ctx context.Context, repo Repository, open *openPlan) (decision, error)

func (s *Service) answer(ctx context.Context, actor Actor, planID uuid.UUID, step answerStep) error {
	return s.act(ctx, actor, planAction{planID: planID, side: SideStore, step: step})
}

func (s *Service) AcceptProposal(ctx context.Context, actor Actor, planID uuid.UUID) error {
	return s.act(ctx, actor, planAction{planID: planID, side: SideConsignor, step: func(ctx context.Context, repo Repository, open *openPlan) (decision, error) {
		if err := s.transition(&open.plan, domain.ActionAcceptProposal); err != nil {
			return decision{}, err
		}
		if open.plan.Proposed != nil {
			open.plan.Window, open.plan.Proposed = *open.plan.Proposed, nil
		}
		return decision{event: "PLAN_CONFIRMED", notify: open.plan.StoreID, title: open.plan.ConsignorName + " setuju jam baru " + open.plan.Number}, nil
	}})
}

func (s *Service) Cancel(ctx context.Context, actor Actor, planID uuid.UUID, reason string) error {
	if err := validReason(reason); err != nil {
		return err
	}
	return s.act(ctx, actor, planAction{planID: planID, side: SideConsignor, step: func(ctx context.Context, repo Repository, open *openPlan) (decision, error) {
		if err := s.transition(&open.plan, domain.ActionCancel); err != nil {
			return decision{}, err
		}
		open.plan.CancelReason = reason
		open.plan.IsShortNotice = domain.IsShortNotice(s.Clock.Now(), open.plan.Window.Start)
		return decision{event: "PLAN_CANCELLED", notify: open.plan.StoreID, title: open.plan.ConsignorName + " membatalkan rencana antar " + open.plan.Number}, nil
	}})
}

type planAction struct {
	planID uuid.UUID
	side   string
	step   answerStep
}

func (s *Service) act(ctx context.Context, actor Actor, action planAction) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockPlanAs(ctx, repo, actor, action.planID, action.side)
		if err != nil {
			return err
		}
		d, err := action.step(ctx, repo, &open)
		if err != nil {
			return err
		}
		now := s.Clock.Now()
		if err := repo.UpdatePlan(ctx, open.plan, now); err != nil {
			return err
		}
		if open.plan.Status != domain.StatusRescheduleProposed {
			if err := repo.CancelDeadlines(ctx, SubjectPlan, open.plan.ID, now); err != nil {
				return err
			}
		}
		d.plan, d.actor = open.plan, &actor.UserID
		return s.decide(ctx, repo, d)
	})
}
