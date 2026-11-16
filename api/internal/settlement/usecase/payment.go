package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

const (
	sideStore      = "STORE"
	sideConsignor  = "CONSIGNOR"
	confirmManual  = "MANUAL"
	confirmAuto    = "AUTO"
	confirmSelf    = "SELF_RECORDED"
	dateLayout     = "2006-01-02"
	coolingAckCode = "COOLING_ACK_REQUIRED"
)

type PaymentInput struct {
	Amount         int64
	Method         string
	PaidOn         time.Time
	ProofFileID    *uuid.UUID
	IsCoolingAcked bool
	IdempotencyKey string
}

type openSettlement struct {
	own        Organization
	settlement SettlementRecord
}

func (o openSettlement) side() string {
	if o.own.ID == o.settlement.StoreID {
		return sideStore
	}
	return sideConsignor
}

func (s *Service) lockForActor(ctx context.Context, repo Repository, actor Actor, settlementID uuid.UUID) (openSettlement, error) {
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return openSettlement{}, err
	}
	visible, err := repo.Settlement(ctx, settlementID, own.ID)
	if err != nil {
		return openSettlement{}, err
	}
	if _, err := repo.LockPartnership(ctx, visible.PartnershipID); err != nil {
		return openSettlement{}, err
	}
	locked, err := repo.LockSettlement(ctx, settlementID)
	if err != nil {
		return openSettlement{}, err
	}
	visible.Status, visible.PaidTotal, visible.PaidAt = locked.Status, locked.PaidTotal, locked.PaidAt
	return openSettlement{own: own, settlement: visible}, nil
}

func (s *Service) RecordPayment(ctx context.Context, actor Actor, settlementID uuid.UUID, input PaymentInput) (uuid.UUID, error) {
	var paymentID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockForActor(ctx, repo, actor, settlementID)
		if err != nil {
			return err
		}
		if open.side() != sideStore {
			return kernel.ErrForbidden
		}
		if existing, err := repo.PaymentByIdempotency(ctx, settlementID, input.IdempotencyKey); err != nil || existing != nil {
			if existing != nil {
				paymentID = *existing
			}
			return err
		}
		payment, err := s.storePayment(ctx, repo, open, actor, input)
		paymentID = payment.ID
		return err
	})
	return paymentID, err
}

func (s *Service) storePayment(ctx context.Context, repo Repository, open openSettlement, actor Actor, input PaymentInput) (PaymentRecord, error) {
	if err := s.checkMethod(ctx, repo, open.settlement, input); err != nil {
		return PaymentRecord{}, err
	}
	if err := s.checkProof(ctx, repo, actor, input.ProofFileID); err != nil {
		return PaymentRecord{}, err
	}
	pending, err := pendingTotal(ctx, repo, open.settlement.ID)
	if err != nil {
		return PaymentRecord{}, err
	}
	check := domain.Payment{Remaining: open.settlement.Remaining() - pending, Amount: input.Amount, Method: input.Method, HasProof: input.ProofFileID != nil, NeedProof: true}
	if err := ensurePayable(open.settlement, check); err != nil {
		return PaymentRecord{}, err
	}
	now := s.Clock.Now()
	payment := s.newPayment(open.settlement, actor, input)
	payment.Status, payment.RecorderSide = domain.PaymentPending, sideStore
	if err := repo.InsertPayment(ctx, payment); err != nil {
		return PaymentRecord{}, err
	}
	if err := repo.SchedulePaymentDeemed(ctx, payment.ID, now.Add(domain.PaymentReviewSpan)); err != nil {
		return PaymentRecord{}, err
	}
	title := open.own.Name + " mencatat pembayaran " + kernel.FormatRupiah(payment.Amount) + " untuk " + open.settlement.Number
	return payment, repo.Notify(ctx, open.settlement.ConsignorID, s.notice(open.settlement, "PAYMENT_RECORDED", title))
}

func ensurePayable(settlement SettlementRecord, check domain.Payment) error {
	if !domain.IsPayable(settlement.Status) {
		return domain.ErrNotPayable
	}
	_, err := domain.CheckPayment(check)
	return err
}

