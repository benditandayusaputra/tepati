package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

func TestFR_RPT_11_PresetsResolveFromLocalToday(t *testing.T) {
	today := date(2026, time.November, 17)
	cases := []struct {
		name     string
		preset   string
		today    time.Time
		from, to time.Time
	}{
		{"hari ini", PresetToday, today, today, today},
		{"tujuh hari", PresetLast7, today, date(2026, time.November, 11), today},
		{"tiga puluh hari sama dengan jendela dasbor", PresetLast30, today, Window(today).From, today},
		{"bulan ini", PresetThisMonth, today, date(2026, time.November, 1), today},
		{"bulan lalu", PresetLastMonth, today, date(2026, time.October, 1), date(2026, time.October, 31)},
		{"bulan lalu melewati tahun", PresetLastMonth, date(2027, time.January, 5), date(2026, time.December, 1), date(2026, time.December, 31)},
		{"bulan ini pada tanggal satu", PresetThisMonth, date(2026, time.December, 1), date(2026, time.December, 1), date(2026, time.December, 1)},
		{"tanpa pilihan berarti tiga puluh hari", "", today, Window(today).From, today},
	}
	for _, tc := range cases {
		period, err := RangeRequest{Preset: tc.preset}.PeriodOn(tc.today)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if !period.From.Equal(tc.from) || !period.To.Equal(tc.to) {
			t.Errorf("%s: period = %v to %v", tc.name, period.From, period.To)
		}
	}
}

func TestBR_RPT_04_CustomRangeAtMost366Days(t *testing.T) {
	today := date(2026, time.November, 17)
	cases := []struct {
		name               string
		request            RangeRequest
		wantField, wantErr string
	}{
		{"tepat 366 hari", RangeRequest{From: "2025-11-17", To: "2026-11-17"}, "", ""},
		{"367 hari ditolak", RangeRequest{From: "2025-11-16", To: "2026-11-17"}, "to", "RANGE_TOO_LONG"},
		{"tahun kabisat 366 hari", RangeRequest{From: "2028-01-01", To: "2028-12-31"}, "", ""},
		{"sampai sebelum dari", RangeRequest{From: "2026-11-17", To: "2026-11-16"}, "to", "DATE_INVALID"},
		{"dari bukan tanggal", RangeRequest{From: "abc", To: "2026-11-16"}, "from", "DATE_INVALID"},
		{"hanya dari", RangeRequest{From: "2026-11-01"}, "to", "DATE_INVALID"},
		{"rentang tidak dikenal", RangeRequest{Preset: "YEAR"}, "preset", "PRESET_UNKNOWN"},
		{"tanggal mengalahkan pilihan", RangeRequest{Preset: "YEAR", From: "2026-11-01", To: "2026-11-02"}, "", ""},
	}
	for _, tc := range cases {
		_, err := tc.request.PeriodOn(today)
		if tc.wantErr == "" {
			if err != nil {
				t.Errorf("%s: unexpected %v", tc.name, err)
			}
			continue
		}
		var validation kernel.ValidationError
		if !errors.As(err, &validation) || validation.Fields[0] != (kernel.FieldError{Field: tc.wantField, Code: tc.wantErr}) {
			t.Errorf("%s: err = %v", tc.name, err)
		}
	}
}
