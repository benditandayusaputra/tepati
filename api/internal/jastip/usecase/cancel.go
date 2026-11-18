package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type CancelInput struct {
	OrderID uuid.UUID
	Reason  string
}

type cancellation struct {
	code string
	note string
}

func (s *Service) CancelOrder(ctx context.Context, signer Signer, input CancelInput) error {
	if err := domain.ValidReason(input.Reason); err != nil {
		return err
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.partyView(ctx, repo, Actor{UserID: signer.UserID}, input.OrderID)
		if err != nil {
			return err
		}
		kind := s.actionsOf(view).CancelKind
		if kind == "" {
			return cancelRefusal(view.Order)
		}
		if kind == domain.CancelByJastiper && view.PaidNet+view.Pending > 0 && !signer.HasFreshStepUp {
			return ErrStepUpRequired
		}
		return s.cancel(ctx, repo, view, cancellation{code: kind, note: strings.TrimSpace(input.Reason)})
	})
}

func (s *Service) partyView(ctx context.Context, repo Repository, actor Actor, orderID uuid.UUID) (OrderView, error) {
	view, err := s.lockedView(ctx, repo, orderID)
	if err != nil {
		return OrderView{}, err
	}
	view.IsBuyer = view.Order.BuyerID == actor.UserID
	if view.IsBuyer {
		return view, nil
	}
	if _, err := s.ownSessionRead(ctx, repo, actor, view.Order.Session); err != nil {
		return OrderView{}, err
	}
	return view, nil
}

func (s *Service) cancel(ctx context.Context, repo Repository, view OrderView, c cancellation) error {
	now := s.Clock.Now()
	refund := view.PaidNet + view.Pending
	ending := OrderEnding{
		OrderID: view.Order.ID, Status: domain.OrderCancelled, CancelCode: c.code, Note: c.note,
		RefundDueAt: s.refundDue(refund, now), At: now,
	}
	if err := repo.EndOrder(ctx, ending); err != nil {
		return err
	}
	if c.code == domain.CancelLate {
		if err := s.journal().JastipLateCancelled(ctx, view.Order.ID); err != nil {
			return err
		}
	}
	if err := s.scheduleRefund(ctx, repo, ending); err != nil {
		return err
	}
	if err := s.notifyCancelled(ctx, repo, view, ending, refund); err != nil {
		return err
	}
	return s.completeIfDone(ctx, repo, view.Order.Session.ID)
}

func (s *Service) notifyCancelled(ctx context.Context, repo Repository, view OrderView, ending OrderEnding, refund int64) error {
	title := "Pesanan " + view.Order.Number + " " + cancelledBy(ending.CancelCode)
	if ending.RefundDueAt != nil {
		title += ". Pengembalian dana " + kernel.FormatRupiah(refund) + " paling lambat " + localLabel(*ending.RefundDueAt, view.Order.Session.Zone)
	}
	if ending.CancelCode == domain.CancelByJastiper {
		return s.notifyBuyer(ctx, repo, view.Order, "JASTIP_ORDER_CANCELLED", title)
	}
	return s.notifyJastiper(ctx, repo, view.Order, "JASTIP_ORDER_CANCELLED", title)
}

func cancelledBy(code string) string {
	switch code {
	case domain.CancelByJastiper:
		return "dibatalkan jastiper"
	case domain.CancelLate:
		return "dibatalkan karena terlambat"
	}
	return "dibatalkan pemesan"
}

func (s *Service) refundDue(amount int64, now time.Time) *time.Time {
	if amount <= 0 {
		return nil
	}
	due := now.Add(domain.RefundWindow)
	return &due
}

func (s *Service) scheduleRefund(ctx context.Context, repo Repository, ending OrderEnding) error {
	if ending.RefundDueAt == nil {
		return nil
	}
	return repo.ScheduleDeadline(ctx, DeadlineRefund, ending.OrderID, *ending.RefundDueAt)
}

func cancelRefusal(order Order) error {
	if hasBought(order) {
		return domain.ErrCannotCancelBought
	}
	return domain.ErrNotAllowed
}

func hasBought(order Order) bool {
	for _, line := range order.Lines {
		if line.Status == domain.LineBought || line.Status == domain.LineAwaitingApproval {
			return true
		}
	}
	return false
}

func (s *Service) CancelLine(ctx context.Context, actor Actor, lineID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		line, order, err := s.lineScope(ctx, repo, lineID)
		if err != nil {
			return err
		}
		if order.BuyerID != actor.UserID {
			return kernel.ErrNotFound
		}
		if line.Status == domain.LineBought || line.Status == domain.LineAwaitingApproval {
			return domain.ErrCannotCancelBought
		}
		if line.Status != domain.LinePending || !isEarlyOrder(order.Status) {
			return domain.ErrNotAllowed
		}
		line.Status = domain.LineCancelled
		if err := repo.SaveLine(ctx, line, s.Clock.Now()); err != nil {
			return err
		}
		return s.notifyJastiper(ctx, repo, order, "JASTIP_LINE_CANCELLED", line.Name+" di "+order.Number+" dibatalkan pemesan")
	})
}
