package domain

import "time"

const (
	WindowDays  = 30
	hoursPerDay = 24
)

type Period struct{ From, To time.Time }

func Window(today time.Time) Period {
	return Period{From: today.AddDate(0, 0, 1-WindowDays), To: today}
}

func DaysBetween(from, to time.Time) int64 {
	return int64(to.Sub(from).Hours()) / hoursPerDay
}

func (p Period) Bounds(zone *time.Location) (time.Time, time.Time) {
	return localMidnight(p.From, zone), localMidnight(p.To.AddDate(0, 0, 1), zone)
}

func localMidnight(date time.Time, zone *time.Location) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, zone)
}

func (p Period) Days() []time.Time {
	days := []time.Time{}
	for day := p.From; !day.After(p.To); day = day.AddDate(0, 0, 1) {
		days = append(days, day)
	}
	return days
}

type Day[T any] struct {
	Date  time.Time
	Value T
}

func FillDays[T any](period Period, rows []T, dateOf func(T) time.Time) []Day[T] {
	byDate := make(map[string]T, len(rows))
	for _, row := range rows {
		byDate[dateOf(row).Format(time.DateOnly)] = row
	}
	days := period.Days()
	filled := make([]Day[T], 0, len(days))
	for _, date := range days {
		filled = append(filled, Day[T]{Date: date, Value: byDate[date.Format(time.DateOnly)]})
	}
	return filled
}
