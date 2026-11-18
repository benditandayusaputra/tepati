package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	KindPayment = "PAYMENT"
	KindRefund  = "REFUND"
	methodCash  = "CASH"
)

var knownMethods = map[string]bool{methodCash: true, "BANK_TRANSFER": true, "QRIS": true}

func (s *Service) viewOf(ctx context.Context, repo Repository, order Order) (OrderView, error) {
	payments, err := repo.Payments(ctx, order.ID)
	if err != nil {
		return OrderView{}, err
	}
	view := OrderView{Order: order, Payments: payments}
	for _, payment := range payments {
		view.addPayment(payment)
	}
	view.Obligation, view.RefundOwed = obligationsOf(view)
	view.Review, err = repo.Review(ctx, order.ID)
	return view, err
}

func (v *OrderView) addPayment(payment Payment) {
	switch {
	case payment.Kind == KindPayment && payment.Status == domain.PaymentConfirmed:
		v.PaidNet += payment.Amount
	case payment.Kind == KindRefund && payment.Status == domain.PaymentConfirmed:
		v.PaidNet -= payment.Amount
	case payment.Status == domain.PaymentPending && payment.Kind == KindPayment:
		v.Pending += payment.Amount
	case payment.Status == domain.PaymentPending:
		v.Pending -= payment.Amount
	}
}

func obligationsOf(view OrderView) (int64, int64) {
	order := view.Order
	switch {
	case order.Status == domain.OrderAgreed:
		return max(order.Estimate.Upfront-view.PaidNet-view.Pending, 0), 0
	case order.Status == domain.OrderExpired || order.Status == domain.OrderCancelled:
		return 0, max(view.PaidNet+view.Pending, 0)
	case order.Status == domain.OrderDefaulted:
		return 0, max(view.PaidNet+view.Pending-order.DefaultFee-order.DefaultCompensation, 0)
	case order.Bill != nil && order.BillApproved != nil:
		balance := order.Bill.Total - view.PaidNet - view.Pending
		return max(balance, 0), max(-balance, 0)
	}
	return 0, 0
}

type PaymentInput struct {
	OrderID     uuid.UUID
	Method      string
	ProofFileID *uuid.UUID
}

func (s *Service) Pay(ctx context.Context, actor Actor, input PaymentInput) (uuid.UUID, error) {
	if err := validMethod(input); err != nil {
		return uuid.Nil, err
	}
	paymentID := s.IDs.NewID()
	return paymentID, s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, input.OrderID)
		if err != nil {
			return err
		}
		if view.Order.BuyerID != actor.UserID {
			return kernel.ErrNotFound
		}
		if view.Obligation <= 0 {
			return domain.ErrNotAllowed
		}
		payment := Payment{ID: paymentID, OrderID: input.OrderID, Kind: KindPayment, Amount: view.Obligation, Method: input.Method, ProofFileID: input.ProofFileID, Status: domain.PaymentPending, RecordedBy: actor.UserID, CreatedAt: s.Clock.Now()}
		if err := repo.InsertPayment(ctx, payment); err != nil {
			return err
		}
		return s.notifyJastiper(ctx, repo, view.Order, "JASTIP_PAYMENT_RECORDED", "Pembayaran "+kernel.FormatRupiah(payment.Amount)+" untuk "+view.Order.Number+" menunggu konfirmasi")
	})
}

func validMethod(input PaymentInput) error {
	if !knownMethods[input.Method] || (input.Method != methodCash && input.ProofFileID == nil) {
		return kernel.Invalid("proof_file_id", "PROOF_REQUIRED")
	}
	return nil
}

func (s *Service) lockedView(ctx context.Context, repo Repository, orderID uuid.UUID) (OrderView, error) {
	order, err := repo.LockOrder(ctx, orderID)
	if err != nil {
		return OrderView{}, err
	}
	return s.viewOf(ctx, repo, order)
}

func (s *Service) ConfirmPayment(ctx context.Context, actor Actor, paymentID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		payment, view, err := s.paymentScope(ctx, repo, paymentID)
		if err != nil {
			return err
		}
		if _, err := s.ownSessionRead(ctx, repo, actor, view.Order.Session); err != nil || payment.Kind != KindPayment {
			return firstError(err, kernel.ErrNotFound)
		}
		if err := s.confirm(ctx, repo, payment); err != nil {
			return err
		}
		if view.Order.Status == domain.OrderAgreed && view.PaidNet+payment.Amount >= view.Order.Estimate.Upfront {
			if err := repo.SetOrderStatus(ctx, view.Order.ID, domain.OrderActive, s.Clock.Now()); err != nil {
				return err
			}
		}
		return s.notifyBuyer(ctx, repo, view.Order, "JASTIP_PAYMENT_CONFIRMED", "Pembayaran untuk "+view.Order.Number+" diterima jastiper")
	})
}

