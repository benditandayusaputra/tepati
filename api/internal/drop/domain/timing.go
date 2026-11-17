package domain

import (
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	waybillLead   = 3 * time.Hour
	BucketUnknown = kernel.BucketUnknown
	maxWalkDays   = 60
)

type Day struct {
	Date      time.Time
	IsClosed  bool
	Open      []Window
	Receiving []Window
}

type Window struct {
	Start time.Time
	End   time.Time
}

func (d Day) contains(windows []Window, at time.Time) bool {
	for _, window := range windows {
		if !at.Before(window.Start) && at.Before(window.End) {
			return true
		}
	}
	return false
}

func (d Day) IsOpenAt(at time.Time) bool {
	return !d.IsClosed && d.contains(d.Open, at)
}

func (d Day) IsReceivingAt(at time.Time) bool {
	return !d.IsClosed && d.contains(d.Receiving, at)
}

func DeadlineSkippingClosed(start time.Time, span time.Duration, zone *time.Location, isClosed func(day time.Time) bool) time.Time {
	cursor, remaining := start, span
	for walked := 0; remaining > 0 && walked < maxWalkDays; walked++ {
		local := cursor.In(zone)
		dayStart := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone)
		nextDay := dayStart.AddDate(0, 0, 1)
		if isClosed(dayStart) {
			cursor = nextDay
			continue
		}
		chunk := min(remaining, nextDay.Sub(cursor))
		cursor, remaining = cursor.Add(chunk), remaining-chunk
	}
	return cursor.Add(remaining)
}

type WaybillCheck struct {
	Allowed      bool
	IsClosed     bool
	EarliestAt   time.Time
	IsOutsideWin bool
}

func CheckWaybill(now time.Time, today Day) WaybillCheck {
	if today.IsClosed || len(today.Receiving) == 0 {
		return WaybillCheck{IsClosed: true}
	}
	earliest := today.Receiving[0].Start.Add(-waybillLead)
	if now.Before(earliest) {
		return WaybillCheck{EarliestAt: earliest}
	}
	return WaybillCheck{Allowed: true, EarliestAt: earliest, IsOutsideWin: !today.IsReceivingAt(now)}
}
