package domain

import (
	"testing"
	"time"
)

func TestBR_JDW_01_WeeklyHoursValidation(t *testing.T) {
	cases := []struct {
		name  string
		day   DayHours
		codes int
	}{
		{"dua rentang dengan jam terima", DayHours{Weekday: time.Monday, Open: []TimeRange{{hm(6, 0), hm(12, 0)}, {hm(15, 0), hm(21, 0)}}, Receiving: []TimeRange{{hm(6, 0), hm(9, 0)}}}, 0},
		{"tiga rentang", DayHours{Weekday: time.Monday, Open: []TimeRange{{60, 120}, {180, 240}, {300, 360}}}, 1},
		{"rentang beririsan", DayHours{Weekday: time.Monday, Open: []TimeRange{{hm(6, 0), hm(12, 0)}, {hm(11, 0), hm(21, 0)}}}, 1},
		{"selesai sebelum mulai", DayHours{Weekday: time.Monday, Open: []TimeRange{{hm(21, 0), hm(6, 0)}}}, 1},
		{"jam terima di luar jam buka", DayHours{Weekday: time.Monday, Open: []TimeRange{{hm(6, 0), hm(12, 0)}}, Receiving: []TimeRange{{hm(5, 0), hm(7, 0)}}}, 1},
		{"hari tutup", DayHours{Weekday: time.Sunday}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, errors := ValidateWeeklyHours([]DayHours{tc.day}); len(errors) != tc.codes {
				t.Fatalf("want %d errors, got %v", tc.codes, errors)
			}
		})
	}
}

func TestFR_JDW_02_ReceivingDefaultsToOpening(t *testing.T) {
	day := DayHours{Open: []TimeRange{{hm(6, 0), hm(12, 0)}}}
	if got := day.EffectiveReceiving(); len(got) != 1 || got[0] != day.Open[0] {
		t.Fatalf("want opening hours, got %v", got)
	}
}

func TestBR_JDW_02_NewHoursEffectiveTomorrowInStoreZone(t *testing.T) {
	jayapura := zone(t, "Asia/Jayapura")
	now := time.Date(2026, 12, 9, 16, 30, 0, 0, time.UTC)
	want := time.Date(2026, 12, 11, 0, 0, 0, 0, jayapura)
	if got := HoursEffectiveFrom(now, jayapura); !got.Equal(want) {
		t.Fatalf("16.30 UTC is already 10 Dec in WIT, want %v got %v", want, got)
	}
}

func TestBR_JDW_04_ClosureValidation(t *testing.T) {
	location := zone(t, "Asia/Jakarta")
	now := time.Date(2026, 12, 9, 5, 30, 0, 0, location)
	today := time.Date(2026, 12, 9, 0, 0, 0, 0, location)
	cases := []struct {
		name  string
		input ClosureInput
		codes int
	}{
		{"libur terjadwal tanpa alasan", ClosureInput{Kind: ClosurePlanned, StartsAt: today.AddDate(0, 0, 1), EndsAt: today.AddDate(0, 0, 2)}, 0},
		{"tutup darurat tanpa alasan", ClosureInput{Kind: ClosureEmergency, StartsAt: today, EndsAt: today.AddDate(0, 0, 1)}, 1},
		{"keadaan kahar beralasan", ClosureInput{Kind: ClosureForceMajeure, StartsAt: today, EndsAt: today.AddDate(0, 0, 1), Reason: "Banjir"}, 0},
		{"selesai sebelum mulai", ClosureInput{Kind: ClosurePlanned, StartsAt: today.AddDate(0, 0, 2), EndsAt: today.AddDate(0, 0, 1)}, 1},
		{"mulai kemarin", ClosureInput{Kind: ClosurePlanned, StartsAt: today.AddDate(0, 0, -1), EndsAt: today.AddDate(0, 0, 1)}, 1},
		{"jenis tidak dikenal", ClosureInput{Kind: "LIBUR", StartsAt: today, EndsAt: today.AddDate(0, 0, 1)}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, errors := NormalizeClosure(tc.input, now, location); len(errors) != tc.codes {
				t.Fatalf("want %d errors, got %v", tc.codes, errors)
			}
		})
	}
}

func TestBR_JDW_10_ShorteningKeepsTimeliness(t *testing.T) {
	start := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	original := Closure{Kind: ClosurePlanned, StartsAt: start, EndsAt: start.AddDate(0, 0, 3)}
	shorter := Closure{Kind: ClosurePlanned, StartsAt: start, EndsAt: start.AddDate(0, 0, 1)}
	longer := Closure{Kind: ClosurePlanned, StartsAt: start, EndsAt: start.AddDate(0, 0, 4)}
	if !IsOnlyShortening(original, shorter) || IsOnlyShortening(original, longer) {
		t.Fatal("unexpected shortening result")
	}
}

func TestFR_JDW_06_CalendarMarksClosedDays(t *testing.T) {
	location := zone(t, "Asia/Jakarta")
	hours := everyDay(TimeRange{hm(6, 0), hm(21, 0)})
	hours[time.Sunday] = DayHours{Weekday: time.Sunday}
	monday := time.Date(2026, 12, 7, 9, 0, 0, 0, location)
	wednesday := time.Date(2026, 12, 9, 0, 0, 0, 0, location)
	closures := []ClosureSpan{{Ref: "PT-1", Closure: Closure{Kind: ClosureEmergency, StartsAt: wednesday, EndsAt: wednesday.AddDate(0, 0, 1)}}}
	days := BuildCalendar(monday, location, func(time.Time) WeeklyHours { return hours }, closures)
	if len(days) != CalendarDays {
		t.Fatalf("want 14 days, got %d", len(days))
	}
	if days[0].IsClosedAllDay || !days[2].IsClosedAllDay || days[2].ClosureRefs[0] != "PT-1" || !days[6].IsClosedAllDay {
		t.Fatalf("unexpected calendar %+v", days[:7])
	}
}

func TestFR_JDW_08_PublicStatus(t *testing.T) {
	location := zone(t, "Asia/Jakarta")
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, location)
	open := DayHours{Open: []TimeRange{{hm(6, 0), hm(21, 0)}}}
	today := Closure{Kind: ClosureEmergency, StartsAt: now.Add(-time.Hour), EndsAt: time.Date(2026, 12, 9, 21, 0, 0, 0, location)}
	longer := Closure{Kind: ClosurePlanned, StartsAt: now.Add(-time.Hour), EndsAt: time.Date(2026, 12, 12, 0, 0, 0, 0, location)}
	if PublicStatus(now, location, open, nil).Kind != StatusOpen {
		t.Fatal("want open")
	}
	if PublicStatus(now, location, DayHours{}, nil).Kind != StatusClosedToday {
		t.Fatal("want closed today on weekly closed day")
	}
	if PublicStatus(now, location, open, []Closure{today}).Kind != StatusClosedToday {
		t.Fatal("want closed today")
	}
	status := PublicStatus(now, location, open, []Closure{longer})
	if status.Kind != StatusClosedUntil || status.ReopenOn.Day() != 12 {
		t.Fatalf("want closed until 12 Dec, got %+v", status)
	}
}
