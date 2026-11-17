package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
)

const (
	storeType  = "STORE"
	dateLayout = "2006-01-02"
)

type Service struct {
	Store     Store
	Followers ClosureFollower
	Clock     Clock
	IDs       IDGenerator
}

func (s *Service) ownedStore(ctx context.Context, repo Repository, actor Actor) (OrganizationRef, error) {
	organization, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return OrganizationRef{}, err
	}
	if organization.Type != storeType {
		return OrganizationRef{}, domain.ErrNotStore
	}
	return organization, nil
}

type WeeklyHoursView struct {
	Current  domain.WeeklyHours
	Upcoming *HoursVersion
}

func (s *Service) SetWeeklyHours(ctx context.Context, actor Actor, days []domain.DayHours) error {
	weekly, fields := domain.ValidateWeeklyHours(days)
	if len(fields) > 0 {
		return domain.ValidationError{Fields: fields}
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		store, err := s.ownedStore(ctx, repo, actor)
		if err != nil {
			return err
		}
		versions, err := repo.HoursVersions(ctx, store.ID)
		if err != nil {
			return fmt.Errorf("list hours versions: %w", err)
		}
		now := s.Clock.Now()
		version := HoursVersion{Version: len(versions) + 1, EffectiveFrom: domain.HoursEffectiveFrom(now, store.Timezone), Weekly: weekly}
		if len(versions) == 0 {
			version.EffectiveFrom = domain.StartOfDay(now, store.Timezone)
		}
		return repo.InsertHours(ctx, store.ID, version, now)
	})
}

func (s *Service) WeeklyHours(ctx context.Context, actor Actor) (WeeklyHoursView, error) {
	repo := s.Store.Reader()
	store, err := s.ownedStore(ctx, repo, actor)
	if err != nil {
		return WeeklyHoursView{}, err
	}
	versions, err := repo.HoursVersions(ctx, store.ID)
	if err != nil {
		return WeeklyHoursView{}, fmt.Errorf("list hours versions: %w", err)
	}
	today := domain.StartOfDay(s.Clock.Now(), store.Timezone)
	view := WeeklyHoursView{Current: weeklyOn(versions, today)}
	if latest := latestVersion(versions); latest != nil && dateOf(latest.EffectiveFrom) > dateOf(today) {
		view.Upcoming = latest
	}
	return view, nil
}

func weeklyOn(versions []HoursVersion, day time.Time) domain.WeeklyHours {
	chosen, _ := domain.ValidateWeeklyHours(nil)
	for _, version := range versions {
		if dateOf(version.EffectiveFrom) <= dateOf(day) {
			chosen = version.Weekly
		}
	}
	return chosen
}

func latestVersion(versions []HoursVersion) *HoursVersion {
	if len(versions) == 0 {
		return nil
	}
	return &versions[len(versions)-1]
}

func dateOf(day time.Time) string {
	return day.Format(dateLayout)
}

type CalendarClosure struct {
	Number      string
	Kind        domain.ClosureKind
	StartsAt    time.Time
	EndsAt      time.Time
	Reason      string
	PickupUntil *time.Time
}

type Calendar struct {
	StoreName string
	Timezone  string
	Days      []domain.CalendarDay
	Closures  map[string]CalendarClosure
}

func (s *Service) Calendar(ctx context.Context, actor Actor, storeID uuid.UUID) (Calendar, error) {
	repo := s.Store.Reader()
	store, err := s.visibleStore(ctx, repo, actor, storeID)
	if err != nil {
		return Calendar{}, err
	}
	return s.calendarOf(ctx, repo, store, s.Clock.Now())
}

func (s *Service) StoreDays(ctx context.Context, storeID uuid.UUID, from time.Time) ([]domain.CalendarDay, error) {
	repo := s.Store.Reader()
	store, err := repo.Organization(ctx, storeID)
	if err != nil {
		return nil, err
	}
	calendar, err := s.calendarOf(ctx, repo, store, from)
	return calendar.Days, err
}

func (s *Service) calendarOf(ctx context.Context, repo Repository, store OrganizationRef, at time.Time) (Calendar, error) {
	versions, err := repo.HoursVersions(ctx, store.ID)
	if err != nil {
		return Calendar{}, fmt.Errorf("list hours versions: %w", err)
	}
	from := domain.StartOfDay(at, store.Timezone)
	closures, err := repo.EffectiveClosures(ctx, store.ID, from, from.AddDate(0, 0, domain.CalendarDays))
	if err != nil {
		return Calendar{}, fmt.Errorf("list closures: %w", err)
	}
	spans, details := calendarClosures(closures)
	hoursFor := func(day time.Time) domain.WeeklyHours { return weeklyOn(versions, day) }
	days := domain.BuildCalendar(from, store.Timezone, hoursFor, spans)
	return Calendar{StoreName: store.Name, Timezone: store.Timezone.String(), Days: days, Closures: details}, nil
}

func (s *Service) visibleStore(ctx context.Context, repo Repository, actor Actor, storeID uuid.UUID) (OrganizationRef, error) {
	store, err := repo.Organization(ctx, storeID)
	if err != nil || store.Type != storeType {
		return OrganizationRef{}, domain.ErrNotFound
	}
	owned, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err == nil && owned.ID == storeID {
		return store, nil
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return OrganizationRef{}, err
	}
	canView, err := repo.UserCanViewStore(ctx, actor.UserID, storeID)
	if err != nil {
		return OrganizationRef{}, fmt.Errorf("check partnership: %w", err)
	}
	if !canView {
		return OrganizationRef{}, domain.ErrNotFound
	}
	return store, nil
}

func calendarClosures(records []ClosureRecord) ([]domain.ClosureSpan, map[string]CalendarClosure) {
	spans := make([]domain.ClosureSpan, 0, len(records))
	details := make(map[string]CalendarClosure, len(records))
	for _, record := range records {
		spans = append(spans, domain.ClosureSpan{Ref: record.Number, Closure: record.span()})
		details[record.Number] = CalendarClosure{
			Number: record.Number, Kind: record.Kind, StartsAt: record.StartsAt, EndsAt: record.EndsAt,
			Reason: record.Reason, PickupUntil: record.PickupUntil,
		}
	}
	return spans, details
}

type PublicStore struct {
	Name     string
	Timezone string
	Status   domain.StoreStatus
	Week     domain.WeeklyHours
}

func (s *Service) PublicStatus(ctx context.Context, slug string) (PublicStore, error) {
	repo := s.Store.Reader()
	store, err := repo.OrganizationBySlug(ctx, slug)
	if err != nil || store.Type != storeType {
		return PublicStore{}, domain.ErrNotFound
	}
	versions, err := repo.HoursVersions(ctx, store.ID)
	if err != nil {
		return PublicStore{}, fmt.Errorf("list hours versions: %w", err)
	}
	now := s.Clock.Now()
	closures, err := repo.EffectiveClosures(ctx, store.ID, now, now.Add(time.Nanosecond))
	if err != nil {
		return PublicStore{}, fmt.Errorf("list closures: %w", err)
	}
	spans := make([]domain.Closure, 0, len(closures))
	for _, record := range closures {
		spans = append(spans, record.span())
	}
	today := domain.StartOfDay(now, store.Timezone)
	week := weeklyOn(versions, today)
	status := domain.PublicStatus(now, store.Timezone, week.On(today.Weekday()), spans)
	return PublicStore{Name: store.Name, Timezone: store.Timezone.String(), Status: status, Week: week}, nil
}
