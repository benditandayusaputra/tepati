package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/delivery/adapter/store/deliverydb"
	"github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
	"github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/canonical"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
)

const chainType = "PARTNERSHIP"

func (r repository) Seal(ctx context.Context, entry usecase.SealEntry) (uuid.UUID, error) {
	_, hash, err := canonical.Hash(entry.Content)
	if err != nil {
		return uuid.Nil, fmt.Errorf("hash delivery seal: %w", err)
	}
	ref, err := r.sealer.Append(ctx, r.db, seal.Input{
		ChainType: chainType, ChainID: entry.PartnershipID, EventType: entry.EventType, EntityType: entry.EntityType,
		EntityID: entry.EntityID, EntityNumber: entry.EntityNumber, ContentHash: hash, ActorUserID: entry.ActorUserID, OccurredAt: entry.At,
	})
	return ref.ID, err
}

func (r repository) ScheduleDeadline(ctx context.Context, d usecase.Deadline) error {
	return deadline.Schedule(ctx, r.db, deadline.Deadline{
		ID: r.ids.NewID(), SubjectType: d.SubjectType, SubjectID: d.SubjectID, Kind: d.Kind, DueAt: d.DueAt, CreatedAt: d.DueAt,
	})
}

func (r repository) CancelDeadlines(ctx context.Context, subjectType string, subjectID uuid.UUID, at time.Time) error {
	return deadline.CancelAll(ctx, r.db, deadline.Subject{Type: subjectType, ID: subjectID}, at)
}

func (r repository) Notify(ctx context.Context, orgID uuid.UUID, notice usecase.Notice) error {
	urgency := notify.UrgencyNormal
	if notice.IsUrgent {
		urgency = notify.UrgencyUrgent
	}
	return notify.SendToOrganization(ctx, r.db, orgID, notify.Notification{
		ID: r.ids.NewID(), Type: notice.Type, Urgency: urgency, Title: notice.Title, Link: notice.Link, CreatedAt: notice.At,
	})
}

func (r repository) IsCameraEvidence(ctx context.Context, fileID, userID uuid.UUID) (bool, error) {
	exists, err := r.queries.IsCameraEvidence(ctx, deliverydb.IsCameraEvidenceParams{ID: fileID, OwnerUserID: userID})
	if err != nil {
		return false, fmt.Errorf("check camera evidence: %w", err)
	}
	return exists, nil
}

func (r repository) ClosureAt(ctx context.Context, partnership usecase.Partnership, at time.Time) (*domain.ClosureState, error) {
	row, err := r.queries.ClosureAt(ctx, deliverydb.ClosureAtParams{PartnershipID: partnership.ID, StoreOrgID: partnership.StoreID, At: at})
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find closure: %w", err)
	}
	return &domain.ClosureState{Kind: row.Kind, Timeliness: row.Timeliness, AnnouncedAt: row.AnnouncedAt}, nil
}

func (r repository) InTransitSince(ctx context.Context, partnershipID uuid.UUID) (*time.Time, error) {
	at, err := r.queries.InTransitSince(ctx, partnershipID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find waybill in transit: %w", err)
	}
	return at, nil
}

func (r repository) ChargedInMonth(ctx context.Context, partnershipID uuid.UUID, month domain.Window) (int, error) {
	count, err := r.queries.CountChargedInMonth(ctx, deliverydb.CountChargedInMonthParams{PartnershipID: partnershipID, FromAt: month.Start, UntilAt: month.End})
	if err != nil {
		return 0, fmt.Errorf("count charged failures: %w", err)
	}
	return int(count), nil
}

func (r repository) InsertFailed(ctx context.Context, failed usecase.FailedRecord) error {
	err := r.queries.InsertFailedDelivery(ctx, deliverydb.InsertFailedDeliveryParams{
		ID: failed.ID, PlanID: failed.PlanID, PartnershipID: failed.PartnershipID, Reason: failed.Reason, PhotoFileID: failed.PhotoFileID,
		DistanceBucket: failed.DistanceBucket, FeeAmount: failed.Fee, RecordedBy: failed.RecordedBy, RecordedAt: failed.RecordedAt,
		SealID: failed.SealID,
	})
	if err != nil {
		return fmt.Errorf("insert failed delivery: %w", err)
	}
	return nil
}

