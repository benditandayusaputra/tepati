package domain

import "time"

const CalendarDays = 14

type CalendarDay struct {
	Date           time.Time
	Hours          DayHours
	ClosureRefs    []string
	IsClosedAllDay bool
}

type ClosureSpan struct {
	Ref string
	Closure
}

func BuildCalendar(from time.Time, zone *time.Location, hoursFor func(time.Time) WeeklyHours, closures []ClosureSpan) []CalendarDay {
	days := make([]CalendarDay, 0, CalendarDays)
	first := StartOfDay(from, zone)
	for offset := range CalendarDays {
		day := first.AddDate(0, 0, offset)
		hours := hoursFor(day).On(day.Weekday())
		refs, covered := closuresOn(day, hours, closures)
		days = append(days, CalendarDay{Date: day, Hours: hours, ClosureRefs: refs, IsClosedAllDay: hours.IsClosed() || covered})
	}
	return days
}

func closuresOn(day time.Time, hours DayHours, closures []ClosureSpan) ([]string, bool) {
	refs := []string{}
	next := day.AddDate(0, 0, 1)
	for _, span := range closures {
		if span.Overlaps(day, next) {
			refs = append(refs, span.Ref)
		}
	}
	return refs, len(refs) > 0 && openingsCovered(day, hours, closures)
}

func openingsCovered(day time.Time, hours DayHours, closures []ClosureSpan) bool {
	for _, opening := range hours.Open {
		start, end := At(day, opening.Start), At(day, opening.End)
		if !isCoveredBySingle(start, end, closures) {
			return false
		}
	}
	return true
}

func isCoveredBySingle(start, end time.Time, closures []ClosureSpan) bool {
	for _, span := range closures {
		if !span.StartsAt.After(start) && !span.EndsAt.Before(end) {
			return true
		}
	}
	return false
}

type StatusKind string

const (
	StatusOpen        StatusKind = "OPEN"
	StatusClosedToday StatusKind = "CLOSED_TODAY"
	StatusClosedUntil StatusKind = "CLOSED_UNTIL"
)

type StoreStatus struct {
	Kind     StatusKind
	ReopenOn *time.Time
}

func PublicStatus(now time.Time, zone *time.Location, today DayHours, closures []Closure) StoreStatus {
	endOfToday := StartOfDay(now, zone).AddDate(0, 0, 1)
	for _, closure := range closures {
		if !closure.Overlaps(now, now.Add(time.Nanosecond)) {
			continue
		}
		if closure.EndsAt.After(endOfToday) {
			reopen := StartOfDay(closure.EndsAt, zone)
			return StoreStatus{Kind: StatusClosedUntil, ReopenOn: &reopen}
		}
		return StoreStatus{Kind: StatusClosedToday}
	}
	if today.IsClosed() {
		return StoreStatus{Kind: StatusClosedToday}
	}
	return StoreStatus{Kind: StatusOpen}
}
