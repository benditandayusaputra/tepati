package domain

import (
	"testing"
	"time"
)

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return location
}

func everyDay(open ...TimeRange) WeeklyHours {
	var weekly WeeklyHours
	for weekday := range 7 {
		weekly[weekday] = DayHours{Weekday: time.Weekday(weekday), Open: open}
	}
	return weekly
}

func hm(hour, minute int) int {
	return hour*60 + minute
}

func TestBR_JDW_03_TimelinessAtBoundariesPerZone(t *testing.T) {
	hours := everyDay(TimeRange{hm(6, 0), hm(21, 0)})
	for _, name := range []string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"} {
		location := zone(t, name)
		thursday := time.Date(2026, 12, 10, 0, 0, 0, 0, location)
		closure := Closure{Kind: ClosurePlanned, StartsAt: thursday, EndsAt: thursday.AddDate(0, 0, 1)}
		cases := []struct {
			label       string
			announcedAt time.Time
			want        Timeliness
		}{
			{"Rabu 16.00", time.Date(2026, 12, 9, 16, 0, 0, 0, location), TimelinessOnTime},
			{"tepat di batas Rabu 17.00", time.Date(2026, 12, 9, 17, 0, 0, 0, location), TimelinessOnTime},
			{"satu detik setelah batas", time.Date(2026, 12, 9, 17, 0, 1, 0, location), TimelinessLate},
			{"Kamis 05.59 sebelum buka", time.Date(2026, 12, 10, 5, 59, 0, 0, location), TimelinessLate},
			{"Kamis 06.00 tepat buka", time.Date(2026, 12, 10, 6, 0, 0, 0, location), TimelinessAfterStart},
		}
		for _, tc := range cases {
			got := NoticeTimelinessOf(TimelinessInput{AnnouncedAt: tc.announcedAt, Closure: closure, Zone: location, Cutoff: DefaultNoticeCutoff, Hours: hours})
			if got != tc.want {
				t.Errorf("%s %s: want %s, got %s", name, tc.label, tc.want, got)
			}
		}
	}
}

func TestBR_JDW_03_CutoffIsInStoreZoneNotServerZone(t *testing.T) {
	jayapura := zone(t, "Asia/Jayapura")
	thursday := time.Date(2026, 12, 10, 0, 0, 0, 0, jayapura)
	closure := Closure{Kind: ClosurePlanned, StartsAt: thursday, EndsAt: thursday.AddDate(0, 0, 1)}
	announced := time.Date(2026, 12, 9, 16, 0, 0, 0, zone(t, "Asia/Jakarta"))
	got := NoticeTimelinessOf(TimelinessInput{AnnouncedAt: announced, Closure: closure, Zone: jayapura, Cutoff: DefaultNoticeCutoff, Hours: everyDay(TimeRange{hm(6, 0), hm(21, 0)})})
	if got != TimelinessLate {
		t.Fatalf("16.00 WIB is 18.00 WIT, after the 17.00 WIT cutoff; got %s", got)
	}
}

func TestBR_JDW_03_TwoDaysBeforeCutoff(t *testing.T) {
	location := zone(t, "Asia/Jakarta")
	thursday := time.Date(2026, 12, 10, 0, 0, 0, 0, location)
	closure := Closure{Kind: ClosurePlanned, StartsAt: thursday, EndsAt: thursday.AddDate(0, 0, 1)}
	cutoff := NoticeCutoff{DaysBefore: 2, MinuteOfDay: hm(17, 0)}
	hours := everyDay(TimeRange{hm(6, 0), hm(21, 0)})
	cases := map[time.Time]Timeliness{
		time.Date(2026, 12, 8, 17, 0, 0, 0, location): TimelinessOnTime,
		time.Date(2026, 12, 8, 17, 0, 1, 0, location): TimelinessLate,
	}
	for announced, want := range cases {
		if got := NoticeTimelinessOf(TimelinessInput{AnnouncedAt: announced, Closure: closure, Zone: location, Cutoff: cutoff, Hours: hours}); got != want {
			t.Errorf("%v: want %s, got %s", announced, want, got)
		}
	}
}

func TestBR_JDW_03_EmergencyBeforeOpeningIsLate(t *testing.T) {
	location := zone(t, "Asia/Jakarta")
	today := time.Date(2026, 12, 9, 0, 0, 0, 0, location)
	closure := Closure{Kind: ClosureEmergency, StartsAt: today, EndsAt: today.AddDate(0, 0, 1)}
	announced := time.Date(2026, 12, 9, 5, 30, 0, 0, location)
	if got := NoticeTimelinessOf(TimelinessInput{AnnouncedAt: announced, Closure: closure, Zone: location, Cutoff: DefaultNoticeCutoff, Hours: everyDay(TimeRange{hm(6, 0), hm(21, 0)})}); got != TimelinessLate {
		t.Fatalf("want LATE for 05.30 emergency before 06.00 opening, got %s", got)
	}
}

func TestBR_JDW_03_PartialDayClosureAfterOpeningStillLate(t *testing.T) {
	location := zone(t, "Asia/Makassar")
	closure := Closure{Kind: ClosureEmergency, StartsAt: time.Date(2026, 12, 9, 13, 0, 0, 0, location), EndsAt: time.Date(2026, 12, 9, 17, 0, 0, 0, location)}
	hours := everyDay(TimeRange{hm(6, 0), hm(12, 0)}, TimeRange{hm(15, 0), hm(21, 0)})
	announced := time.Date(2026, 12, 9, 14, 0, 0, 0, location)
	if got := NoticeTimelinessOf(TimelinessInput{AnnouncedAt: announced, Closure: closure, Zone: location, Cutoff: DefaultNoticeCutoff, Hours: hours}); got != TimelinessLate {
		t.Fatalf("closed part starts with the 15.00 opening, so 14.00 is LATE; got %s", got)
	}
}

func TestBR_JDW_03_FirstClosedDaySkipsWeeklyClosedDay(t *testing.T) {
	location := zone(t, "Asia/Jakarta")
	hours := everyDay(TimeRange{hm(6, 0), hm(21, 0)})
	hours[time.Sunday] = DayHours{Weekday: time.Sunday}
	sunday := time.Date(2026, 12, 13, 0, 0, 0, 0, location)
	closure := Closure{Kind: ClosurePlanned, StartsAt: sunday, EndsAt: sunday.AddDate(0, 0, 2)}
	announced := time.Date(2026, 12, 13, 16, 0, 0, 0, location)
	if got := NoticeTimelinessOf(TimelinessInput{AnnouncedAt: announced, Closure: closure, Zone: location, Cutoff: DefaultNoticeCutoff, Hours: hours}); got != TimelinessOnTime {
		t.Fatalf("first closed opening is Monday, cutoff Sunday 17.00; got %s", got)
	}
}
