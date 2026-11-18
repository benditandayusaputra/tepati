package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	DeadlineSettleFirst  = "JASTIP_SETTLE_FIRST"
	DeadlineSettleSecond = "JASTIP_SETTLE_SECOND"
)

func (s *Service) DeclareDefault(ctx context.Context, actor Actor, orderID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, orderID)
		if err != nil {
			return err
		}
		if _, err := s.ownSessionRead(ctx, repo, actor, view.Order.Session); err != nil {
			return err
		}
		now := s.Clock.Now()
		if !domain.CanDefault(defaultFactsOf(view, now)) {
			return domain.ErrNotAllowed
		}
		return s.endDefaulted(ctx, repo, view)
	})
}

func (s *Service) endDefaulted(ctx context.Context, repo Repository, view OrderView) error {
	settlement := defaultPreview(view)
	now := s.Clock.Now()
	ending := OrderEnding{OrderID: view.Order.ID, Status: domain.OrderDefaulted, Withheld: settlement, RefundDueAt: s.refundDue(settlement.Refund, now), At: now}
	if err := repo.EndOrder(ctx, ending); err != nil {
		return err
	}
	if err := s.journal().JastipDefaulted(ctx, view.Order.ID); err != nil {
		return err
	}
	if err := s.scheduleRefund(ctx, repo, ending); err != nil {
		return err
	}
	if err := s.notifyBuyer(ctx, repo, view.Order, "JASTIP_ORDER_DEFAULTED", defaultedTitle(view.Order.Number, settlement)); err != nil {
		return err
	}
	return s.completeIfDone(ctx, repo, view.Order.Session.ID)
}

func defaultedTitle(number string, settlement domain.Default) string {
	return "Pesanan " + number + " dinyatakan wanprestasi. Jastiper menahan " + kernel.FormatRupiah(settlement.Withheld) +
		" dan mengembalikan " + kernel.FormatRupiah(settlement.Refund)
}

func defaultFactsOf(view OrderView, now time.Time) domain.DefaultFacts {
	return domain.DefaultFacts{Status: view.Order.Status, Obligation: view.Obligation, BillApproved: view.Order.BillApproved, Now: now}
}

func defaultPreview(view OrderView) domain.Default {
	if view.Order.Bill == nil {
		return domain.Default{}
	}
	return domain.DefaultSettlement(*view.Order.Bill, view.PaidNet, view.Order.Session.Terms.CompensationBPS)
}

func (s *Service) scheduleSettlement(ctx context.Context, repo Repository, view OrderView) error {
	if view.Order.Bill == nil || view.PaidNet+view.Pending >= view.Order.Bill.Total {
		return nil
	}
	now := s.Clock.Now()
	if err := repo.ScheduleDeadline(ctx, DeadlineSettleFirst, view.Order.ID, now.Add(domain.SettleFirstReminder)); err != nil {
		return err
	}
	return repo.ScheduleDeadline(ctx, DeadlineSettleSecond, view.Order.ID, now.Add(domain.SettleSecondReminder))
}

func (s *Service) RemindSettlement(ctx context.Context, orderID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, orderID)
		if err != nil {
			return err
		}
		order := view.Order
		if order.Status != domain.OrderFulfilling || view.Obligation <= 0 || order.BillApproved == nil {
			return nil
		}
		opensAt := localLabel(domain.DefaultOpensAt(*order.BillApproved), order.Session.Zone)
		title := "Lunasi " + kernel.FormatRupiah(view.Obligation) + " untuk " + order.Number + ". Mulai " + opensAt +
			" jastiper boleh menyatakan wanprestasi"
		now := s.Clock.Now()
		return repo.Notify(ctx, Notice{UserID: &order.BuyerID, Type: "JASTIP_SETTLE_REMINDER", Title: title, Link: orderLink + order.ID.String(), IsUrgent: true, CreatedAt: now})
	})
}
