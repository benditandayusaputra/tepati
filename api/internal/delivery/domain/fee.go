package domain

import (
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	ReasonStoreClosed = "STORE_CLOSED"
	ReasonRefused     = "REFUSED_CONFIRMED_PLAN"

	FailedRecorded = "RECORDED"
	FailedDisputed = "DISPUTED"
	FailedCharged  = "CHARGED"
	FailedWaived   = "WAIVED"

	KindPlanned     = "PLANNED"
	KindEmergency   = "EMERGENCY"
	KindForceMajeur = "FORCE_MAJEURE"

	TimelinessOnTime     = "ON_TIME"
	TimelinessLate       = "LATE"
	TimelinessAfterStart = "AFTER_START"

	MonthlyFeeLimit     = 4
	RejectWindow        = 72 * time.Hour
	ChargeFallbackDelay = 7 * 24 * time.Hour
)

var ErrClosureAnnounced = kernel.Rule("FAILED_DELIVERY_NOT_ALLOWED")

type ClosureState struct {
	Kind        string
	Timeliness  string
	AnnouncedAt time.Time
}

type FeeInput struct {
	Reason         string
	Closure        *ClosureState
	InTransitSince *time.Time
}

func FeeApplies(input FeeInput) (bool, error) {
	if input.Reason == ReasonRefused || input.Closure == nil {
		return true, nil
	}
	closure := *input.Closure
	if closure.Kind == KindForceMajeur {
		return false, nil
	}
	switch closure.Timeliness {
	case TimelinessOnTime:
		return false, ErrClosureAnnounced
	case TimelinessLate:
		if input.InTransitSince == nil || !closure.AnnouncedAt.After(*input.InTransitSince) {
			return false, ErrClosureAnnounced
		}
		return closure.Kind == KindPlanned, nil
	default:
		return true, nil
	}
}

func FeeFor(isChargeable bool, chargedThisMonth int, fee int64) int64 {
	if !isChargeable || chargedThisMonth >= MonthlyFeeLimit {
		return 0
	}
	return fee
}

func MonthOf(at time.Time, zone *time.Location) Window {
	local := at.In(zone)
	start := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, zone)
	return Window{Start: start, End: start.AddDate(0, 1, 0)}
}
