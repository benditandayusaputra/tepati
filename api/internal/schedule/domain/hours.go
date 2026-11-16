package domain

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	MinutesPerDay   = 24 * 60
	maxRangesPerDay = 2
	daysPerWeek     = 7
)

var (
	ErrNotFound       = errors.New("not found")
	ErrNotStore       = errors.New("only stores manage opening hours")
	ErrClosureStarted = errors.New("closure already started")
)

type FieldError struct {
	Field string
	Code  string
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed: %v", e.Fields)
}

type TimeRange struct {
	Start int
	End   int
}

func (r TimeRange) contains(other TimeRange) bool {
	return other.Start >= r.Start && other.End <= r.End
}

type DayHours struct {
	Weekday   time.Weekday
	Open      []TimeRange
	Receiving []TimeRange
}

func (d DayHours) IsClosed() bool {
	return len(d.Open) == 0
}

func (d DayHours) EffectiveReceiving() []TimeRange {
	if len(d.Receiving) == 0 {
		return d.Open
	}
	return d.Receiving
}

type WeeklyHours [daysPerWeek]DayHours

func (w WeeklyHours) On(weekday time.Weekday) DayHours {
	return w[weekday]
}

func ValidateWeeklyHours(days []DayHours) (WeeklyHours, []FieldError) {
	var weekly WeeklyHours
	for weekday := range daysPerWeek {
		weekly[weekday] = DayHours{Weekday: time.Weekday(weekday), Open: []TimeRange{}, Receiving: []TimeRange{}}
	}
	errors := []FieldError{}
	seen := map[time.Weekday]bool{}
	for _, day := range days {
		field := fmt.Sprintf("days.%d", day.Weekday)
		if day.Weekday < time.Sunday || day.Weekday > time.Saturday || seen[day.Weekday] {
			errors = append(errors, FieldError{field, "OPTION_UNKNOWN"})
			continue
		}
		seen[day.Weekday] = true
		errors = append(errors, validateDay(field, day)...)
		weekly[day.Weekday] = DayHours{Weekday: day.Weekday, Open: sortedCopy(day.Open), Receiving: sortedCopy(day.Receiving)}
	}
	return weekly, errors
}

func validateDay(field string, day DayHours) []FieldError {
	errors := []FieldError{}
	for name, ranges := range map[string][]TimeRange{"open": day.Open, "receiving": day.Receiving} {
		if len(ranges) > maxRangesPerDay {
			errors = append(errors, FieldError{field + "." + name, "HOURS_TOO_MANY"})
		}
		if !areValidRanges(ranges) {
			errors = append(errors, FieldError{field + "." + name, "HOURS_RANGE_INVALID"})
		}
	}
	if !isEachWithin(day.Receiving, day.Open) {
		errors = append(errors, FieldError{field + ".receiving", "RECEIVING_OUTSIDE_OPEN"})
	}
	return errors
}

func areValidRanges(ranges []TimeRange) bool {
	sorted := sortedCopy(ranges)
	for index, current := range sorted {
		if current.Start < 0 || current.End > MinutesPerDay || current.Start >= current.End {
			return false
		}
		if index > 0 && current.Start < sorted[index-1].End {
			return false
		}
	}
	return true
}

func isEachWithin(inner, outer []TimeRange) bool {
	for _, candidate := range inner {
		if !slices.ContainsFunc(outer, func(container TimeRange) bool { return container.contains(candidate) }) {
			return false
		}
	}
	return true
}

func sortedCopy(ranges []TimeRange) []TimeRange {
	sorted := slices.Clone(ranges)
	if sorted == nil {
		sorted = []TimeRange{}
	}
	slices.SortFunc(sorted, func(a, b TimeRange) int { return a.Start - b.Start })
	return sorted
}

func HoursEffectiveFrom(now time.Time, zone *time.Location) time.Time {
	return StartOfDay(now, zone).AddDate(0, 0, 1)
}

func StartOfDay(at time.Time, zone *time.Location) time.Time {
	local := at.In(zone)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone)
}

func At(day time.Time, minute int) time.Time {
	return day.Add(time.Duration(minute) * time.Minute)
}
