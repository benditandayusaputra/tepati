package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const failedLink = "/app/antar/gagal/"

type FailedInput struct {
	PartnershipID uuid.UUID
	PlanID        *uuid.UUID
	Reason        string
	PhotoFileID   uuid.UUID
	Location      *kernel.Point
}

func (s *Service) RecordFailed(ctx context.Context, actor Actor, input FailedInput) (uuid.UUID, error) {
	var failedID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnership, err := s.partnershipAs(ctx, repo, actor, input.PartnershipID, SideConsignor)
		if err != nil {
			return err
		}
		if err := s.ensureFailedAllowed(ctx, repo, actor, failedCheck{partnership: partnership, input: input}); err != nil {
			return err
		}
		fee, err := s.feeOf(ctx, repo, partnership, input.Reason)
		if err != nil {
			return err
		}
		record, err := s.insertFailed(ctx, repo, failedDraft{actor: actor, partnership: partnership, input: input, fee: fee})
		failedID = record.ID
		if err != nil {
			return err
		}
		return s.failPlan(ctx, repo, input.PlanID, record)
	})
	return failedID, err
}

type failedCheck struct {
	partnership Partnership
	input       FailedInput
}

func (s *Service) ensureFailedAllowed(ctx context.Context, repo Repository, actor Actor, check failedCheck) error {
	if check.input.Reason != domain.ReasonStoreClosed && check.input.Reason != domain.ReasonRefused {
		return kernel.Invalid("reason", "OPTION_UNKNOWN")
	}
	isCamera, err := repo.IsCameraEvidence(ctx, check.input.PhotoFileID, actor.UserID)
	if err != nil {
		return err
	}
	if !isCamera {
		return kernel.Rule("CAMERA_REQUIRED")
	}
	now := s.Clock.Now()
	day, err := s.dayOf(ctx, check.partnership, now)
	if err != nil {
		return err
	}
	if err := domain.ValidateDay(domain.Window{Start: now, End: now.Add(time.Minute)}, domain.Day{Receiving: day.Receiving}); err != nil {
		return err
	}
	if check.input.Reason == domain.ReasonRefused && check.input.PlanID == nil {
		return kernel.Invalid("plan_id", "REQUIRED")
	}
	return nil
}

func (s *Service) feeOf(ctx context.Context, repo Repository, partnership Partnership, reason string) (int64, error) {
	now := s.Clock.Now()
	closure, err := repo.ClosureAt(ctx, partnership, now)
	if err != nil {
		return 0, err
	}
	since, err := repo.InTransitSince(ctx, partnership.ID)
	if err != nil {
		return 0, err
	}
	isChargeable, err := domain.FeeApplies(domain.FeeInput{Reason: reason, Closure: closure, InTransitSince: since})
	if err != nil {
		return 0, err
	}
	charged, err := repo.ChargedInMonth(ctx, partnership.ID, domain.MonthOf(now, partnership.Zone))
	if err != nil {
		return 0, err
	}
	return domain.FeeFor(isChargeable, charged, partnership.FailedFee), nil
}

type failedDraft struct {
	actor       Actor
	partnership Partnership
	input       FailedInput
	fee         int64
}

func (s *Service) insertFailed(ctx context.Context, repo Repository, draft failedDraft) (FailedRecord, error) {
	now := s.Clock.Now()
	record := FailedRecord{
		ID: s.IDs.NewID(), PlanID: draft.input.PlanID, PartnershipID: draft.partnership.ID, Reason: draft.input.Reason,
		PhotoFileID: draft.input.PhotoFileID, Status: domain.FailedRecorded, Fee: draft.fee, RecordedBy: draft.actor.UserID, RecordedAt: now,
		DistanceBucket: kernel.DistanceBucket(draft.input.Location, draft.partnership.StoreLocation),
	}
	sealID, err := repo.Seal(ctx, SealEntry{
		PartnershipID: draft.partnership.ID, EventType: "FAILED_DELIVERY_RECORDED", EntityType: "failed_delivery", EntityID: record.ID,
		EntityNumber: record.ID.String(), ActorUserID: &draft.actor.UserID, At: now,
		Content: map[string]any{"reason": record.Reason, "fee": record.Fee, "distance": record.DistanceBucket, "at": now.UTC().Format(time.RFC3339)},
	})
	if err != nil {
		return record, err
	}
	record.SealID = sealID
	if err := repo.InsertFailed(ctx, record); err != nil {
		return record, err
	}
	if err := repo.ScheduleDeadline(ctx, Deadline{Kind: DeadlineFailedCharge, SubjectType: SubjectFailed, SubjectID: record.ID, DueAt: now.Add(domain.RejectWindow)}); err != nil {
		return record, err
	}
	return record, repo.Notify(ctx, draft.partnership.StoreID, Notice{
		Type: "FAILED_DELIVERY", Title: draft.partnership.ConsignorName + " mencatat antar gagal karena toko", IsUrgent: true,
		Link: failedLink + record.ID.String(), At: now,
	})
}