func (r repository) FailedPartnership(ctx context.Context, failedID uuid.UUID) (uuid.UUID, error) {
	id, err := r.queries.GetFailedPartnership(ctx, failedID)
	if err != nil {
		return uuid.Nil, notFoundOr(err, "get failed delivery partnership")
	}
	return id, nil
}

func (r repository) LockFailed(ctx context.Context, failedID uuid.UUID) (usecase.FailedRecord, error) {
	row, err := r.queries.LockFailedDelivery(ctx, failedID)
	if err != nil {
		return usecase.FailedRecord{}, notFoundOr(err, "lock failed delivery")
	}
	return usecase.FailedRecord{
		ID: row.ID, PlanID: row.PlanID, PartnershipID: row.PartnershipID, Reason: row.Reason, PhotoFileID: row.PhotoFileID,
		DistanceBucket: row.DistanceBucket, Status: row.Status, Fee: row.FeeAmount, RecordedBy: row.RecordedBy, RecordedAt: row.RecordedAt,
		SealID: row.SealID,
	}, nil
}

func (r repository) UpdateFailedStatus(ctx context.Context, failedID uuid.UUID, status string) error {
	if err := r.queries.UpdateFailedStatus(ctx, deliverydb.UpdateFailedStatusParams{ID: failedID, Status: status}); err != nil {
		return fmt.Errorf("update failed delivery: %w", err)
	}
	return nil
}

func (r repository) InsertCharge(ctx context.Context, charge usecase.Charge) error {
	err := r.queries.InsertCharge(ctx, deliverydb.InsertChargeParams{
		ID: charge.ID, PartnershipID: charge.PartnershipID, SourceID: charge.SourceID, Amount: charge.Amount, CreatedAt: charge.At,
	})
	if err != nil {
		return fmt.Errorf("insert settlement charge: %w", err)
	}
	return nil
}

func (r repository) Plan(ctx context.Context, planID, orgID uuid.UUID) (usecase.Plan, error) {
	row, err := r.queries.GetPlan(ctx, deliverydb.GetPlanParams{ID: planID, OrgID: orgID})
	if err != nil {
		return usecase.Plan{}, notFoundOr(err, "get delivery plan")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.Plan{}, fmt.Errorf("load store zone: %w", err)
	}
	return planOf(row.DeliveryPlan, names{consignor: row.ConsignorName, store: row.StoreName, zone: zone}), nil
}

func (r repository) Plans(ctx context.Context, orgID uuid.UUID, window domain.Window) ([]usecase.Plan, error) {
	rows, err := r.queries.ListPlans(ctx, deliverydb.ListPlansParams{OrgID: orgID, FromAt: window.Start, UntilAt: window.End})
	if err != nil {
		return nil, fmt.Errorf("list delivery plans: %w", err)
	}
	plans := make([]usecase.Plan, 0, len(rows))
	for _, row := range rows {
		zone, err := time.LoadLocation(row.StoreTimezone)
		if err != nil {
			return nil, fmt.Errorf("load store zone: %w", err)
		}
		plans = append(plans, planOf(row.DeliveryPlan, names{consignor: row.ConsignorName, store: row.StoreName, zone: zone}))
	}
	return plans, nil
}

func (r repository) Failed(ctx context.Context, failedID, orgID uuid.UUID) (usecase.FailedView, error) {
	row, err := r.queries.GetFailedDelivery(ctx, deliverydb.GetFailedDeliveryParams{ID: failedID, OrgID: orgID})
	if err != nil {
		return usecase.FailedView{}, notFoundOr(err, "get failed delivery")
	}
	zone, err := time.LoadLocation(row.StoreTimezone)
	if err != nil {
		return usecase.FailedView{}, fmt.Errorf("load store zone: %w", err)
	}
	fd := row.FailedDelivery
	return usecase.FailedView{
		FailedRecord: usecase.FailedRecord{
			ID: fd.ID, PlanID: fd.PlanID, PartnershipID: fd.PartnershipID, Reason: fd.Reason, PhotoFileID: fd.PhotoFileID,
			DistanceBucket: fd.DistanceBucket, Status: fd.Status, Fee: fd.FeeAmount, RecordedBy: fd.RecordedBy, RecordedAt: fd.RecordedAt,
		},
		StoreID: row.StoreOrgID, ConsignorID: row.ConsignorOrgID, StoreName: row.StoreName, ConsignorName: row.ConsignorName, Zone: zone,
	}, nil
}
