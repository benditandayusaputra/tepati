package domain

import "time"

type Timeliness string

const (
	TimelinessOnTime     Timeliness = "ON_TIME"
	TimelinessLate       Timeliness = "LATE"
	TimelinessAfterStart Timeliness = "AFTER_START"
	TimelinessNone       Timeliness = "NONE"
)

type NoticeCutoff struct {
	DaysBefore  int
	MinuteOfDay int
}

var DefaultNoticeCutoff = NoticeCutoff{DaysBefore: 1, MinuteOfDay: 17 * 60}

type TimelinessInput struct {
	AnnouncedAt time.Time
	Closure     Closure
	Zone        *time.Location
	Cutoff      NoticeCutoff
	Hours       WeeklyHours
}

func NoticeTimelinessOf(input TimelinessInput) Timeliness {
	firstOpening, hasOpening := FirstClosedOpening(input.Closure, input.Zone, input.Hours)
	firstDay := StartOfDay(input.Closure.StartsAt, input.Zone)
	if hasOpening {
		firstDay = StartOfDay(firstOpening, input.Zone)
	}
	if !input.AnnouncedAt.After(CutoffFor(firstDay, input.Cutoff)) {
		return TimelinessOnTime
	}
	if hasOpening && !input.AnnouncedAt.Before(firstOpening) {
		return TimelinessAfterStart
	}
	return TimelinessLate
}

func CutoffFor(firstClosedDay time.Time, cutoff NoticeCutoff) time.Time {
	return At(firstClosedDay.AddDate(0, 0, -cutoff.DaysBefore), cutoff.MinuteOfDay)
}

func FirstClosedOpening(closure Closure, zone *time.Location, hours WeeklyHours) (time.Time, bool) {
	lastDay := StartOfDay(closure.EndsAt, zone)
	for day := StartOfDay(closure.StartsAt, zone); !day.After(lastDay); day = day.AddDate(0, 0, 1) {
		for _, opening := range hours.On(day.Weekday()).Open {
			start, end := At(day, opening.Start), At(day, opening.End)
			if closure.Overlaps(start, end) {
				return latest(start, closure.StartsAt), true
			}
		}
	}
	return time.Time{}, false
}

func latest(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
