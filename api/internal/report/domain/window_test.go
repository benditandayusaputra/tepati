package domain

import (
	"testing"
	"time"
)

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func TestBR_RPT_04_WindowCoversThirtyLocalDays(t *testing.T) {
	period := Window(date(2026, time.November, 17))
	if !period.From.Equal(date(2026, time.October, 19)) || !period.To.Equal(date(2026, time.November, 17)) {
		t.Fatalf("window = %v to %v", period.From, period.To)
	}
	cases := []struct {
		name     string
		from, to time.Time
		want     int64
	}{
		{"jendela tiga puluh hari", period.From, period.To, WindowDays - 1},
		{"melewati batas bulan", date(2026, time.October, 30), date(2026, time.November, 2), 3},
		{"tanggal yang sama", date(2026, time.November, 2), date(2026, time.November, 2), 0},
		{"tanggal sudah lewat negatif", date(2026, time.November, 4), date(2026, time.November, 2), -2},
	}
	for _, tc := range cases {
		if got := DaysBetween(tc.from, tc.to); got != tc.want {
			t.Errorf("%s: DaysBetween = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestBR_ORG_08_PeriodBoundsAreLocalMidnights(t *testing.T) {
	period := Window(date(2026, time.November, 17))
	cases := []struct {
		zone     string
		from, to time.Time
	}{
		{"Asia/Makassar", time.Date(2026, 10, 18, 16, 0, 0, 0, time.UTC), time.Date(2026, 11, 17, 16, 0, 0, 0, time.UTC)},
		{"Asia/Jakarta", time.Date(2026, 10, 18, 17, 0, 0, 0, time.UTC), time.Date(2026, 11, 17, 17, 0, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		zone, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		from, to := period.Bounds(zone)
		if !from.Equal(tc.from) || !to.Equal(tc.to) {
			t.Errorf("%s: bounds = %v to %v", tc.zone, from.UTC(), to.UTC())
		}
	}
}

type daySale struct {
	date  time.Time
	units int64
}

func TestFR_RPT_05_FillDaysZeroFillsThirtyDays(t *testing.T) {
	period := Window(date(2026, time.November, 17))
	wita, err := time.LoadLocation("Asia/Makassar")
	if err != nil {
		t.Fatal(err)
	}
	rows := []daySale{
		{date(2026, time.October, 19), 4},
		{time.Date(2026, 11, 17, 0, 0, 0, 0, wita), 7},
	}
	days := FillDays(period, rows, func(row daySale) time.Time { return row.date })
	if len(days) != WindowDays {
		t.Fatalf("len = %d, want %d", len(days), WindowDays)
	}
	if days[0].Value.units != 4 || days[WindowDays-1].Value.units != 7 {
		t.Fatalf("filled ends = %d and %d", days[0].Value.units, days[WindowDays-1].Value.units)
	}
	if !days[WindowDays-1].Date.Equal(period.To) {
		t.Fatalf("last date = %v, want %v", days[WindowDays-1].Date, period.To)
	}
	for index := 1; index < WindowDays-1; index++ {
		if days[index].Value.units != 0 || !days[index].Date.Equal(period.From.AddDate(0, 0, index)) {
			t.Fatalf("day %d = %+v", index, days[index])
		}
	}
}
