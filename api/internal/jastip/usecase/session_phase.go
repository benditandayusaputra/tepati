package usecase

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
)

const (
	DeadlineSessionClose   = "JASTIP_SESSION_CLOSE"
	DeadlineSessionShop    = "JASTIP_SESSION_SHOP"
	DeadlineSessionDeliver = "JASTIP_SESSION_DELIVER"
)

type phaseMove struct {
	from  []string
	to    string
	dueOf func(Session) time.Time
}

func closeMove() phaseMove {
	return phaseMove{from: []string{domain.SessionOpen}, to: domain.SessionClosed, dueOf: func(session Session) time.Time { return session.OrderDeadline }}
}

func shopMove() phaseMove {
	return phaseMove{
		from: []string{domain.SessionOpen, domain.SessionClosed}, to: domain.SessionShopping,
		dueOf: func(session Session) time.Time { return session.ShopStart },
	}
}

func deliverMove() phaseMove {
	return phaseMove{
		from: []string{domain.SessionOpen, domain.SessionClosed, domain.SessionShopping}, to: domain.SessionDelivery,
		dueOf: func(session Session) time.Time { return session.ShopEnd },
	}
}

type scheduledPhase struct {
	kind string
	due  time.Time
}

func (s *Service) schedulePhases(ctx context.Context, repo Repository, session Session) error {
	phases := []scheduledPhase{
		{kind: DeadlineSessionClose, due: session.OrderDeadline},
		{kind: DeadlineSessionShop, due: session.ShopStart},
		{kind: DeadlineSessionDeliver, due: session.ShopEnd},
		{kind: DeadlineUndecided, due: session.ShopEnd.Add(domain.UndecidedAfter)},
	}
	for _, phase := range phases {
		if err := repo.ScheduleDeadline(ctx, phase.kind, session.ID, phase.due); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) CloseAtDeadline(ctx context.Context, sessionID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		_, err := s.movePhase(ctx, repo, sessionID, closeMove())
		return err
	})
}

func (s *Service) StartShopping(ctx context.Context, sessionID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		_, err := s.movePhase(ctx, repo, sessionID, shopMove())
		return err
	})
}

func (s *Service) FinishShopping(ctx context.Context, sessionID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		moved, err := s.movePhase(ctx, repo, sessionID, deliverMove())
		if err != nil || !moved {
			return err
		}
		return s.completeIfDone(ctx, repo, sessionID)
	})
}

func (s *Service) movePhase(ctx context.Context, repo Repository, sessionID uuid.UUID, move phaseMove) (bool, error) {
	session, err := repo.LockSession(ctx, sessionID)
	if err != nil {
		return false, err
	}
	now := s.Clock.Now()
	if !slices.Contains(move.from, session.Status) || now.Before(move.dueOf(session)) {
		return false, nil
	}
	return true, repo.SetSessionStatus(ctx, sessionID, move.to, now)
}

func (s *Service) completeIfDone(ctx context.Context, repo Repository, sessionID uuid.UUID) error {
	session, err := repo.Session(ctx, sessionID)
	if err != nil || session.Status != domain.SessionDelivery {
		return err
	}
	orders, err := repo.OrdersOfSession(ctx, sessionID)
	if err != nil {
		return err
	}
	for _, order := range orders {
		final, err := s.isFinal(ctx, repo, order)
		if err != nil || !final {
			return err
		}
	}
	return repo.SetSessionStatus(ctx, sessionID, domain.SessionCompleted, s.Clock.Now())
}

func (s *Service) isFinal(ctx context.Context, repo Repository, summary OrderSummary) (bool, error) {
	switch summary.Status {
	case domain.OrderCompleted, domain.OrderExpired:
		return true, nil
	case domain.OrderCancelled, domain.OrderDefaulted, domain.OrderFulfilling:
	default:
		return false, nil
	}
	order, err := repo.Order(ctx, summary.ID)
	if err != nil {
		return false, err
	}
	view, err := s.viewOf(ctx, repo, order)
	if err != nil {
		return false, err
	}
	if summary.Status != domain.OrderFulfilling {
		return view.RefundOwed == 0, nil
	}
	isEmptyBill := order.Bill != nil && order.Bill.Goods == 0
	return isEmptyBill && view.Obligation == 0 && view.RefundOwed == 0, nil
}
