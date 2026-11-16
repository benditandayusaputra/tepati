package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

type ClosureKind string

const (
	ClosurePlanned      ClosureKind = "PLANNED"
	ClosureEmergency    ClosureKind = "EMERGENCY"
	ClosureForceMajeure ClosureKind = "FORCE_MAJEURE"
)

func (k ClosureKind) IsKnown() bool {
	return k == ClosurePlanned || k == ClosureEmergency || k == ClosureForceMajeure
}

func (k ClosureKind) RequiresReason() bool {
	return k == ClosureEmergency || k == ClosureForceMajeure
}

const (
	minReasonLength = 3
	maxReasonLength = 200
	maxClosureDays  = 400
)

type ClosureInput struct {
	Kind        ClosureKind
	StartsAt    time.Time
	EndsAt      time.Time
	Reason      string
	PickupUntil *time.Time
}

func NormalizeClosure(input ClosureInput, now time.Time, zone *time.Location) (ClosureInput, []FieldError) {
	input.Reason = strings.TrimSpace(input.Reason)
	errors := []FieldError{}
	if !input.Kind.IsKnown() {
		errors = append(errors, FieldError{"kind", "OPTION_UNKNOWN"})
	}
	if !isValidClosureRange(input, now, zone) {
		errors = append(errors, FieldError{"ends_at", "CLOSURE_RANGE_INVALID"})
	}
	if !isValidReason(input.Kind, input.Reason) {
		errors = append(errors, FieldError{"reason", "CLOSURE_REASON_REQUIRED"})
	}
	if input.PickupUntil != nil && (input.PickupUntil.Before(now) || input.PickupUntil.After(input.EndsAt)) {
		errors = append(errors, FieldError{"pickup_until", "PICKUP_OUTSIDE_RANGE"})
	}
	return input, errors
}

func isValidClosureRange(input ClosureInput, now time.Time, zone *time.Location) bool {
	return input.EndsAt.After(input.StartsAt) && input.EndsAt.After(now) &&
		!input.StartsAt.Before(StartOfDay(now, zone)) &&
		input.EndsAt.Sub(input.StartsAt) <= maxClosureDays*24*time.Hour
}

func isValidReason(kind ClosureKind, reason string) bool {
	length := utf8.RuneCountInString(reason)
	if length > maxReasonLength {
		return false
	}
	return !kind.RequiresReason() || length >= minReasonLength
}

type Closure struct {
	Kind     ClosureKind
	StartsAt time.Time
	EndsAt   time.Time
}

func (c Closure) Overlaps(start, end time.Time) bool {
	return c.StartsAt.Before(end) && c.EndsAt.After(start)
}

func IsOnlyShortening(original, replacement Closure) bool {
	return original.Kind == replacement.Kind &&
		!replacement.StartsAt.Before(original.StartsAt) && !replacement.EndsAt.After(original.EndsAt)
}

func HasStarted(closure Closure, now time.Time) bool {
	return !now.Before(closure.StartsAt)
}