func (s *Service) failPlan(ctx context.Context, repo Repository, planID *uuid.UUID, record FailedRecord) error {
	if planID == nil {
		return nil
	}
	plan, err := repo.LockPlan(ctx, *planID)
	if err != nil {
		return err
	}
	if plan.PartnershipID != record.PartnershipID {
		return kernel.ErrNotFound
	}
	if err := s.transition(&plan, domain.ActionFail); err != nil {
		return err
	}
	return repo.UpdatePlan(ctx, plan, s.Clock.Now())
}

func (s *Service) ChargeAfterWindow(ctx context.Context, failedID uuid.UUID) error {
	return s.settleFailed(ctx, failedID, func(record FailedRecord) bool {
		return record.Status == domain.FailedRecorded && !s.Clock.Now().Before(record.RecordedAt.Add(domain.RejectWindow))
	})
}

func (s *Service) settleFailed(ctx context.Context, failedID uuid.UUID, isDue func(FailedRecord) bool) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		record, err := s.lockFailed(ctx, repo, failedID)
		if err != nil || !isDue(record) {
			return err
		}
		return s.charge(ctx, repo, record)
	})
}

func (s *Service) charge(ctx context.Context, repo Repository, record FailedRecord) error {
	if err := repo.UpdateFailedStatus(ctx, record.ID, domain.FailedCharged); err != nil {
		return err
	}
	if record.Fee == 0 {
		return nil
	}
	if err := s.journal().FailedCharged(ctx, record.ID); err != nil {
		return err
	}
	now := s.Clock.Now()
	if err := repo.InsertCharge(ctx, Charge{ID: s.IDs.NewID(), PartnershipID: record.PartnershipID, SourceID: record.ID, Amount: record.Fee, At: now}); err != nil {
		return err
	}
	return repo.ScheduleDeadline(ctx, Deadline{
		Kind: DeadlineChargeFallback, SubjectType: SubjectCharges, SubjectID: record.PartnershipID, DueAt: now.Add(domain.ChargeFallbackDelay),
	})
}

func (s *Service) lockFailed(ctx context.Context, repo Repository, failedID uuid.UUID) (FailedRecord, error) {
	partnershipID, err := repo.FailedPartnership(ctx, failedID)
	if err != nil {
		return FailedRecord{}, err
	}
	if _, err := repo.LockPartnership(ctx, partnershipID); err != nil {
		return FailedRecord{}, err
	}
	return repo.LockFailed(ctx, failedID)
}

type ObjectionInput struct {
	Reason          string
	Note            string
	EvidenceFileIDs []uuid.UUID
}

var objectionReasons = map[string]bool{"WAS_OPEN": true, "NOTICE_GIVEN": true, "FORCE_MAJEURE": true, "OTHER": true}

func (s *Service) Object(ctx context.Context, actor Actor, failedID uuid.UUID, input ObjectionInput) (uuid.UUID, error) {
	if !objectionReasons[input.Reason] {
		return uuid.Nil, kernel.Invalid("reason", "OPTION_UNKNOWN")
	}
	var disputeID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		var err error
		disputeID, err = s.object(ctx, repo, actor, objection{failedID: failedID, input: input})
		return err
	})
	return disputeID, err
}

type objection struct {
	failedID uuid.UUID
	input    ObjectionInput
}

func (s *Service) object(ctx context.Context, repo Repository, actor Actor, o objection) (uuid.UUID, error) {
	partnershipID, err := repo.FailedPartnership(ctx, o.failedID)
	if err != nil {
		return uuid.Nil, err
	}
	if _, err := s.partnershipAs(ctx, repo, actor, partnershipID, SideStore); err != nil {
		return uuid.Nil, err
	}
	record, err := repo.LockFailed(ctx, o.failedID)
	if err != nil {
		return uuid.Nil, err
	}
	if record.Status != domain.FailedRecorded || !s.Clock.Now().Before(record.RecordedAt.Add(domain.RejectWindow)) {
		return uuid.Nil, kernel.Rule("ALREADY_DECIDED")
	}
	disputeID, err := s.Disputes.Open(ctx, DisputeRequest{
		SubjectID: record.ID, SubjectNumber: "antar gagal", PartnershipID: partnershipID, Reason: o.input.Reason, Note: o.input.Note,
		EvidenceFileIDs: o.input.EvidenceFileIDs, OpenedBy: actor.UserID,
	})
	if err != nil {
		return uuid.Nil, err
	}
	if err := repo.CancelDeadlines(ctx, SubjectFailed, record.ID, s.Clock.Now()); err != nil {
		return uuid.Nil, err
	}
	return disputeID, repo.UpdateFailedStatus(ctx, record.ID, domain.FailedDisputed)
}

func (s *Service) WaiveFailed(ctx context.Context, failedID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		if _, err := s.lockFailed(ctx, repo, failedID); err != nil {
			return err
		}
		return repo.UpdateFailedStatus(ctx, failedID, domain.FailedWaived)
	})
}

func (s *Service) ChargeAfterDispute(ctx context.Context, failedID uuid.UUID) error {
	return s.settleFailed(ctx, failedID, func(record FailedRecord) bool { return record.Status == domain.FailedDisputed })
}
