package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
)

const (
	standingHour   = 0
	standingMinute = 5
)

var Zones = []string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"}

func (s *Service) system(ctx context.Context, planID uuid.UUID, step func(ctx context.Context, repo Repository, plan *Plan) (*decision, error)) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnershipID, err := repo.PlanPartnership(ctx, planID)
		if err != nil {
			return err
		}
		if _, err := repo.LockPartnership(ctx, partnershipID); err != nil {
			return err
		}
		plan, err := repo.LockPlan(ctx, planID)
		if err != nil {
			return err
		}
		d, err := step(ctx, repo, &plan)
		if err != nil || d == nil {
			return err
		}
		if err := repo.UpdatePlan(ctx, plan, s.Clock.Now()); err != nil {
			return err
		}
		d.plan = plan
		return s.decide(ctx, repo, *d)
	})
}

func (s *Service) ExpireAnswer(ctx context.Context, planID uuid.UUID) error {
	return s.system(ctx, planID, func(_ context.Context, _ Repository, plan *Plan) (*decision, error) {
		if plan.Status != domain.StatusRequested || plan.AnswerBy == nil || s.Clock.Now().Before(*plan.AnswerBy) {
			return nil, nil
		}
		plan.Status = domain.StatusUnanswered
		return &decision{event: "PLAN_UNANSWERED", notify: plan.ConsignorID, title: "Rencana antar " + plan.Number + " belum dijawab toko"}, nil
	})
}

func (s *Service) ExpireProposal(ctx context.Context, planID uuid.UUID) error {
	return s.system(ctx, planID, func(_ context.Context, _ Repository, plan *Plan) (*decision, error) {
		if plan.Status != domain.StatusRescheduleProposed || plan.Proposed == nil || s.Clock.Now().Before(plan.Proposed.Start) {
			return nil, nil
		}
		plan.Status = domain.StatusCancelled
		return &decision{event: "PLAN_CANCELLED", notify: plan.StoreID, title: "Usulan jam " + plan.Number + " tidak dijawab dan rencana batal"}, nil
	})
}

type ClosureNotice struct {
	StoreID        uuid.UUID
	StoreName      string
	ClosureID      uuid.UUID
	Number         string
	Window         domain.Window
	IsCancellation bool
}

const closureLink = "/app/jadwal/toko/"

func (s *Service) AfterClosure(ctx context.Context, notice ClosureNotice) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		if !notice.IsCancellation {
			if err := s.cancelPlans(ctx, repo, notice); err != nil {
				return err
			}
		}
		return s.alertConsignors(ctx, repo, notice)
	})
}

func (s *Service) cancelPlans(ctx context.Context, repo Repository, notice ClosureNotice) error {
	ids, err := repo.PlansDuring(ctx, notice.StoreID, notice.Window)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.cancelByClosure(ctx, repo, id, notice.ClosureID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) alertConsignors(ctx context.Context, repo Repository, notice ClosureNotice) error {
	consignors, err := repo.ActiveConsignors(ctx, notice.StoreID)
	if err != nil {
		return err
	}
	alert := Notice{
		Type: "CLOSURE_ANNOUNCED", Title: notice.StoreName + " mengumumkan tutup (" + notice.Number + ")", IsUrgent: true,
		Link: closureLink + notice.StoreID.String(), At: s.Clock.Now(),
	}
	if notice.IsCancellation {
		alert.Type, alert.Title, alert.IsUrgent = "CLOSURE_CANCELLED", notice.StoreName+" buka kembali", false
	}
	for _, consignor := range consignors {
		if err := repo.Notify(ctx, consignor, alert); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) cancelByClosure(ctx context.Context, repo Repository, planID, closureID uuid.UUID) error {
	plan, err := repo.LockPlan(ctx, planID)
	if err != nil {
		return err
	}
	if err := s.transition(&plan, domain.ActionClosure); err != nil {
		return err
	}
	now := s.Clock.Now()
	plan.ClosureID = &closureID
	if err := repo.UpdatePlan(ctx, plan, now); err != nil {
		return err
	}
	if err := repo.CancelDeadlines(ctx, SubjectPlan, plan.ID, now); err != nil {
		return err
	}
	return s.decide(ctx, repo, decision{
		plan: plan, event: "PLAN_CANCELLED_BY_CLOSURE", notify: plan.ConsignorID, isUrgent: true,
		title: plan.StoreName + " tutup. Rencana antar " + plan.Number + " dibatalkan",
	})
}

type Arrival struct {
	PartnershipID uuid.UUID
	DropID        uuid.UUID
	At            time.Time
}

func (s *Service) Fulfil(ctx context.Context, arrival Arrival) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		partnership, err := repo.LockPartnership(ctx, arrival.PartnershipID)
		if err != nil {
			return err
		}
		planID, err := repo.PlanForArrival(ctx, partnership.ID, dayWindow(arrival.At, partnership.Zone))
		if err != nil || planID == nil {
			return err
		}
		plan, err := repo.LockPlan(ctx, *planID)
		if err != nil {
			return err
		}
		plan.IsLate = plan.Status == domain.StatusNoShow
		if err := s.transition(&plan, domain.ActionFulfil); err != nil {
			return err
		}
		plan.DropID = &arrival.DropID
		return repo.UpdatePlan(ctx, plan, s.Clock.Now())
	})
}

