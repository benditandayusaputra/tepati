package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type StoreRecordInput struct {
	PartnershipID  uuid.UUID
	OccurredAt     *time.Time
	Lines          []LineInput
	PhotoFileIDs   []uuid.UUID
	IdempotencyKey string
}

func (s *Service) RecordByStore(ctx context.Context, actor Actor, input StoreRecordInput) (uuid.UUID, error) {
	var dropID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		scope, err := s.openPartnership(ctx, repo, actor, input.PartnershipID)
		if err != nil {
			return err
		}
		if scope.side() != domain.SideStore {
			return kernel.ErrForbidden
		}
		if existing, err := repo.DropByIdempotency(ctx, scope.own.ID, input.IdempotencyKey); err != nil || existing != nil {
			if existing != nil {
				dropID = *existing
			}
			return err
		}
		drop, err := s.storeRecord(ctx, repo, scope, actor, input)
		dropID = drop.ID
		return err
	})
	return dropID, err
}

func (s *Service) storeRecord(ctx context.Context, repo Repository, scope scope, actor Actor, input StoreRecordInput) (DropRecord, error) {
	if err := ensureAcceptsDrops(scope.partnership); err != nil {
		return DropRecord{}, err
	}
	now := s.Clock.Now()
	occurredAt, err := s.occurredAt(ctx, repo, scope.partnership, input.OccurredAt)
	if err != nil {
		return DropRecord{}, err
	}
	items, err := s.itemsFrom(ctx, repo, scope.partnership, input.Lines)
	if err != nil {
		return DropRecord{}, err
	}
	photos, err := ownEvidence(ctx, repo, actor, input.PhotoFileIDs)
	if err != nil {
		return DropRecord{}, err
	}
	if len(photos) == 0 {
		return DropRecord{}, kernel.Invalid("photo_file_ids", "PHOTO_REQUIRED")
	}
	drop := s.newDrop(scope, actor, input.IdempotencyKey)
	drop.Status, drop.OccurredAt = domain.StatusRecorded, occurredAt
	if drop.Number, err = repo.NextDropNumber(ctx, scope.partnership, now); err != nil {
		return DropRecord{}, err
	}
	receiveAll(items, occurredAt)
	if err := s.persist(ctx, repo, drop, items); err != nil {
		return DropRecord{}, err
	}
	if err := s.stockIn(ctx, repo, drop, items); err != nil {
		return DropRecord{}, err
	}
	if err := s.addEvidence(ctx, repo, drop, Evidence{Stage: "RECEIPT", At: now, ByUser: actor.UserID}, photos); err != nil {
		return DropRecord{}, err
	}
	if err := repo.ScheduleDeadline(ctx, DeadlineDeemed, drop.ID, now.Add(domain.ConfirmWindow)); err != nil {
		return DropRecord{}, err
	}
	return drop, repo.Notify(ctx, scope.partner(), s.notice(drop, "DROP_RECORDED", scope.own.Name+" mencatat Titipan Masuk "+drop.Number))
}

func receiveAll(items []ItemRecord, at time.Time) {
	for index := range items {
		received := items[index].QtyDeclared
		items[index].QtyReceived, items[index].Condition, items[index].StockedAt = &received, domain.ConditionGood, &at
	}
}

func (s *Service) occurredAt(ctx context.Context, repo Repository, partnership Partnership, requested *time.Time) (time.Time, error) {
	now := s.Clock.Now()
	if requested == nil {
		return now, nil
	}
	lastCount, err := repo.LastCountAt(ctx, partnership.ID)
	if err != nil {
		return time.Time{}, err
	}
	if fields := domain.ValidateOccurredAt(*requested, now, lastCount); len(fields) > 0 {
		return time.Time{}, kernel.ValidationError{Fields: fields}
	}
	return *requested, nil
}

func (s *Service) newDrop(scope scope, actor Actor, idempotencyKey string) DropRecord {
	now := s.Clock.Now()
	return DropRecord{
		ID: s.IDs.NewID(), PartnershipID: scope.partnership.ID, AgreementID: scope.partnership.AgreementID,
		StoreID: scope.partnership.StoreID, ConsignorID: scope.partnership.ConsignorID, StoreZone: scope.partnership.StoreZone,
		RecorderSide: scope.side(), RecorderOrgID: scope.own.ID, OccurredAt: now, ReceivedAt: now, RecordedBy: actor.UserID,
		IdempotencyKey: idempotencyKey,
	}
}

func (s *Service) persist(ctx context.Context, repo Repository, drop DropRecord, items []ItemRecord) error {
	if err := repo.InsertDrop(ctx, drop); err != nil {
		return err
	}
	for _, item := range items {
		item.DropID = drop.ID
		if err := repo.InsertItem(ctx, item); err != nil {
			return err
		}
	}
	lines := make([]any, 0, len(items))
	for _, item := range items {
		lines = append(lines, map[string]any{"product_id": item.ProductID.String(), "qty": item.QtyDeclared})
	}
	return s.record(ctx, repo, drop, Event{Kind: "CREATED", ByUser: &drop.RecordedBy, ByOrg: drop.RecorderOrgID, Payload: map[string]any{"lines": lines}})
}

