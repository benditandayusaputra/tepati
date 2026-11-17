package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	scheduledomain "github.com/benditandayusaputra/tepati/api/internal/schedule/domain"
)

const (
	planLink        = "/app/antar/"
	localLayout     = "2006-01-02T15:04"
	minReasonLength = 3
	maxReasonLength = 200
	statusActive    = "ACTIVE"
)

type Service struct {
	Store    Store
	Calendar StoreCalendar
	Disputes DisputeOpener
	Journal  Journal
	Clock    Clock
	IDs      IDGenerator
}

type RequestInput struct {
	PartnershipID uuid.UUID
	StartLocal    string
	EndLocal      string
	ExpectedItems string
	Note          string
}

func (s *Service) Request(ctx context.Context, actor Actor, input RequestInput) (uuid.UUID, error) {
	var planID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		var err error
		planID, err = s.request(ctx, repo, actor, input)
		return err
	})
	return planID, err
}

func (s *Service) request(ctx context.Context, repo Repository, actor Actor, input RequestInput) (uuid.UUID, error) {
	partnership, err := s.partnershipAs(ctx, repo, actor, input.PartnershipID, SideConsignor)
	if err != nil {
		return uuid.Nil, err
	}
	window, err := windowOf(input.StartLocal, input.EndLocal, partnership.Zone)
	if err != nil {
		return uuid.Nil, err
	}
	day, err := s.dayOf(ctx, partnership, window.Start)
	if err != nil {
		return uuid.Nil, err
	}
	now := s.Clock.Now()
	if err := domain.ValidateRequest(window, now, day); err != nil {
		return uuid.Nil, err
	}
	plan, err := s.newPlan(ctx, repo, partnership, planDraft{source: domain.SourceRequest, status: domain.StatusRequested, window: window, by: &actor.UserID})
	if err != nil {
		return uuid.Nil, err
	}
	answerBy := domain.AnswerBy(now, window, partnership.Cutoff, partnership.Zone)
	plan.AnswerBy, plan.ExpectedItems, plan.Note = &answerBy, input.ExpectedItems, input.Note
	if err := repo.InsertPlan(ctx, plan); err != nil {
		return uuid.Nil, err
	}
	if err := repo.ScheduleDeadline(ctx, Deadline{Kind: DeadlineAnswer, SubjectType: SubjectPlan, SubjectID: plan.ID, DueAt: answerBy}); err != nil {
		return uuid.Nil, err
	}
	return plan.ID, s.decide(ctx, repo, decision{plan: plan, event: "PLAN_REQUESTED", actor: &actor.UserID, notify: plan.StoreID, title: "Rencana antar " + plan.Number + " menunggu jawaban Anda"})
}

func windowOf(startLocal, endLocal string, zone *time.Location) (domain.Window, error) {
	start, startErr := time.ParseInLocation(localLayout, startLocal, zone)
	end, endErr := time.ParseInLocation(localLayout, endLocal, zone)
	if startErr != nil || endErr != nil || !end.After(start) {
		return domain.Window{}, kernel.Invalid("window", "PLAN_WINDOW_LENGTH")
	}
	return domain.Window{Start: start, End: end}, nil
}

type planDraft struct {
	source string
	status string
	window domain.Window
	by     *uuid.UUID
}

func (s *Service) newPlan(ctx context.Context, repo Repository, partnership Partnership, draft planDraft) (Plan, error) {
	now := s.Clock.Now()
	number, err := repo.NextNumber(ctx, partnership, now)
	if err != nil {
		return Plan{}, err
	}
	return Plan{
		ID: s.IDs.NewID(), Number: number, PartnershipID: partnership.ID, ConsignorID: partnership.ConsignorID,
		StoreID: partnership.StoreID, ConsignorName: partnership.ConsignorName, StoreName: partnership.StoreName, Zone: partnership.Zone,
		Source: draft.source, Status: draft.status, Window: draft.window, CreatedBy: draft.by, CreatedAt: now,
	}, nil
}