func dayWindow(at time.Time, zone *time.Location) domain.Window {
	local := at.In(zone)
	start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone)
	return domain.Window{Start: start, End: start.AddDate(0, 0, 1)}
}

func (s *Service) MarkNoShow(ctx context.Context, actor Actor, planID uuid.UUID) error {
	return s.act(ctx, actor, planAction{planID: planID, side: SideStore, step: func(ctx context.Context, repo Repository, open *openPlan) (decision, error) {
		if !domain.CanMarkNoShow(open.plan.Window.End, s.Clock.Now()) {
			return decision{}, domain.ErrNoShowTooEarly
		}
		arrived, err := repo.HasArrivalIn(ctx, open.plan.PartnershipID, open.plan.Window)
		if err != nil || arrived {
			return decision{}, firstError(err, domain.ErrNotAllowed)
		}
		if err := s.transition(&open.plan, domain.ActionNoShow); err != nil {
			return decision{}, err
		}
		return decision{event: "PLAN_NO_SHOW", notify: open.plan.ConsignorID, title: open.plan.StoreName + " mencatat Anda tidak datang pada " + open.plan.Number}, nil
	}})
}

func firstError(err, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}

func (s *Service) GenerateStanding(ctx context.Context, zoneName string) error {
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		return fmt.Errorf("load zone %s: %w", zoneName, err)
	}
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		ids, err := repo.StandingPartnerships(ctx, zoneName)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := s.standingPlan(ctx, repo, id); err != nil {
				return err
			}
		}
		return repo.ScheduleDeadline(ctx, Deadline{
			Kind: DeadlineStanding, SubjectType: SubjectPlan, SubjectID: ZoneSubject(zoneName), DueAt: nextStandingRun(s.Clock.Now(), zone),
		})
	})
}

func (s *Service) standingPlan(ctx context.Context, repo Repository, partnershipID uuid.UUID) error {
	partnership, err := repo.LockPartnership(ctx, partnershipID)
	if err != nil {
		return err
	}
	today := dayWindow(s.Clock.Now(), partnership.Zone).Start
	standing := partnership.Standing
	if standing.StartMinute == nil || standing.EndMinute == nil || !slices.Contains(standing.Weekdays, int(today.Weekday())) {
		return nil
	}
	window := domain.Window{Start: today.Add(time.Duration(*standing.StartMinute) * time.Minute), End: today.Add(time.Duration(*standing.EndMinute) * time.Minute)}
	day, err := s.dayOf(ctx, partnership, window.Start)
	if err != nil || day.IsClosed {
		return err
	}
	plan, err := s.newPlan(ctx, repo, partnership, planDraft{source: domain.SourceStanding, status: domain.StatusConfirmed, window: window})
	if err != nil {
		return err
	}
	if err := repo.InsertPlan(ctx, plan); err != nil && !errors.Is(err, domain.ErrOverlap) {
		return err
	}
	return nil
}

func nextStandingRun(now time.Time, zone *time.Location) time.Time {
	local := now.In(zone)
	next := time.Date(local.Year(), local.Month(), local.Day(), standingHour, standingMinute, 0, 0, zone)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func ZoneSubject(zone string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("tepati:standing:"+zone))
}

func (s *Service) EnsureStandingRuns(ctx context.Context) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		for _, name := range Zones {
			zone, err := time.LoadLocation(name)
			if err != nil {
				return fmt.Errorf("load zone %s: %w", name, err)
			}
			err = repo.ScheduleDeadline(ctx, Deadline{Kind: DeadlineStanding, SubjectType: SubjectPlan, SubjectID: ZoneSubject(name), DueAt: nextStandingRun(s.Clock.Now(), zone)})
			if err != nil {
				return err
			}
		}
		return nil
	})
}
