package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

const amountKey = "amount"

type DisputeOpener interface {
	Open(ctx context.Context, request DisputeRequest) (uuid.UUID, error)
}

type DisputeRequest struct {
	SubjectID       uuid.UUID
	SubjectNumber   string
	PartnershipID   uuid.UUID
	ClaimantSide    string
	Reason          string
	Note            string
	Amount          int64
	EvidenceFileIDs []uuid.UUID
	OpenedBy        uuid.UUID
}

type ValueDisputeInput struct {
	Reason          string
	Note            string
	Amount          int64
	EvidenceFileIDs []uuid.UUID
}

func (s *Service) DisputeValue(ctx context.Context, actor Actor, settlementID uuid.UUID, input ValueDisputeInput) (uuid.UUID, error) {
	var disputeID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.lockForActor(ctx, repo, actor, settlementID)
		if err != nil {
			return err
		}
		if err := s.ensureDisputable(ctx, repo, open, input); err != nil {
			return err
		}
		disputeID, err = s.Disputes.Open(ctx, DisputeRequest{
			SubjectID: settlementID, SubjectNumber: open.settlement.Number, PartnershipID: open.settlement.PartnershipID,
			ClaimantSide: open.side(), Reason: input.Reason, Note: input.Note, Amount: input.Amount,
			EvidenceFileIDs: input.EvidenceFileIDs, OpenedBy: actor.UserID,
		})
		if err != nil || open.side() != sideStore {
			return err
		}
		now := s.Clock.Now()
		open.settlement.Status, open.settlement.DisputedSince = domain.StatusDisputed, &now
		return repo.UpdateState(ctx, open.settlement, now)
	})
	return disputeID, err
}

func (s *Service) ensureDisputable(ctx context.Context, repo Repository, open openSettlement, input ValueDisputeInput) error {
	if fields := domain.ValidateValueDispute(open.side() == sideStore, input.Reason, input.Note); len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	if input.Amount < 1 || (open.side() == sideStore && input.Amount > open.settlement.Bill.AmountDue) {
		return kernel.Invalid(amountKey, "AMOUNT_RANGE")
	}
	if open.settlement.Status != domain.StatusIssued {
		return domain.ErrNotDisputable
	}
	isPaid, err := repo.HasConfirmedPayment(ctx, open.settlement.ID)
	if err != nil {
		return err
	}
	if isPaid {
		return domain.ErrNotDisputable
	}
	return nil
}

type ValueOutcome struct {
	DisputeID    uuid.UUID
	SettlementID uuid.UUID
	ClaimantSide string
	Amount       int64
}

func (s *Service) ApplyValueCorrection(ctx context.Context, outcome ValueOutcome) (int64, error) {
	signed := outcome.Amount
	if outcome.ClaimantSide == sideStore {
		signed = -signed
	}
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnership, settlement, err := s.lockForSystem(ctx, repo, outcome.SettlementID)
		if err != nil {
			return err
		}
		now := s.Clock.Now()
		adjustmentID, err := repo.InsertValueAdjustment(ctx, ValueAdjustment{
			PartnershipID: partnership.ID, DisputeID: outcome.DisputeID, Consignor: signed, At: now,
		})
		if err != nil {
			return err
		}
		if outcome.ClaimantSide != sideStore {
			return s.supplement(ctx, repo, replacement{partnership: partnership, settlement: settlement, extra: []uuid.UUID{adjustmentID}})
		}
		settlement.ExtendedDays += disputedDays(settlement.DisputedSince, now)
		return s.replace(ctx, repo, replacement{partnership: partnership, settlement: settlement, extra: []uuid.UUID{adjustmentID}})
	})
	return signed, err
}

func (s *Service) supplement(ctx context.Context, repo Repository, r replacement) error {
	allocations, err := repo.LockFreeAllocations(ctx, r.extra)
	if err != nil {
		return err
	}
	_, err = s.issueBatch(ctx, repo, r.partnership, batch{
		kind: domain.KindSupplementary, parentID: &r.settlement.ID, period: r.settlement.Period, allocations: allocations,
	})
	return err
}

func (s *Service) ReleaseValueDispute(ctx context.Context, settlementID uuid.UUID, claimantSide string) error {
	if claimantSide != sideStore {
		return nil
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		_, settlement, err := s.lockForSystem(ctx, repo, settlementID)
		if err != nil || settlement.Status != domain.StatusDisputed {
			return err
		}
		now := s.Clock.Now()
		settlement.ExtendedDays += disputedDays(settlement.DisputedSince, now)
		settlement.Status, settlement.DisputedSince = domain.StatusIssued, nil
		return repo.UpdateState(ctx, settlement, now)
	})
}

type ValueSubject struct {
	Number    string
	AmountDue int64
	At        time.Time
}

func (s *Service) DescribeValue(ctx context.Context, settlementID uuid.UUID) (ValueSubject, error) {
	repo := s.Store.Reader()
	settlement, err := repo.LockSettlement(ctx, settlementID)
	if err != nil {
		return ValueSubject{}, err
	}
	return ValueSubject{Number: settlement.Number, AmountDue: settlement.Bill.AmountDue, At: settlement.IssuedAt}, nil
}

func AssessValue(proposal map[string]int64) (bool, error) {
	if amount, found := proposal[amountKey]; !found || amount < 1 || len(proposal) != 1 {
		return false, kernel.Invalid("proposal", "PROPOSAL_INVALID")
	}
	return false, nil
}