func (s *Service) dayOf(ctx context.Context, partnership Partnership, at time.Time) (domain.Day, error) {
	days, err := s.Calendar.StoreDays(ctx, partnership.StoreID, at)
	if err != nil {
		return domain.Day{}, err
	}
	key := at.In(partnership.Zone).Format(time.DateOnly)
	for _, day := range days {
		if day.Date.In(partnership.Zone).Format(time.DateOnly) == key {
			return domain.Day{IsClosed: day.IsClosedAllDay || len(day.ClosureRefs) > 0, Receiving: windowsOf(day)}, nil
		}
	}
	return domain.Day{IsClosed: true}, nil
}

func windowsOf(day scheduledomain.CalendarDay) []domain.Window {
	ranges := day.Hours.EffectiveReceiving()
	windows := make([]domain.Window, 0, len(ranges))
	for _, opening := range ranges {
		windows = append(windows, domain.Window{Start: scheduledomain.At(day.Date, opening.Start), End: scheduledomain.At(day.Date, opening.End)})
	}
	return windows
}

func (s *Service) partnershipAs(ctx context.Context, repo Repository, actor Actor, partnershipID uuid.UUID, side string) (Partnership, error) {
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Partnership{}, err
	}
	partnership, err := repo.LockPartnership(ctx, partnershipID)
	if err != nil {
		return Partnership{}, err
	}
	actual, isParty := partnership.SideOf(own.ID)
	if !isParty {
		return Partnership{}, kernel.ErrNotFound
	}
	if actual != side {
		return Partnership{}, kernel.ErrForbidden
	}
	if partnership.Status != statusActive {
		return Partnership{}, kernel.Rule("PARTNERSHIP_NOT_ACTIVE")
	}
	return partnership, nil
}

type decision struct {
	plan     Plan
	event    string
	actor    *uuid.UUID
	notify   uuid.UUID
	title    string
	isUrgent bool
}

func (s *Service) decide(ctx context.Context, repo Repository, d decision) error {
	now := s.Clock.Now()
	_, err := repo.Seal(ctx, SealEntry{
		PartnershipID: d.plan.PartnershipID, EventType: d.event, EntityType: "delivery_plan", EntityID: d.plan.ID,
		EntityNumber: d.plan.Number, ActorUserID: d.actor, At: now,
		Content: map[string]any{
			"number": d.plan.Number, "status": d.plan.Status, "window_start": d.plan.Window.Start.UTC().Format(time.RFC3339),
			"window_end": d.plan.Window.End.UTC().Format(time.RFC3339),
		},
	})
	if err != nil {
		return err
	}
	return repo.Notify(ctx, d.notify, Notice{Type: d.event, Title: d.title, Link: planLink + d.plan.ID.String(), IsUrgent: d.isUrgent, At: now})
}

type openPlan struct {
	plan        Plan
	partnership Partnership
}

func (s *Service) lockPlanAs(ctx context.Context, repo Repository, actor Actor, planID uuid.UUID, side string) (openPlan, error) {
	partnershipID, err := repo.PlanPartnership(ctx, planID)
	if err != nil {
		return openPlan{}, err
	}
	partnership, err := s.partnershipAs(ctx, repo, actor, partnershipID, side)
	if err != nil {
		return openPlan{}, err
	}
	plan, err := repo.LockPlan(ctx, planID)
	return openPlan{plan: plan, partnership: partnership}, err
}

func (s *Service) transition(plan *Plan, action domain.Action) error {
	next, err := domain.Next(plan.Status, action)
	if err != nil {
		return err
	}
	plan.Status = next
	return nil
}

func validReason(reason string) error {
	if length := len([]rune(reason)); length < minReasonLength || length > maxReasonLength {
		return kernel.Invalid("reason", "REASON_LENGTH")
	}
	return nil
}
