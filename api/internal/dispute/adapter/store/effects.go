package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/adapter/store/disputedb"
	"github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/canonical"
	"github.com/benditandayusaputra/tepati/api/internal/platform/deadline"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
)

func (r repository) ScheduleDeadline(ctx context.Context, kind string, disputeID uuid.UUID, due time.Time) error {
	return deadline.Schedule(ctx, r.db, deadline.Deadline{
		ID: r.ids.NewID(), SubjectType: subjectType, SubjectID: disputeID, Kind: kind, DueAt: due, CreatedAt: due,
	})
}

func (r repository) CancelDeadlines(ctx context.Context, disputeID uuid.UUID, at time.Time) error {
	return deadline.CancelAll(ctx, r.db, deadline.Subject{Type: subjectType, ID: disputeID}, at)
}

func (r repository) Notify(ctx context.Context, orgID uuid.UUID, notice usecase.Notice) error {
	return notify.SendToOrganization(ctx, r.db, orgID, notify.Notification{
		ID: r.ids.NewID(), Type: notice.Type, Title: notice.Title, Link: notice.Link, CreatedAt: notice.At,
	})
}

func (r repository) InsertCorrection(ctx context.Context, correction usecase.CorrectionRecord) error {
	parties, err := r.LockPartnership(ctx, correction.PartnershipID)
	if err != nil {
		return err
	}
	number, err := numbering.Next(ctx, r.db, numbering.Request{
		ScopeID: correction.StoreID, Prefix: correctionPrefix, At: correction.At, Zone: parties.StoreZone, Digits: correctionDigits,
	})
	if err != nil {
		return err
	}
	content, hash, err := canonical.Hash(correction.Content)
	if err != nil {
		return fmt.Errorf("hash correction: %w", err)
	}
	ref, err := r.sealer.Append(ctx, r.db, seal.Input{
		ChainType: chainType, ChainID: correction.PartnershipID, EventType: "CORRECTION_ISSUED", EntityType: "correction",
		EntityID: correction.ID, EntityNumber: number, ContentHash: hash, OccurredAt: correction.At,
	})
	if err != nil {
		return err
	}
	err = r.queries.InsertCorrection(ctx, disputedb.InsertCorrectionParams{
		ID: correction.ID, Number: number, DisputeID: correction.DisputeID, PartnershipID: correction.PartnershipID,
		StoreOrgID: correction.StoreID, Content: content, SealID: ref.ID, CreatedAt: correction.At,
	})
	if err != nil {
		return fmt.Errorf("insert correction: %w", err)
	}
	return nil
}

func (r repository) SealResolution(ctx context.Context, dispute usecase.Record) (uuid.UUID, error) {
	_, hash, err := canonical.Hash(map[string]any{
		"dispute": dispute.Number, "status": dispute.State.Status, "subject": dispute.SubjectNumber, "proposal": proposalValue(dispute.Proposal),
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("hash resolution: %w", err)
	}
	ref, err := r.sealer.Append(ctx, r.db, seal.Input{
		ChainType: chainType, ChainID: dispute.Parties.PartnershipID, EventType: "DISPUTE_RESOLVED", EntityType: "dispute",
		EntityID: dispute.ID, EntityNumber: dispute.Number, ContentHash: hash, OccurredAt: *dispute.ResolvedAt,
	})
	return ref.ID, err
}

func proposalValue(proposal map[string]int64) map[string]any {
	value := make(map[string]any, len(proposal))
	for key, amount := range proposal {
		value[key] = amount
	}
	return value
}
