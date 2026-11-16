package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store/scheduledb"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
)

func (r repository) InsertClosure(ctx context.Context, closure usecase.ClosureRecord) error {
	return r.queries.InsertClosure(ctx, scheduledb.InsertClosureParams{
		ID: closure.ID, Number: closure.Number, OrganizationID: closure.OrgID, Kind: string(closure.Kind),
		StartsAt: closure.StartsAt, EndsAt: closure.EndsAt, Reason: closure.Reason, PickupUntil: closure.PickupUntil,
		SupersedesID: closure.SupersedesID, CancelledAt: closure.CancelledAt, AnnouncedAt: closure.AnnouncedAt,
		AnnouncedBy: closure.AnnouncedBy,
	})
}

func (r repository) Closure(ctx context.Context, orgID, closureID uuid.UUID) (usecase.ClosureRecord, error) {
	row, err := r.queries.GetClosure(ctx, scheduledb.GetClosureParams{ID: closureID, OrganizationID: orgID})
	if err != nil {
		return usecase.ClosureRecord{}, notFoundOr(err, "get closure")
	}
	record := closureRecord(scheduledb.StoreClosure{
		ID: row.ID, Number: row.Number, OrganizationID: row.OrganizationID, Kind: row.Kind, StartsAt: row.StartsAt,
		EndsAt: row.EndsAt, Reason: row.Reason, PickupUntil: row.PickupUntil, SupersedesID: row.SupersedesID,
		CancelledAt: row.CancelledAt, AnnouncedAt: row.AnnouncedAt, AnnouncedBy: row.AnnouncedBy,
	})
	record.IsSuperseded = row.IsSuperseded
	return record, nil
}

func (r repository) EffectiveClosures(ctx context.Context, orgID uuid.UUID, from, to time.Time) ([]usecase.ClosureRecord, error) {
	rows, err := r.queries.ListEffectiveClosures(ctx, scheduledb.ListEffectiveClosuresParams{OrganizationID: orgID, RangeStart: from, RangeEnd: to})
	if err != nil {
		return nil, fmt.Errorf("list effective closures: %w", err)
	}
	records := make([]usecase.ClosureRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, closureRecord(row))
	}
	return records, nil
}

func closureRecord(row scheduledb.StoreClosure) usecase.ClosureRecord {
	return usecase.ClosureRecord{
		ID: row.ID, Number: row.Number, OrgID: row.OrganizationID, Kind: domain.ClosureKind(row.Kind),
		StartsAt: row.StartsAt, EndsAt: row.EndsAt, Reason: row.Reason, PickupUntil: row.PickupUntil,
		SupersedesID: row.SupersedesID, CancelledAt: row.CancelledAt, AnnouncedAt: row.AnnouncedAt, AnnouncedBy: row.AnnouncedBy,
	}
}

func (r repository) ActivePartnerships(ctx context.Context, storeID uuid.UUID) ([]usecase.PartnershipNotice, error) {
	rows, err := r.queries.ListActivePartnershipsOfStore(ctx, storeID)
	if err != nil {
		return nil, fmt.Errorf("list active partnerships: %w", err)
	}
	notices := make([]usecase.PartnershipNotice, 0, len(rows))
	for _, row := range rows {
		notices = append(notices, usecase.PartnershipNotice{
			PartnershipID: row.ID,
			Cutoff:        domain.NoticeCutoff{DaysBefore: int(row.NoticeCutoffDays), MinuteOfDay: int(row.NoticeCutoffTime)},
		})
	}
	return notices, nil
}

func (r repository) InsertClosureStatus(ctx context.Context, closureID uuid.UUID, status usecase.PartnerTimeliness) error {
	return r.queries.InsertClosureStatus(ctx, scheduledb.InsertClosureStatusParams{
		ClosureID: closureID, PartnershipID: status.PartnershipID, Timeliness: string(status.Timeliness),
	})
}

func (r repository) ClosureStatuses(ctx context.Context, closureID uuid.UUID) ([]usecase.PartnerTimeliness, error) {
	rows, err := r.queries.ListClosureStatuses(ctx, closureID)
	if err != nil {
		return nil, fmt.Errorf("list closure statuses: %w", err)
	}
	statuses := make([]usecase.PartnerTimeliness, 0, len(rows))
	for _, row := range rows {
		statuses = append(statuses, usecase.PartnerTimeliness{
			PartnershipID: row.PartnershipID, ConsignorName: row.ConsignorName, Timeliness: domain.Timeliness(row.Timeliness),
		})
	}
	return statuses, nil
}
