package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
)

const (
	eventClosureAnnounced = "CLOSURE_ANNOUNCED"
	eventClosureChanged   = "CLOSURE_CHANGED"
	eventClosureCancelled = "CLOSURE_CANCELLED"
)

type ClosureResult struct {
	Closure  ClosureRecord
	Statuses []PartnerTimeliness
}

func (s *Service) AnnounceClosure(ctx context.Context, actor Actor, input ClosureRequest) (ClosureResult, error) {
	var result ClosureResult
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		store, err := s.ownedStore(ctx, repo, actor)
		if err != nil {
			return err
		}
		record, err := s.newClosure(ctx, repo, store, actor, input)
		if err != nil {
			return err
		}
		result, err = s.publish(ctx, repo, store, actor, closurePublication{record: record, event: eventClosureAnnounced})
		return err
	})
	return result, err
}

func (s *Service) ChangeClosure(ctx context.Context, actor Actor, closureID uuid.UUID, input ClosureRequest) (ClosureResult, error) {
	var result ClosureResult
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		store, original, err := s.openClosure(ctx, repo, actor, closureID)
		if err != nil {
			return err
		}
		record, err := s.newClosure(ctx, repo, store, actor, input)
		if err != nil {
			return err
		}
		record.SupersedesID = &original.ID
		publication := closurePublication{record: record, event: eventClosureChanged}
		if domain.IsOnlyShortening(original.span(), record.span()) {
			publication.inheritFrom = &original.ID
		}
		result, err = s.publish(ctx, repo, store, actor, publication)
		return err
	})
	return result, err
}

func (s *Service) CancelClosure(ctx context.Context, actor Actor, closureID uuid.UUID) (ClosureRecord, error) {
	var cancellation ClosureRecord
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		store, original, err := s.openClosure(ctx, repo, actor, closureID)
		if err != nil {
			return err
		}
		now := s.Clock.Now()
		number, err := repo.NextClosureNumber(ctx, store, now)
		if err != nil {
			return err
		}
		cancellation = original
		cancellation.ID, cancellation.Number, cancellation.SupersedesID = s.IDs.NewID(), number, &original.ID
		cancellation.CancelledAt, cancellation.AnnouncedAt, cancellation.AnnouncedBy = &now, now, actor.UserID
		_, err = s.publish(ctx, repo, store, actor, closurePublication{record: cancellation, event: eventClosureCancelled, isCancellation: true})
		return err
	})
	return cancellation, err
}

func (s *Service) openClosure(ctx context.Context, repo Repository, actor Actor, closureID uuid.UUID) (OrganizationRef, ClosureRecord, error) {
	store, err := s.ownedStore(ctx, repo, actor)
	if err != nil {
		return OrganizationRef{}, ClosureRecord{}, err
	}
	original, err := repo.Closure(ctx, store.ID, closureID)
	if err != nil {
		return OrganizationRef{}, ClosureRecord{}, err
	}
	if original.IsSuperseded || original.CancelledAt != nil {
		return OrganizationRef{}, ClosureRecord{}, domain.ErrNotFound
	}
	if domain.HasStarted(original.span(), s.Clock.Now()) {
		return OrganizationRef{}, ClosureRecord{}, domain.ErrClosureStarted
	}
	return store, original, nil
}

type ClosureRequest struct {
	Kind        domain.ClosureKind
	StartsLocal string
	EndsLocal   string
	Reason      string
	PickupLocal string
}

const localLayout = "2006-01-02T15:04"