func (s *Service) checkMethod(ctx context.Context, repo Repository, settlement SettlementRecord, input PaymentInput) error {
	if input.Method == domain.MethodCash {
		return nil
	}
	methods, err := repo.PaymentMethods(ctx, settlement.ConsignorID)
	if err != nil {
		return err
	}
	for _, method := range methods {
		if method.Method != input.Method {
			continue
		}
		if method.CoolingUntil != nil && s.Clock.Now().Before(*method.CoolingUntil) && !input.IsCoolingAcked {
			return kernel.Rule(coolingAckCode)
		}
		return nil
	}
	return kernel.Invalid("method", "PAYMENT_METHOD_UNKNOWN")
}

func (s *Service) checkProof(ctx context.Context, repo Repository, actor Actor, proofID *uuid.UUID) error {
	if proofID == nil {
		return nil
	}
	isProof, err := repo.IsPaymentProof(ctx, *proofID, actor.UserID)
	if err != nil {
		return err
	}
	if !isProof {
		return kernel.Invalid("proof_file_id", "FILE_PURPOSE")
	}
	return nil
}

func pendingTotal(ctx context.Context, repo Repository, settlementID uuid.UUID) (int64, error) {
	payments, err := repo.Payments(ctx, settlementID)
	if err != nil {
		return 0, err
	}
	total := int64(0)
	for _, payment := range payments {
		if payment.Status == domain.PaymentPending {
			total += payment.Amount
		}
	}
	return total, nil
}

func (s *Service) newPayment(settlement SettlementRecord, actor Actor, input PaymentInput) PaymentRecord {
	paidOn := input.PaidOn
	if paidOn.IsZero() {
		paidOn = domain.DueDate(s.Clock.Now(), settlement.StoreZone, 0)
	}
	return PaymentRecord{
		ID: s.IDs.NewID(), SettlementID: settlement.ID, PartnershipID: settlement.PartnershipID, Amount: input.Amount, Method: input.Method,
		PaidOn: paidOn, ProofFileID: input.ProofFileID, RecordedBy: actor.UserID, IdempotencyKey: input.IdempotencyKey, CreatedAt: s.Clock.Now(),
	}
}

func (s *Service) ReceiveCash(ctx context.Context, actor Actor, settlementID uuid.UUID, input PaymentInput) (uuid.UUID, error) {
	input.Method = domain.MethodCash
	var paymentID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockForActor(ctx, repo, actor, settlementID)
		if err != nil {
			return err
		}
		if open.side() != sideConsignor {
			return kernel.ErrForbidden
		}
		check := domain.Payment{Remaining: open.settlement.Remaining(), Amount: input.Amount, Method: domain.MethodCash}
		if err := ensurePayable(open.settlement, check); err != nil {
			return err
		}
		payment := s.newPayment(open.settlement, actor, input)
		now := s.Clock.Now()
		payment.Status, payment.RecorderSide, payment.ConfirmMethod = domain.PaymentConfirmed, sideConsignor, confirmSelf
		payment.ReviewedBy, payment.ReviewedAt = &actor.UserID, &now
		if err := repo.InsertPayment(ctx, payment); err != nil {
			return err
		}
		paymentID = payment.ID
		return s.applyPayment(ctx, repo, open.settlement, payment)
	})
	return paymentID, err
}

func (s *Service) applyPayment(ctx context.Context, repo Repository, settlement SettlementRecord, payment PaymentRecord) error {
	now := s.Clock.Now()
	remaining := settlement.Remaining()
	settlement.PaidTotal += min(payment.Amount, remaining)
	if overpaid := payment.Amount - remaining; overpaid > 0 {
		if err := repo.AddCredit(ctx, Credit{PartnershipID: settlement.PartnershipID, Kind: creditOverpaid, Amount: overpaid, SourceID: payment.ID, At: now}); err != nil {
			return err
		}
	}
	settlement.Status = domain.StatusFor(settlement.PaidTotal, settlement.Bill.AmountDue)
	return repo.UpdatePaid(ctx, settlement, now)
}

func (s *Service) notice(settlement SettlementRecord, kind, title string) Notice {
	return Notice{Type: kind, Title: title, Link: settlementLink + settlement.ID.String(), At: s.Clock.Now()}
}
