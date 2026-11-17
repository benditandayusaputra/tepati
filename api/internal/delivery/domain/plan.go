package domain

import (
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	StatusRequested          = "REQUESTED"
	StatusRescheduleProposed = "RESCHEDULE_PROPOSED"
	StatusConfirmed          = "CONFIRMED"
	StatusDeclined           = "DECLINED"
	StatusUnanswered         = "UNANSWERED"
	StatusCancelled          = "CANCELLED"
	StatusCancelledByClosure = "CANCELLED_BY_CLOSURE"
	StatusFulfilled          = "FULFILLED"
	StatusFailedStore        = "FAILED_STORE"
	StatusNoShow             = "NO_SHOW"

	SourceRequest  = "REQUEST"
	SourceStanding = "STANDING"

	MinWindow        = 30 * time.Minute
	MaxWindow        = 4 * time.Hour
	MinLead          = 90 * time.Minute
	LateAnswerBefore = 60 * time.Minute
	ShortNotice      = 2 * time.Hour
	NoShowAfter      = 60 * time.Minute
	minutesPerHour   = 60
)

var (
	ErrTooSoon        = kernel.Rule("PLAN_TOO_SOON")
	ErrOutsideHours   = kernel.Rule("OUTSIDE_RECEIVING_HOURS")
	ErrStoreClosed    = kernel.Rule("STORE_CLOSED")
	ErrOverlap        = kernel.Rule("PLAN_OVERLAP")
	ErrNotAllowed     = kernel.Rule("PLAN_NOT_ALLOWED")
	ErrNoShowTooEarly = kernel.Rule("NO_SHOW_TOO_EARLY")
)

type Window struct {
	Start time.Time
	End   time.Time
}

func (w Window) Contains(other Window) bool {
	return !other.Start.Before(w.Start) && !other.End.After(w.End)
}

type Day struct {
	IsClosed  bool
	Receiving []Window
}

func ValidateRequest(window Window, now time.Time, day Day) error {
	length := window.End.Sub(window.Start)
	if length < MinWindow || length > MaxWindow {
		return kernel.Invalid("window", "PLAN_WINDOW_LENGTH")
	}
	if window.Start.Sub(now) < MinLead {
		return ErrTooSoon
	}
	return ValidateDay(window, day)
}

func ValidateDay(window Window, day Day) error {
	if day.IsClosed {
		return ErrStoreClosed
	}
	for _, receiving := range day.Receiving {
		if receiving.Contains(window) {
			return nil
		}
	}
	return ErrOutsideHours
}

type Cutoff struct {
	DaysBefore int
	Minute     int
}

func AnswerBy(requestedAt time.Time, window Window, cutoff Cutoff, zone *time.Location) time.Time {
	local := window.Start.In(zone)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone).AddDate(0, 0, -cutoff.DaysBefore)
	deadline := day.Add(time.Duration(cutoff.Minute) * time.Minute)
	if requestedAt.Before(deadline) {
		return deadline
	}
	return window.Start.Add(-LateAnswerBefore)
}

func IsShortNotice(at, windowStart time.Time) bool {
	return windowStart.Sub(at) < ShortNotice
}

func CanMarkNoShow(windowEnd, now time.Time) bool {
	return !now.Before(windowEnd.Add(NoShowAfter))
}

type Action string

const (
	ActionConfirm        Action = "CONFIRM"
	ActionPropose        Action = "PROPOSE"
	ActionDecline        Action = "DECLINE"
	ActionAcceptProposal Action = "ACCEPT_PROPOSAL"
	ActionCancel         Action = "CANCEL"
	ActionExpire         Action = "EXPIRE"
	ActionClosure        Action = "CLOSURE"
	ActionFulfil         Action = "FULFIL"
	ActionFail           Action = "FAIL"
	ActionNoShow         Action = "NO_SHOW"
)

var transitions = map[string]map[Action]string{
	StatusRequested: {
		ActionConfirm: StatusConfirmed, ActionPropose: StatusRescheduleProposed, ActionDecline: StatusDeclined,
		ActionExpire: StatusUnanswered, ActionClosure: StatusCancelledByClosure, ActionCancel: StatusCancelled,
	},
	StatusRescheduleProposed: {ActionAcceptProposal: StatusConfirmed, ActionCancel: StatusCancelled, ActionExpire: StatusCancelled},
	StatusConfirmed: {
		ActionClosure: StatusCancelledByClosure, ActionCancel: StatusCancelled, ActionFulfil: StatusFulfilled,
		ActionFail: StatusFailedStore, ActionNoShow: StatusNoShow,
	},
	StatusUnanswered: {ActionFulfil: StatusFulfilled, ActionFail: StatusFailedStore},
	StatusNoShow:     {ActionFulfil: StatusFulfilled},
}

func Next(status string, action Action) (string, error) {
	next, found := transitions[status][action]
	if !found {
		return status, ErrNotAllowed
	}
	return next, nil
}

func MinutesOf(at time.Time, zone *time.Location) int {
	local := at.In(zone)
	return local.Hour()*minutesPerHour + local.Minute()
}
