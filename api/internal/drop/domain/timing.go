package domain

import (
	"math"
	"time"
)

const (
	waybillLead       = 3 * time.Hour
	nearMeters        = 150
	midMeters         = 500
	earthRadiusMeters = 6371000
	BucketNear        = "NEAR"
	BucketMid         = "MID"
	BucketFar         = "FAR"
	BucketUnknown     = "UNKNOWN"
	maxWalkDays       = 60
	degreesHalfCircle = 180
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

type Point struct {
	Latitude  float64
	Longitude float64
}

func DistanceBucket(from, to *Point) string {
	if from == nil || to == nil {
		return BucketUnknown
	}
	meters := haversineMeters(*from, *to)
	switch {
	case meters <= nearMeters:
		return BucketNear
	case meters <= midMeters:
		return BucketMid
	}
	return BucketFar
}

func haversineMeters(a, b Point) float64 {
	toRadians := func(degrees float64) float64 { return degrees * math.Pi / degreesHalfCircle }
	latitudeDelta, longitudeDelta := toRadians(b.Latitude-a.Latitude), toRadians(b.Longitude-a.Longitude)
	sinLat, sinLng := math.Sin(latitudeDelta/2), math.Sin(longitudeDelta/2)
	h := sinLat*sinLat + math.Cos(toRadians(a.Latitude))*math.Cos(toRadians(b.Latitude))*sinLng*sinLng
	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(h))
}
