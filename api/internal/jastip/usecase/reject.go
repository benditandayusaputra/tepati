package usecase

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type RejectInput struct {
	PaymentID uuid.UUID
	Reason    string
}

func (s *Service) RejectPayment(ctx context.Context, actor Actor, input RejectInput) error {
	if err := domain.ValidReason(input.Reason); err != nil {
		return err
	}
	reason := strings.TrimSpace(input.Reason)
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		payment, view, err := s.rejectScope(ctx, repo, input.PaymentID)
		if err != nil {
			return err
		}
		if _, err := s.ownSessionRead(ctx, repo, actor, view.Order.Session); err != nil || payment.Kind != KindPayment {
			return firstError(err, kernel.ErrNotFound)
		}
		refreshed, err := s.rejectPending(ctx, repo, payment, reason)
		if err != nil {
			return err
		}
		if err := s.settleAfterRejectedPayment(ctx, repo, refreshed); err != nil {
			return err
		}
		return s.notifyBuyer(ctx, repo, view.Order, "JASTIP_PAYMENT_REJECTED", "Pembayaran untuk "+view.Order.Number+" ditolak jastiper: "+reason)
	})
}

func (s *Service) RejectRefund(ctx context.Context, actor Actor, input RejectInput) error {
	if err := domain.ValidReason(input.Reason); err != nil {
		return err
	}
	reason := strings.TrimSpace(input.Reason)
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		refund, view, err := s.rejectScope(ctx, repo, input.PaymentID)
		if err != nil {
			return err
		}
		if view.Order.BuyerID != actor.UserID || refund.Kind != KindRefund {
			return kernel.ErrNotFound
		}
		refreshed, err := s.rejectPending(ctx, repo, refund, reason)
		if err != nil {
			return err
		}
		if err := s.overdueAfterRejectedRefund(ctx, repo, refreshed); err != nil {
			return err
		}
		return s.notifyJastiper(ctx, repo, view.Order, "JASTIP_REFUND_REJECTED", "Pengembalian dana "+view.Order.Number+" ditolak pemesan: "+reason)
	})
}

func (s *Service) rejectScope(ctx context.Context, repo Repository, paymentID uuid.UUID) (Payment, OrderView, error) {
	payment, err := repo.LockPayment(ctx, paymentID)
	if err != nil {
		return Payment{}, OrderView{}, err
	}
	view, err := s.lockedView(ctx, repo, payment.OrderID)
	return payment, view, err
}

func (s *Service) rejectPending(ctx context.Context, repo Repository, payment Payment, reason string) (OrderView, error) {
	if payment.Status != domain.PaymentPending {
		return OrderView{}, domain.ErrNotAllowed
	}
	if err := repo.RejectPayment(ctx, payment.ID, reason, s.Clock.Now()); err != nil {
		return OrderView{}, err
	}
	return s.lockedView(ctx, repo, payment.OrderID)
}

func (s *Service) settleAfterRejectedPayment(ctx context.Context, repo Repository, view OrderView) error {
	order := view.Order
	isUpfrontLate := order.Status == domain.OrderAgreed && order.UpfrontDueAt != nil && !s.Clock.Now().Before(*order.UpfrontDueAt)
	if isUpfrontLate {
		return s.expireUnpaid(ctx, repo, order.ID)
	}
	if order.Status == domain.OrderCancelled && view.RefundOwed == 0 && order.RefundDueAt != nil {
		return s.afterRefund(ctx, repo, view)
	}
	return nil
}

func (s *Service) overdueAfterRejectedRefund(ctx context.Context, repo Repository, view OrderView) error {
	order := view.Order
	if order.RefundDueAt == nil || order.RefundOverdue != nil || view.RefundOwed <= 0 {
		return nil
	}
	if s.Clock.Now().Before(*order.RefundDueAt) {
		return nil
	}
	return s.markOverdue(ctx, repo, view)
}