func (s *Service) paymentScope(ctx context.Context, repo Repository, paymentID uuid.UUID) (Payment, OrderView, error) {
	payment, err := repo.LockPayment(ctx, paymentID)
	if err != nil {
		return Payment{}, OrderView{}, err
	}
	view, err := s.lockedView(ctx, repo, payment.OrderID)
	if err != nil {
		return Payment{}, OrderView{}, err
	}
	if payment.Status != domain.PaymentPending {
		return Payment{}, OrderView{}, domain.ErrNotAllowed
	}
	return payment, view, nil
}

func (s *Service) confirm(ctx context.Context, repo Repository, payment Payment) error {
	if err := repo.ReviewPayment(ctx, payment.ID, domain.PaymentConfirmed, s.Clock.Now()); err != nil {
		return err
	}
	return s.journal().JastipPaymentConfirmed(ctx, payment.ID)
}

func (s *Service) RecordRefund(ctx context.Context, actor Actor, input PaymentInput) (uuid.UUID, error) {
	if err := validMethod(input); err != nil {
		return uuid.Nil, err
	}
	refundID := s.IDs.NewID()
	return refundID, s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		view, err := s.lockedView(ctx, repo, input.OrderID)
		if err != nil {
			return err
		}
		if _, err := s.ownSessionRead(ctx, repo, actor, view.Order.Session); err != nil {
			return err
		}
		if view.RefundOwed <= 0 {
			return domain.ErrNotAllowed
		}
		refund := Payment{ID: refundID, OrderID: input.OrderID, Kind: KindRefund, Amount: view.RefundOwed, Method: input.Method, ProofFileID: input.ProofFileID, Status: domain.PaymentPending, RecordedBy: actor.UserID, CreatedAt: s.Clock.Now()}
		if err := repo.InsertPayment(ctx, refund); err != nil {
			return err
		}
		return s.notifyBuyer(ctx, repo, view.Order, "JASTIP_REFUND_RECORDED", "Pengembalian dana "+kernel.FormatRupiah(refund.Amount)+" untuk "+view.Order.Number+" menunggu konfirmasi Anda")
	})
}

func (s *Service) ConfirmRefund(ctx context.Context, actor Actor, refundID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		refund, view, err := s.paymentScope(ctx, repo, refundID)
		if err != nil {
			return err
		}
		if view.Order.BuyerID != actor.UserID || refund.Kind != KindRefund {
			return kernel.ErrNotFound
		}
		if err := s.confirm(ctx, repo, refund); err != nil {
			return err
		}
		return s.afterRefund(ctx, repo, view)
	})
}

func (s *Service) afterRefund(ctx context.Context, repo Repository, view OrderView) error {
	now := s.Clock.Now()
	if view.RefundOwed > 0 {
		return nil
	}
	status := view.Order.Status
	if view.Order.ReceivedAt != nil {
		status = domain.OrderCompleted
	}
	if err := repo.SettleRefund(ctx, view.Order.ID, status, now); err != nil {
		return err
	}
	if err := s.unfreezeIfClear(ctx, repo, view.Order.Session.JastiperID); err != nil {
		return err
	}
	return s.completeIfDone(ctx, repo, view.Order.Session.ID)
}

func (s *Service) unfreezeIfClear(ctx context.Context, repo Repository, jastiperID uuid.UUID) error {
	overdue, err := repo.OverdueRefunds(ctx, jastiperID)
	if err != nil || overdue > 0 {
		return err
	}
	return repo.Unfreeze(ctx, jastiperID, s.Clock.Now())
}

func (s *Service) notifyBuyer(ctx context.Context, repo Repository, order Order, kind, title string) error {
	return repo.Notify(ctx, Notice{UserID: &order.BuyerID, Type: kind, Title: title, Link: orderLink + order.ID.String(), CreatedAt: s.Clock.Now()})
}

func (s *Service) notifyJastiper(ctx context.Context, repo Repository, order Order, kind, title string) error {
	return repo.Notify(ctx, Notice{OrgID: &order.Session.JastiperID, Type: kind, Title: title, Link: orderLink + order.ID.String(), CreatedAt: s.Clock.Now()})
}

type noJournal struct{}

func (noJournal) JastipPaymentConfirmed(context.Context, uuid.UUID) error { return nil }
func (noJournal) JastipLineBought(context.Context, uuid.UUID) error       { return nil }
func (noJournal) JastipShippingPaid(context.Context, uuid.UUID) error     { return nil }
func (noJournal) JastipReceived(context.Context, uuid.UUID) error         { return nil }
func (noJournal) JastipDefaulted(context.Context, uuid.UUID) error        { return nil }
func (noJournal) JastipLateCancelled(context.Context, uuid.UUID) error    { return nil }

func (s *Service) journal() Journal {
	if s.Journal == nil {
		return noJournal{}
	}
	return s.Journal
}
