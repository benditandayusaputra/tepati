package usecase

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	minRating    = 1
	maxRating    = 5
	maxComment   = 500
	frozenReason = "Ada pengembalian dana lewat tempo"
)

func (s *Service) Ship(ctx context.Context, actor Actor, orderID uuid.UUID, courier, tracking string) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, orderID)
		if err != nil {
			return err
		}
		if _, err := s.ownSessionRead(ctx, repo, actor, view.Order.Session); err != nil {
			return err
		}
		if view.Order.Status != domain.OrderFulfilling || view.Order.ShippedAt != nil {
			return domain.ErrNotAllowed
		}
		if view.Order.Bill.Total > view.PaidNet {
			return domain.ErrBalanceNotPaid
		}
		if err := repo.Ship(ctx, orderID, strings.TrimSpace(courier), strings.TrimSpace(tracking), s.Clock.Now()); err != nil {
			return err
		}
		return s.notifyBuyer(ctx, repo, view.Order, "JASTIP_SHIPPED", "Pesanan "+view.Order.Number+" dikirim")
	})
}

func (s *Service) Receive(ctx context.Context, actor Actor, orderID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, orderID)
		if err != nil {
			return err
		}
		if view.Order.BuyerID != actor.UserID {
			return kernel.ErrNotFound
		}
		if view.Order.Status != domain.OrderFulfilling || view.Order.ShippedAt == nil || view.Order.ReceivedAt != nil {
			return domain.ErrNotAllowed
		}
		status := domain.OrderCompleted
		if view.RefundOwed > 0 {
			status = domain.OrderFulfilling
		}
		if err := repo.Receive(ctx, orderID, status, s.Clock.Now()); err != nil {
			return err
		}
		if err := s.journal().JastipReceived(ctx, orderID); err != nil {
			return err
		}
		return s.notifyJastiper(ctx, repo, view.Order, "JASTIP_RECEIVED", "Pesanan "+view.Order.Number+" diterima pemesan")
	})
}

func (s *Service) ReviewOrder(ctx context.Context, actor Actor, orderID uuid.UUID, review Review) error {
	length := utf8.RuneCountInString(review.Comment)
	if review.Rating < minRating || review.Rating > maxRating || length > maxComment {
		return kernel.Invalid("rating", "REVIEW_INVALID")
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		order, err := repo.LockOrder(ctx, orderID)
		if err != nil {
			return err
		}
		if order.BuyerID != actor.UserID {
			return kernel.ErrNotFound
		}
		existing, err := repo.Review(ctx, orderID)
		if err != nil {
			return err
		}
		if order.Status != domain.OrderCompleted || existing != nil {
			return domain.ErrNotAllowed
		}
		review.CreatedAt = s.Clock.Now()
		return repo.InsertReview(ctx, orderID, review)
	})
}

func (s *Service) ExpireUpfront(ctx context.Context, orderID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, orderID)
		if err != nil || view.Order.Status != domain.OrderAgreed || view.PaidNet+view.Pending > 0 {
			return err
		}
		return repo.SetOrderStatus(ctx, orderID, domain.OrderExpired, s.Clock.Now())
	})
}

func (s *Service) ExpireApproval(ctx context.Context, lineID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		line, _, err := s.lineScope(ctx, repo, lineID)
		if err != nil || line.Status != domain.LineAwaitingApproval {
			return err
		}
		return s.applyApproval(ctx, repo, line, false)
	})
}

func (s *Service) DeemBill(ctx context.Context, orderID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, orderID)
		if err != nil || view.Order.Status != domain.OrderBilled {
			return err
		}
		return s.approveBill(ctx, repo, view)
	})
}

func (s *Service) DecideUndecided(ctx context.Context, sessionID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		orderIDs, err := repo.ActiveOrders(ctx, sessionID)
		if err != nil {
			return err
		}
		for _, orderID := range orderIDs {
			if err := s.closeUndecided(ctx, repo, orderID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) closeUndecided(ctx context.Context, repo Repository, orderID uuid.UUID) error {
	order, err := repo.LockOrder(ctx, orderID)
	if err != nil {
		return err
	}
	hasBought := false
	for _, line := range order.Lines {
		hasBought = hasBought || line.Status == domain.LineBought
		if line.Status != domain.LinePending && line.Status != domain.LineAwaitingApproval {
			continue
		}
		line.Status, line.Note, line.ApprovalDueAt = domain.LineUnavailable, undecidedNote, nil
		if err := repo.SaveLine(ctx, line, s.Clock.Now()); err != nil {
			return err
		}
	}
	if hasBought {
		return nil
	}
	refreshed, err := repo.LockOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if err := s.bill(ctx, repo, refreshed, 0); err != nil {
		return err
	}
	view, err := s.lockedView(ctx, repo, orderID)
	if err != nil {
		return err
	}
	return s.approveBill(ctx, repo, view)
}

func (s *Service) RefundDue(ctx context.Context, orderID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, orderID)
		if err != nil || view.RefundOwed <= 0 || view.Order.RefundDueAt == nil {
			return err
		}
		now := s.Clock.Now()
		if err := repo.MarkRefundOverdue(ctx, orderID, now); err != nil {
			return err
		}
		if err := repo.ScheduleDeadline(ctx, DeadlineFreeze, orderID, now.Add(domain.FreezeAfter)); err != nil {
			return err
		}
		title := "Pengembalian dana " + view.Order.Number + " lewat tempo"
		if err := s.notifyBuyer(ctx, repo, view.Order, "JASTIP_REFUND_OVERDUE", title); err != nil {
			return err
		}
		return s.notifyJastiper(ctx, repo, view.Order, "JASTIP_REFUND_OVERDUE", title+". Sesi Anda dibekukan dalam 24 jam bila belum dibayar")
	})
}

func (s *Service) FreezeOverdue(ctx context.Context, orderID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		order, err := repo.LockOrder(ctx, orderID)
		if err != nil || order.RefundOverdue == nil {
			return err
		}
		return repo.Freeze(ctx, order.Session.JastiperID, frozenReason, s.Clock.Now())
	})
}