type opened struct {
	scope
	drop DropRecord
}

func (s *Service) openDrop(ctx context.Context, repo Repository, actor Actor, dropID uuid.UUID) (opened, error) {
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return opened{}, err
	}
	visible, err := repo.Drop(ctx, dropID, own.ID)
	if err != nil {
		return opened{}, err
	}
	partnership, err := repo.LockPartnership(ctx, visible.PartnershipID, own.ID)
	if err != nil {
		return opened{}, err
	}
	drop, err := repo.LockDrop(ctx, dropID)
	if err != nil {
		return opened{}, err
	}
	drop.ConsignorID, drop.StoreZone = partnership.ConsignorID, partnership.StoreZone
	return opened{scope: scope{own: own, partnership: partnership}, drop: drop}, nil
}

func (s *Service) ConfirmByConsignor(ctx context.Context, actor Actor, dropID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.openDrop(ctx, repo, actor, dropID)
		if err != nil {
			return err
		}
		if open.drop.Status != domain.StatusRecorded || open.side() == open.drop.RecorderSide {
			return domain.ErrAlreadyDecided
		}
		return s.confirm(ctx, repo, open.drop, confirmation{method: domain.ConfirmManual, byUser: &actor.UserID, byOrg: open.own.ID})
	})
}

type confirmation struct {
	method string
	byUser *uuid.UUID
	byOrg  uuid.UUID
}

func (s *Service) confirm(ctx context.Context, repo Repository, drop DropRecord, by confirmation) error {
	now := s.Clock.Now()
	err := repo.UpdateStatus(ctx, StatusChange{DropID: drop.ID, Status: domain.StatusConfirmed, ConfirmedBy: by.byUser, ConfirmMethod: by.method, At: now})
	if err != nil {
		return err
	}
	if err := repo.CancelDeadlines(ctx, drop.ID, now); err != nil {
		return err
	}
	event := Event{Kind: "CONFIRMED", ByUser: by.byUser, ByOrg: by.byOrg, Payload: map[string]any{"method": by.method}}
	if err := s.record(ctx, repo, drop, event); err != nil {
		return err
	}
	return repo.Notify(ctx, drop.RecorderOrgID, s.notice(drop, "DROP_CONFIRMED", "Titipan "+drop.Number+" dikonfirmasi"))
}

type RejectInput struct {
	Rejection domain.Rejection
	Proposal  map[string]int
}

func (s *Service) RejectByConsignor(ctx context.Context, actor Actor, dropID uuid.UUID, input RejectInput) error {
	if fields := domain.ValidateRejection(input.Rejection); len(fields) > 0 {
		return kernel.ValidationError{Fields: fields}
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		open, err := s.openDrop(ctx, repo, actor, dropID)
		if err != nil {
			return err
		}
		if open.drop.Status != domain.StatusRecorded || open.side() == open.drop.RecorderSide {
			return domain.ErrAlreadyDecided
		}
		proposal := map[string]any{}
		for product, qty := range input.Proposal {
			proposal[product] = qty
		}
		return s.dispute(ctx, repo, open.drop, Dispute{
			ClaimantSide: open.side(), RespondentSide: open.drop.RecorderSide, Reason: input.Rejection.Reason,
			Note: input.Rejection.Note, Proposal: proposal, OpenedBy: actor.UserID,
		})
	})
}

func (s *Service) dispute(ctx context.Context, repo Repository, drop DropRecord, dispute Dispute) error {
	now := s.Clock.Now()
	dispute.SubjectID, dispute.PartnershipID, dispute.At = drop.ID, drop.PartnershipID, now
	if err := repo.OpenDispute(ctx, dispute); err != nil {
		return err
	}
	if err := repo.UpdateStatus(ctx, StatusChange{DropID: drop.ID, Status: domain.StatusDisputed, At: now}); err != nil {
		return err
	}
	if err := repo.CancelDeadlines(ctx, drop.ID, now); err != nil {
		return err
	}
	event := Event{Kind: "DISPUTED", ByUser: &dispute.OpenedBy, Payload: map[string]any{"reason": dispute.Reason}}
	if err := s.record(ctx, repo, drop, event); err != nil {
		return err
	}
	respondent := drop.StoreID
	if dispute.RespondentSide == domain.SideConsignor {
		respondent = drop.ConsignorID
	}
	return repo.Notify(ctx, respondent, s.notice(drop, "DROP_DISPUTED", "Titipan "+drop.Number+" disanggah"))
}
