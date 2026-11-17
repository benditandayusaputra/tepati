package usecase

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

const (
	creditCorrection = "NEGATIVE_CORRECTION"
	hoursPerDay      = 24
)

func (s *Service) FollowUp(ctx context.Context, partnershipID uuid.UUID, allocationIDs []uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnership, err := repo.LockPartnership(ctx, partnershipID)
		if err != nil {
			return err
		}
		allocations, err := repo.LockFreeAllocations(ctx, allocationIDs)
		if err != nil || len(allocations) == 0 {
			return err
		}
		parentID, err := repo.SettlementCovering(ctx, partnershipID, allocations[0].OccurredAt)
		if err != nil {
			return err
		}
		if parentID == nil && partnership.Schedule != domain.ScheduleOnCount {
			return nil
		}
		_, err = s.issueBatch(ctx, repo, partnership, batch{
			kind: domain.KindSupplementary, parentID: parentID, allocations: allocations,
			period: domain.Period{Start: allocations[0].OccurredAt, End: allocations[len(allocations)-1].OccurredAt.Add(time.Microsecond)},
		})
		return err
	})
}

func (s *Service) Rebuild(ctx context.Context, settlementID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnership, settlement, err := s.lockForSystem(ctx, repo, settlementID)
		if err != nil {
			return err
		}
		if !isOpen(settlement.Status) {
			return nil
		}
		return s.replace(ctx, repo, replacement{partnership: partnership, settlement: settlement, extra: []uuid.UUID{}})
	})
}

func isOpen(status string) bool {
	return status == domain.StatusIssued || status == domain.StatusPartiallyPaid || status == domain.StatusDisputed
}

func (s *Service) lockForSystem(ctx context.Context, repo Repository, settlementID uuid.UUID) (Partnership, SettlementRecord, error) {
	partnershipID, err := repo.SettlementPartnership(ctx, settlementID)
	if err != nil {
		return Partnership{}, SettlementRecord{}, err
	}
	partnership, err := repo.LockPartnership(ctx, partnershipID)
	if err != nil {
		return Partnership{}, SettlementRecord{}, err
	}
	settlement, err := repo.LockSettlement(ctx, settlementID)
	return partnership, settlement, err
}

type replacement struct {
	partnership Partnership
	settlement  SettlementRecord
	extra       []uuid.UUID
}

func (s *Service) replace(ctx context.Context, repo Repository, r replacement) error {
	if err := repo.UnlinkHeld(ctx, r.settlement.ID); err != nil {
		return err
	}
	allocations, err := repo.LinkedAllocations(ctx, r.settlement.ID)
	if err != nil {
		return err
	}
	extra, err := repo.LockFreeAllocations(ctx, r.extra)
	if err != nil {
		return err
	}
	now := s.Clock.Now()
	if err := s.returnCredit(ctx, repo, r.settlement, now); err != nil {
		return err
	}
	old := r.settlement
	old.Status, old.DisputedSince = domain.StatusVoid, nil
	allocations = append(allocations, extra...)
	if len(allocations) == 0 {
		return repo.UpdateState(ctx, old, now)
	}
	old.Status = domain.StatusReplaced
	if err := repo.UpdateState(ctx, old, now); err != nil {
		return err
	}
	due := old.DueDate.AddDate(0, 0, old.ExtendedDays)
	next, err := s.issueBatch(ctx, repo, r.partnership, batch{
		kind: domain.KindReplacement, parentID: &old.ID, period: old.Period, dueDate: &due, allocations: allocations,
	})
	if err != nil {
		return err
	}
	return repo.MovePendingPayments(ctx, old.ID, next.ID)
}

func (s *Service) returnCredit(ctx context.Context, repo Repository, settlement SettlementRecord, at time.Time) error {
	if settlement.Bill.CreditApplied <= 0 {
		return nil
	}
	return repo.AddCredit(ctx, Credit{
		PartnershipID: settlement.PartnershipID, Kind: creditCorrection, Amount: settlement.Bill.CreditApplied, SourceID: settlement.ID, At: at,
	})
}

func disputedDays(since *time.Time, now time.Time) int {
	if since == nil {
		return 0
	}
	return int(math.Ceil(now.Sub(*since).Hours() / hoursPerDay))
}
