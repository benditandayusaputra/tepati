package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

type openPayment struct {
	openSettlement
	payment PaymentRecord
}

func (s *Service) lockPayment(ctx context.Context, repo Repository, actor Actor, paymentID uuid.UUID) (openPayment, error) {
	settlementID, err := repo.PaymentSettlement(ctx, paymentID)
	if err != nil {
		return openPayment{}, err
	}
	open, err := s.lockForActor(ctx, repo, actor, settlementID)
	if err != nil {
		return openPayment{}, err
	}
	payment, err := repo.LockPayment(ctx, paymentID)
	if err != nil {
		return openPayment{}, err
	}
	if open.side() != sideConsignor {
		return openPayment{}, kernel.ErrForbidden
	}
	if payment.Status != domain.PaymentPending {
		return openPayment{}, domain.ErrAlreadyDecided
	}
	return openPayment{openSettlement: open, payment: payment}, nil
}

func (s *Service) ConfirmPayment(ctx context.Context, actor Actor, paymentID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockPayment(ctx, repo, actor, paymentID)
		if err != nil {
			return err
		}
		return s.confirmPayment(ctx, repo, open, confirmManual, &actor.UserID)
	})
}

func (s *Service) confirmPayment(ctx context.Context, repo Repository, open openPayment, method string, reviewer *uuid.UUID) error {
	now := s.Clock.Now()
	payment := open.payment
	payment.Status, payment.ConfirmMethod, payment.ReviewedBy, payment.ReviewedAt = domain.PaymentConfirmed, method, reviewer, &now
	if err := repo.ReviewPayment(ctx, payment); err != nil {
		return err
	}
	if err := repo.CancelPaymentDeemed(ctx, payment.ID, now); err != nil {
		return err
	}
	if err := s.applyPayment(ctx, repo, open.settlement, payment); err != nil {
		return err
	}
	if err := s.journal().PaymentConfirmed(ctx, payment.ID); err != nil {
		return err
	}
	title := "Pembayaran " + kernel.FormatRupiah(payment.Amount) + " untuk " + open.settlement.Number + " diterima"
	if method == confirmAuto {
		title = "Pembayaran " + kernel.FormatRupiah(payment.Amount) + " untuk " + open.settlement.Number + " dianggap diterima"
		if err := repo.Notify(ctx, open.settlement.ConsignorID, s.notice(open.settlement, "PAYMENT_DEEMED", title)); err != nil {
			return err
		}
	}
	return repo.Notify(ctx, open.settlement.StoreID, s.notice(open.settlement, "PAYMENT_CONFIRMED", title))
}

func (s *Service) RejectPayment(ctx context.Context, actor Actor, paymentID uuid.UUID, reason, note string) error {
	if fields := domain.ValidateRejection(reason, note); len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockPayment(ctx, repo, actor, paymentID)
		if err != nil {
			return err
		}
		now := s.Clock.Now()
		payment := open.payment
		payment.Status, payment.RejectReason, payment.RejectNote = domain.PaymentRejected, reason, note
		payment.ReviewedBy, payment.ReviewedAt = &actor.UserID, &now
		if err := repo.ReviewPayment(ctx, payment); err != nil {
			return err
		}
		if err := repo.CancelPaymentDeemed(ctx, payment.ID, now); err != nil {
			return err
		}
		title := open.own.Name + " menolak pembayaran untuk " + open.settlement.Number
		return repo.Notify(ctx, open.settlement.StoreID, s.notice(open.settlement, "PAYMENT_REJECTED", title))
	})
}

func (s *Service) WriteOff(ctx context.Context, actor Actor, settlementID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockForActor(ctx, repo, actor, settlementID)
		if err != nil {
			return err
		}
		if open.side() != sideConsignor {
			return kernel.ErrForbidden
		}
		remaining := open.settlement.Remaining()
		if !domain.IsPayable(open.settlement.Status) || !domain.CanWriteOff(remaining) {
			return domain.ErrWriteOffTooLarge
		}
		if err := repo.WriteOff(ctx, WriteOffRecord{SettlementID: settlementID, Amount: remaining, ByUser: actor.UserID, At: s.Clock.Now()}); err != nil {
			return err
		}
		settlement := open.settlement
		settlement.PaidTotal += remaining
		settlement.Status = domain.StatusFor(settlement.PaidTotal, settlement.Bill.AmountDue)
		return repo.UpdatePaid(ctx, settlement, s.Clock.Now())
	})
}

func (s *Service) DeemPayment(ctx context.Context, paymentID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		settlementID, err := repo.PaymentSettlement(ctx, paymentID)
		if err != nil {
			return err
		}
		partnershipID, err := repo.SettlementPartnership(ctx, settlementID)
		if err != nil {
			return err
		}
		partnership, err := repo.LockPartnership(ctx, partnershipID)
		if err != nil {
			return err
		}
		settlement, err := repo.LockSettlement(ctx, settlementID)
		if err != nil {
			return err
		}
		payment, err := repo.LockPayment(ctx, paymentID)
		if err != nil {
			return err
		}
		if payment.Status != domain.PaymentPending || s.Clock.Now().Before(payment.CreatedAt.Add(domain.PaymentReviewSpan)) {
			return nil
		}
		settlement.ConsignorID, settlement.StoreID, settlement.StoreZone = partnership.ConsignorID, partnership.StoreID, partnership.StoreZone
		open := openPayment{openSettlement: openSettlement{settlement: settlement}, payment: payment}
		return s.confirmPayment(ctx, repo, open, confirmAuto, nil)
	})
}