func (r ClosureRequest) inZone(zone *time.Location) (domain.ClosureInput, []domain.FieldError) {
	input := domain.ClosureInput{Kind: r.Kind, Reason: r.Reason}
	fields := []domain.FieldError{}
	var err error
	if input.StartsAt, err = time.ParseInLocation(localLayout, r.StartsLocal, zone); err != nil {
		fields = append(fields, domain.FieldError{Field: "starts_at", Code: "REQUIRED"})
	}
	if input.EndsAt, err = time.ParseInLocation(localLayout, r.EndsLocal, zone); err != nil {
		fields = append(fields, domain.FieldError{Field: "ends_at", Code: "REQUIRED"})
	}
	if r.PickupLocal != "" {
		pickup, err := time.ParseInLocation(localLayout, r.PickupLocal, zone)
		if err != nil {
			fields = append(fields, domain.FieldError{Field: "pickup_until", Code: "PICKUP_OUTSIDE_RANGE"})
		} else {
			input.PickupUntil = &pickup
		}
	}
	return input, fields
}

func (s *Service) newClosure(ctx context.Context, repo Repository, store OrganizationRef, actor Actor, request ClosureRequest) (ClosureRecord, error) {
	now := s.Clock.Now()
	input, fields := request.inZone(store.Timezone)
	if len(fields) > 0 {
		return ClosureRecord{}, domain.ValidationError{Fields: fields}
	}
	normalized, fields := domain.NormalizeClosure(input, now, store.Timezone)
	if len(fields) > 0 {
		return ClosureRecord{}, domain.ValidationError{Fields: fields}
	}
	number, err := repo.NextClosureNumber(ctx, store, now)
	if err != nil {
		return ClosureRecord{}, err
	}
	return ClosureRecord{
		ID: s.IDs.NewID(), Number: number, OrgID: store.ID, Kind: normalized.Kind, StartsAt: normalized.StartsAt,
		EndsAt: normalized.EndsAt, Reason: normalized.Reason, PickupUntil: normalized.PickupUntil,
		AnnouncedAt: now, AnnouncedBy: actor.UserID,
	}, nil
}

type closurePublication struct {
	record         ClosureRecord
	event          string
	inheritFrom    *uuid.UUID
	isCancellation bool
}

func (s *Service) publish(ctx context.Context, repo Repository, store OrganizationRef, actor Actor, publication closurePublication) (ClosureResult, error) {
	record := publication.record
	if err := repo.InsertClosure(ctx, record); err != nil {
		return ClosureResult{}, fmt.Errorf("insert closure: %w", err)
	}
	partnerships, err := repo.ActivePartnerships(ctx, store.ID)
	if err != nil {
		return ClosureResult{}, fmt.Errorf("list partnerships: %w", err)
	}
	timeliness, err := s.timelinessFor(ctx, repo, store, publication, partnerships)
	if err != nil {
		return ClosureResult{}, err
	}
	for _, partnership := range partnerships {
		if err := s.recordForPartnership(ctx, repo, actor, publication, timeliness[partnership.PartnershipID], partnership); err != nil {
			return ClosureResult{}, err
		}
	}
	statuses, err := repo.ClosureStatuses(ctx, record.ID)
	if err != nil {
		return ClosureResult{}, fmt.Errorf("list closure statuses: %w", err)
	}
	if err := s.follow(ctx, store, publication); err != nil {
		return ClosureResult{}, err
	}
	return ClosureResult{Closure: record, Statuses: statuses}, s.audit(ctx, repo, actor, store, publication)
}

func (s *Service) follow(ctx context.Context, store OrganizationRef, publication closurePublication) error {
	if s.Followers == nil {
		return nil
	}
	record := publication.record
	return s.Followers.AfterClosure(ctx, ClosureEvent{
		StoreID: store.ID, StoreName: store.Name, ClosureID: record.ID, Number: record.Number, StartsAt: record.StartsAt,
		EndsAt: record.EndsAt, IsCancellation: publication.isCancellation,
	})
}

