package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

const (
	settlementLink   = "/app/setoran/"
	creditApplied    = "APPLIED"
	creditOverpaid   = "OVERPAYMENT"
	periodicHour     = 0
	periodicMinute   = 10
	issueWindowStart = 0
)

var Zones = []string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"}

type Service struct {
	Store    Store
	Disputes DisputeOpener
	Journal  Journal
	Clock    Clock
	IDs      IDGenerator
}

func (s *Service) IssueOnCount(ctx context.Context, partnershipID uuid.UUID, at time.Time) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnership, err := repo.LockPartnership(ctx, partnershipID)
		if err != nil {
			return err
		}
		period := domain.Period{Start: time.Unix(issueWindowStart, 0).UTC(), End: at.Add(time.Microsecond)}
		return s.issue(ctx, repo, partnership, period)
	})
}

func (s *Service) issue(ctx context.Context, repo Repository, partnership Partnership, window domain.Period) error {
	allocations, err := repo.UnsettledAllocations(ctx, partnership.ID, window)
	if err != nil || len(allocations) == 0 {
		return err
	}
	_, err = s.issueBatch(ctx, repo, partnership, batch{
		kind: domain.KindRegular, period: periodOf(partnership.Schedule, window, allocations), allocations: allocations,
	})
	return err
}

type batch struct {
	kind        string
	parentID    *uuid.UUID
	period      domain.Period
	dueDate     *time.Time
	allocations []Allocation
}

func (s *Service) issueBatch(ctx context.Context, repo Repository, partnership Partnership, b batch) (SettlementRecord, error) {
	lines := make([]domain.Totals, 0, len(b.allocations))
	ids := make([]uuid.UUID, 0, len(b.allocations))
	for _, allocation := range b.allocations {
		lines, ids = append(lines, allocation.Totals), append(ids, allocation.ID)
	}
	credit, err := repo.CreditBalance(ctx, partnership.ID)
	if err != nil {
		return SettlementRecord{}, err
	}
	charges, err := repo.LockUnsettledCharges(ctx, partnership.ID)
	if err != nil {
		return SettlementRecord{}, err
	}
	settlement := s.newSettlement(partnership, domain.BillOf(domain.Sum(lines), totalOf(charges), credit), b.period)
	settlement.Kind, settlement.ParentID = b.kind, b.parentID
	if b.dueDate != nil {
		settlement.DueDate = *b.dueDate
	}
	if settlement.Number, err = repo.NextNumber(ctx, partnership, settlement.IssuedAt); err != nil {
		return SettlementRecord{}, err
	}
	if err := repo.InsertSettlement(ctx, settlement, ids); err != nil {
		return SettlementRecord{}, err
	}
	if err := repo.LinkCharges(ctx, settlement.ID, chargeIDs(charges)); err != nil {
		return SettlementRecord{}, err
	}
	if settlement.Bill.CreditApplied > 0 {
		err := repo.AddCredit(ctx, Credit{PartnershipID: partnership.ID, Kind: creditApplied, Amount: -settlement.Bill.CreditApplied, SourceID: settlement.ID, At: settlement.IssuedAt})
		if err != nil {
			return SettlementRecord{}, err
		}
	}
	return settlement, s.announce(ctx, repo, settlement)
}

func periodOf(schedule string, window domain.Period, allocations []Allocation) domain.Period {
	if schedule != domain.ScheduleOnCount {
		return window
	}
	return domain.Period{Start: allocations[0].OccurredAt, End: allocations[len(allocations)-1].OccurredAt.Add(time.Microsecond)}
}

func (s *Service) newSettlement(partnership Partnership, bill domain.Bill, period domain.Period) SettlementRecord {
	now := s.Clock.Now()
	status := domain.StatusIssued
	if bill.AmountDue == 0 {
		status = domain.StatusPaid
	}
	return SettlementRecord{
		ID: s.IDs.NewID(), PartnershipID: partnership.ID, ConsignorID: partnership.ConsignorID, StoreID: partnership.StoreID,
		ConsignorName: partnership.ConsignorName, StoreName: partnership.StoreName, StoreZone: partnership.StoreZone,
		Schedule: partnership.Schedule, Period: period, Status: status, Bill: bill, IssuedAt: now,
		DueDate: domain.DueDate(now, partnership.StoreZone, partnership.PaymentTermDays),
	}
}

func (s *Service) announce(ctx context.Context, repo Repository, settlement SettlementRecord) error {
	link := settlementLink + settlement.ID.String()
	notice := Notice{Type: "SETTLEMENT_ISSUED", Title: "Setoran " + settlement.Number + " terbit", Link: link, At: settlement.IssuedAt}
	if err := repo.Notify(ctx, settlement.ConsignorID, notice); err != nil {
		return err
	}
	return repo.Notify(ctx, settlement.StoreID, notice)
}

func (s *Service) IssuePeriodic(ctx context.Context, zoneName string) error {
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		return fmt.Errorf("load zone %s: %w", zoneName, err)
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		ids, err := repo.PeriodicPartnerships(ctx, zoneName)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := s.issuePeriod(ctx, repo, id); err != nil {
				return err
			}
		}
		return repo.SchedulePeriodic(ctx, zoneName, NextPeriodicRun(s.Clock.Now(), zone))
	})
}

func (s *Service) issuePeriod(ctx context.Context, repo Repository, partnershipID uuid.UUID) error {
	partnership, err := repo.LockPartnership(ctx, partnershipID)
	if err != nil {
		return err
	}
	period, isClosed := domain.ClosedPeriod(partnership.Schedule, s.Clock.Now(), partnership.StoreZone)
	if !isClosed {
		return nil
	}
	return s.issue(ctx, repo, partnership, period)
}

func NextPeriodicRun(now time.Time, zone *time.Location) time.Time {
	local := now.In(zone)
	next := time.Date(local.Year(), local.Month(), local.Day(), periodicHour, periodicMinute, 0, 0, zone)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func (s *Service) EnsurePeriodicRuns(ctx context.Context) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		for _, name := range Zones {
			zone, err := time.LoadLocation(name)
			if err != nil {
				return fmt.Errorf("load zone %s: %w", name, err)
			}
			if err := repo.SchedulePeriodic(ctx, name, NextPeriodicRun(s.Clock.Now(), zone)); err != nil {
				return err
			}
		}
		return nil
	})
}

func totalOf(charges []ChargeLine) int64 {
	var total int64
	for _, charge := range charges {
		total += charge.Amount
	}
	return total
}

func chargeIDs(charges []ChargeLine) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(charges))
	for _, charge := range charges {
		ids = append(ids, charge.ID)
	}
	return ids
}

func (s *Service) IssueChargeFallback(ctx context.Context, partnershipID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnership, err := repo.LockPartnership(ctx, partnershipID)
		if err != nil {
			return err
		}
		charges, err := repo.LockUnsettledCharges(ctx, partnershipID)
		if err != nil || len(charges) == 0 {
			return err
		}
		now := s.Clock.Now()
		_, err = s.issueBatch(ctx, repo, partnership, batch{
			kind: domain.KindSupplementary, period: domain.Period{Start: now, End: now.Add(time.Microsecond)}, allocations: []Allocation{},
		})
		return err
	})
}
