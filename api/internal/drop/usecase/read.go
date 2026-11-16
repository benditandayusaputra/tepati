package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
)

type Detail struct {
	Drop          DropRecord
	MySide        string
	Items         []ItemRecord
	Events        []EventView
	Evidence      []Evidence
	CanConfirm    bool
	CanCancel     bool
	CanReceive    bool
	CanMarkArrive bool
	DeemedAt      *time.Time
	TransitTaskAt *time.Time
}

func (s *Service) Get(ctx context.Context, actor Actor, dropID uuid.UUID) (Detail, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Detail{}, err
	}
	drop, err := repo.Drop(ctx, dropID, own.ID)
	if err != nil {
		return Detail{}, err
	}
	items, err := repo.Items(ctx, dropID)
	if err != nil {
		return Detail{}, err
	}
	events, err := repo.Events(ctx, dropID)
	if err != nil {
		return Detail{}, err
	}
	evidence, err := repo.EvidenceOf(ctx, dropID)
	if err != nil {
		return Detail{}, err
	}
	side := domain.SideConsignor
	if own.ID == drop.StoreID {
		side = domain.SideStore
	}
	detail := Detail{Drop: drop, MySide: side, Items: items, Events: events, Evidence: evidence}
	s.fillActions(ctx, &detail)
	return detail, nil
}

func (s *Service) fillActions(ctx context.Context, detail *Detail) {
	drop, now := detail.Drop, s.Clock.Now()
	isApprover := detail.MySide != drop.RecorderSide
	detail.CanConfirm = isApprover && drop.Status == domain.StatusRecorded
	detail.CanCancel = drop.Status == domain.StatusRecorded && !isApprover && domain.CanStoreCancel(drop.ReceivedAt, now, false)
	detail.CanReceive = detail.MySide == domain.SideStore && drop.RecorderSide == domain.SideConsignor &&
		(drop.Status == domain.StatusInTransit || drop.Status == domain.StatusArrived)
	detail.CanMarkArrive = detail.MySide == domain.SideConsignor && drop.Status == domain.StatusInTransit
	switch drop.Status {
	case domain.StatusRecorded:
		deemed := drop.ReceivedAt.Add(domain.ConfirmWindow)
		detail.DeemedAt = &deemed
	case domain.StatusArrived:
		if due, err := s.dueSkippingClosed(ctx, drop, *drop.ArrivedAt, domain.ConfirmWindow); err == nil {
			detail.DeemedAt = &due
		}
	case domain.StatusInTransit:
		task := drop.DispatchedAt.Add(domain.TransitTaskAfter)
		detail.TransitTaskAt = &task
	}
}

func (s *Service) List(ctx context.Context, actor Actor, filter Filter) ([]DropRecord, uuid.UUID, error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	drops, err := repo.Drops(ctx, own.ID, filter)
	return drops, own.ID, err
}

type Sheet struct {
	Partnership Partnership
	Terms       []Term
}

func (s *Service) Form(ctx context.Context, actor Actor, partnershipID uuid.UUID) (Sheet, error) {
	var sheet Sheet
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		scope, err := s.openPartnership(ctx, repo, actor, partnershipID)
		if err != nil {
			return err
		}
		terms, err := repo.AgreementTerms(ctx, scope.partnership.AgreementID)
		sheet = Sheet{Partnership: scope.partnership, Terms: terms}
		return err
	})
	return sheet, err
}