func (s *Service) timelinessFor(ctx context.Context, repo Repository, store OrganizationRef, publication closurePublication, partnerships []PartnershipNotice) (map[uuid.UUID]domain.Timeliness, error) {
	result := map[uuid.UUID]domain.Timeliness{}
	if publication.isCancellation {
		return result, nil
	}
	if publication.inheritFrom != nil {
		return inheritedTimeliness(ctx, repo, *publication.inheritFrom)
	}
	versions, err := repo.HoursVersions(ctx, store.ID)
	if err != nil {
		return nil, fmt.Errorf("list hours versions: %w", err)
	}
	record := publication.record
	weekly := weeklyOn(versions, domain.StartOfDay(record.StartsAt, store.Timezone))
	for _, partnership := range partnerships {
		result[partnership.PartnershipID] = domain.NoticeTimelinessOf(domain.TimelinessInput{
			AnnouncedAt: record.AnnouncedAt, Closure: record.span(), Zone: store.Timezone, Cutoff: partnership.Cutoff, Hours: weekly,
		})
	}
	return result, nil
}

func inheritedTimeliness(ctx context.Context, repo Repository, originalID uuid.UUID) (map[uuid.UUID]domain.Timeliness, error) {
	statuses, err := repo.ClosureStatuses(ctx, originalID)
	if err != nil {
		return nil, fmt.Errorf("list original statuses: %w", err)
	}
	result := map[uuid.UUID]domain.Timeliness{}
	for _, status := range statuses {
		result[status.PartnershipID] = status.Timeliness
	}
	return result, nil
}

func (s *Service) recordForPartnership(ctx context.Context, repo Repository, actor Actor, publication closurePublication, timeliness domain.Timeliness, partnership PartnershipNotice) error {
	record := publication.record
	if timeliness != "" {
		status := PartnerTimeliness{PartnershipID: partnership.PartnershipID, Timeliness: timeliness}
		if err := repo.InsertClosureStatus(ctx, record.ID, status); err != nil {
			return fmt.Errorf("insert closure status: %w", err)
		}
	}
	return repo.AppendSeal(ctx, SealInput{
		PartnershipID: partnership.PartnershipID, EventType: publication.event, EntityID: record.ID,
		EntityNumber: record.Number, Content: closureContent(record, timeliness), ActorUserID: actor.UserID,
		ActorOrgID: record.OrgID, At: record.AnnouncedAt,
	})
}

func closureContent(record ClosureRecord, timeliness domain.Timeliness) map[string]any {
	content := map[string]any{
		"number": record.Number, "kind": string(record.Kind), "starts_at": utc(record.StartsAt),
		"ends_at": utc(record.EndsAt), "reason": record.Reason, "announced_at": utc(record.AnnouncedAt),
		"timeliness": string(timeliness),
	}
	if record.SupersedesID != nil {
		content["supersedes_id"] = record.SupersedesID.String()
	}
	if record.CancelledAt != nil {
		content["cancelled_at"] = utc(*record.CancelledAt)
	}
	return content
}

func utc(at time.Time) string {
	return at.UTC().Format(time.RFC3339)
}

func (s *Service) audit(ctx context.Context, repo Repository, actor Actor, store OrganizationRef, publication closurePublication) error {
	return repo.RecordAudit(ctx, AuditEntry{
		ID: s.IDs.NewID(), ActorID: actor.UserID, OrgID: store.ID, Action: publication.event,
		EntityType: "store_closure", EntityID: publication.record.ID, IP: actor.IP, At: s.Clock.Now(),
	})
}

func (s *Service) UpcomingClosures(ctx context.Context, actor Actor) ([]ClosureResult, error) {
	repo := s.Store.Reader()
	store, err := s.ownedStore(ctx, repo, actor)
	if err != nil {
		return nil, err
	}
	now := s.Clock.Now()
	records, err := repo.EffectiveClosures(ctx, store.ID, now, now.AddDate(1, 0, 0))
	if err != nil {
		return nil, fmt.Errorf("list closures: %w", err)
	}
	results := make([]ClosureResult, 0, len(records))
	for _, record := range records {
		statuses, err := repo.ClosureStatuses(ctx, record.ID)
		if err != nil {
			return nil, fmt.Errorf("list closure statuses: %w", err)
		}
		results = append(results, ClosureResult{Closure: record, Statuses: statuses})
	}
	return results, nil
}
