package domain

import (
	"testing"
	"time"
)

func akSevenOven() Asset {
	return Asset{Account: "1503", Cost: 6_000_000, UsefulMonths: 48, Method: MethodStraightLine, AcquiredOn: time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)}
}

func TestAK_7_ScheduleStatusFromPostedMonths(t *testing.T) {
	rows := ScheduleOf(ScheduleInput{
		Asset: akSevenOven(), PostedMonths: []time.Time{monthOf(2026, time.November), monthOf(2027, time.January)},
		CurrentMonth: monthOf(2027, time.February),
	})
	if len(rows) != 48 {
		t.Fatalf("rows = %d", len(rows))
	}
	want := []string{ScheduleStatusPosted, ScheduleStatusUnposted, ScheduleStatusPosted, ScheduleStatusUnposted, ScheduleStatusPlanned}
	for index, status := range want {
		if rows[index].Status != status {
			t.Errorf("row %d = %s, want %s", index, rows[index].Status, status)
		}
	}
	if rows[1].Charge != 125_000 || rows[1].Accumulated != 250_000 || rows[1].BookValue != 5_750_000 {
		t.Fatalf("december = %+v", rows[1])
	}
	if rows[47].BookValue != 0 || rows[47].Accumulated != 6_000_000 {
		t.Fatalf("last = %+v", rows[47])
	}
}

func TestBR_AKT_26_AND_EC_105_ScheduleStopsBeforeDisposalMonth(t *testing.T) {
	disposed := time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC)
	rows := ScheduleOf(ScheduleInput{Asset: akSevenOven(), DisposedOn: &disposed, CurrentMonth: monthOf(2027, time.March)})
	if len(rows) != 3 || !rows[2].Month.Equal(monthOf(2027, time.January)) {
		t.Fatalf("rows = %+v", rows)
	}
	if got := AccumulatedAt(akSevenOven(), &disposed, monthOf(2027, time.June)); got != 375_000 {
		t.Fatalf("accumulated after disposal = %d", got)
	}
	if got := AccumulatedAt(akSevenOven(), nil, monthOf(2026, time.December)); got != 250_000 {
		t.Fatalf("accumulated held = %d", got)
	}
}

func TestBR_AKT_25_LandHasNoSchedule(t *testing.T) {
	land := Asset{Account: Land, Cost: 50_000_000, AcquiredOn: monthOf(2026, time.November)}
	if rows := ScheduleOf(ScheduleInput{Asset: land, CurrentMonth: monthOf(2026, time.December)}); len(rows) != 0 || rows == nil {
		t.Fatalf("land rows = %v", rows)
	}
	if IsChargedIn(land, nil, monthOf(2026, time.November)) {
		t.Fatal("land must never be charged")
	}
}

func TestBR_AKT_26_IsChargedInStopsAtDisposalMonth(t *testing.T) {
	disposed := time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC)
	cases := map[time.Time]bool{
		monthOf(2026, time.October):  false,
		monthOf(2026, time.November): true,
		monthOf(2026, time.December): true,
		monthOf(2027, time.January):  false,
	}
	for month, want := range cases {
		if got := IsChargedIn(akSevenOven(), &disposed, month); got != want {
			t.Errorf("%s = %v, want %v", month.Format("2006-01"), got, want)
		}
	}
}
