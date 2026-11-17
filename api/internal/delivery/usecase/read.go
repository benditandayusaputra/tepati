package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
)

const (
	lookBack  = 12 * time.Hour
	lookAhead = 48 * time.Hour
)

type PlanView struct {
	Plan
	MySide     string
	CanConfirm bool
	CanAccept  bool
	CanCancel  bool
	CanNoShow  bool
	CanFail    bool
}

func (s *Service) Get(ctx context.Context, actor Actor, planID uuid.UUID) (PlanView, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return PlanView{}, err
	}
	plan, err := repo.Plan(ctx, planID, own.ID)
	if err != nil {
		return PlanView{}, err
	}
	return s.viewOf(plan, own.ID), nil
}

func (s *Service) Upcoming(ctx context.Context, actor Actor) ([]PlanView, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	now := s.Clock.Now()
	plans, err := repo.Plans(ctx, own.ID, domain.Window{Start: now.Add(-lookBack), End: now.Add(lookAhead)})
	if err != nil {
		return nil, err
	}
	views := make([]PlanView, 0, len(plans))
	for _, plan := range plans {
		views = append(views, s.viewOf(plan, own.ID))
	}
	return views, nil
}

func (s *Service) viewOf(plan Plan, orgID uuid.UUID) PlanView {
	side := SideConsignor
	if orgID == plan.StoreID {
		side = SideStore
	}
	can := func(action domain.Action) bool {
		_, err := domain.Next(plan.Status, action)
		return err == nil
	}
	now := s.Clock.Now()
	isStore, isConsignor := side == SideStore, side == SideConsignor
	return PlanView{
		Plan: plan, MySide: side,
		CanConfirm: isStore && can(domain.ActionConfirm),
		CanAccept:  isConsignor && can(domain.ActionAcceptProposal),
		CanCancel:  isConsignor && can(domain.ActionCancel),
		CanNoShow:  isStore && can(domain.ActionNoShow) && domain.CanMarkNoShow(plan.Window.End, now),
		CanFail:    isConsignor && can(domain.ActionFail) && !now.Before(plan.Window.Start),
	}
}

func (s *Service) GetFailed(ctx context.Context, actor Actor, failedID uuid.UUID) (FailedView, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return FailedView{}, err
	}
	view, err := repo.Failed(ctx, failedID, own.ID)
	if err != nil {
		return FailedView{}, err
	}
	view.MySide = SideConsignor
	if own.ID == view.StoreID {
		view.MySide = SideStore
	}
	isOpen := view.Status == domain.FailedRecorded && s.Clock.Now().Before(view.RecordedAt.Add(domain.RejectWindow))
	view.CanObject = view.MySide == SideStore && isOpen
	return view, nil
}
