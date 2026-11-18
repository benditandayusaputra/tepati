package domain

import (
	"cmp"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	MaxRangeDays    = 366
	PresetToday     = "TODAY"
	PresetLast7     = "LAST_7"
	PresetLast30    = "LAST_30"
	PresetThisMonth = "THIS_MONTH"
	PresetLastMonth = "LAST_MONTH"
	lastWeekOffset  = 6
)

type RangeRequest struct{ Preset, From, To string }

var presets = map[string]func(today time.Time) Period{
	PresetToday:     func(today time.Time) Period { return Period{From: today, To: today} },
	PresetLast7:     func(today time.Time) Period { return Period{From: today.AddDate(0, 0, -lastWeekOffset), To: today} },
	PresetLast30:    Window,
	PresetThisMonth: func(today time.Time) Period { return Period{From: firstOfMonth(today), To: today} },
	PresetLastMonth: func(today time.Time) Period {
		first := firstOfMonth(today)
		return Period{From: first.AddDate(0, -1, 0), To: first.AddDate(0, 0, -1)}
	},
}

func (r RangeRequest) PeriodOn(today time.Time) (Period, error) {
	if r.From != "" || r.To != "" {
		return customPeriod(r.From, r.To)
	}
	period, found := presets[cmp.Or(r.Preset, PresetLast30)]
	if !found {
		return Period{}, kernel.Invalid("preset", "PRESET_UNKNOWN")
	}
	return period(today), nil
}

func customPeriod(fromText, toText string) (Period, error) {
	from, err := time.Parse(time.DateOnly, fromText)
	if err != nil {
		return Period{}, kernel.Invalid("from", "DATE_INVALID")
	}
	to, err := time.Parse(time.DateOnly, toText)
	if err != nil || to.Before(from) {
		return Period{}, kernel.Invalid("to", "DATE_INVALID")
	}
	if DaysBetween(from, to) >= MaxRangeDays {
		return Period{}, kernel.Invalid("to", "RANGE_TOO_LONG")
	}
	return Period{From: from, To: to}, nil
}

func firstOfMonth(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, day.Location())
}
