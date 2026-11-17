package domain

import (
	"errors"
	"testing"
	"time"
)

var wib = time.FixedZone("WIB", 7*60*60)

func at(day, hour, minute int) time.Time {
	return time.Date(2026, 12, day, hour, minute, 0, 0, wib)
}

func openDay() Day {
	return Day{Receiving: []Window{{Start: at(9, 6, 0), End: at(9, 9, 0)}}}
}

func TestBR_ANT_01_02_RequestValidation(t *testing.T) {
	cases := []struct {
		name   string
		window Window
		now    time.Time
		day    Day
		want   error
	}{
		{"jendela sah di jam terima", Window{at(9, 6, 30), at(9, 7, 30)}, at(8, 10, 0), openDay(), nil},
		{"EC-93 diajukan 40 menit sebelum jendela", Window{at(9, 6, 30), at(9, 7, 30)}, at(9, 5, 50), openDay(), ErrTooSoon},
		{"di luar jam terima", Window{at(9, 8, 30), at(9, 9, 30)}, at(8, 10, 0), openDay(), ErrOutsideHours},
		{"hari tutup", Window{at(9, 6, 30), at(9, 7, 30)}, at(8, 10, 0), Day{IsClosed: true}, ErrStoreClosed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateRequest(tc.window, tc.now, tc.day); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestFR_ANT_02_WindowBetweenThirtyMinutesAndFourHours(t *testing.T) {
	short := Window{at(9, 6, 30), at(9, 6, 50)}
	if err := ValidateRequest(short, at(8, 10, 0), openDay()); err == nil {
		t.Fatal("20 minute window should be rejected")
	}
}

func TestBR_ANT_02_AnswerDeadline(t *testing.T) {
	window := Window{at(9, 6, 30), at(9, 7, 30)}
	cutoff := Cutoff{DaysBefore: 1, Minute: 17 * 60}
	if got := AnswerBy(at(8, 10, 0), window, cutoff, wib); !got.Equal(at(8, 17, 0)) {
		t.Fatalf("before cutoff answer by = %v, want H-1 17.00", got)
	}
	if got := AnswerBy(at(8, 20, 0), window, cutoff, wib); !got.Equal(at(9, 5, 30)) {
		t.Fatalf("after cutoff answer by = %v, want 60 minutes before window", got)
	}
}

func TestBR_ANT_PlanStateMachineOfSection11A(t *testing.T) {
	valid := []struct {
		from   string
		action Action
		want   string
	}{
		{StatusRequested, ActionConfirm, StatusConfirmed},
		{StatusRequested, ActionPropose, StatusRescheduleProposed},
		{StatusRescheduleProposed, ActionAcceptProposal, StatusConfirmed},
		{StatusRescheduleProposed, ActionCancel, StatusCancelled},
		{StatusRequested, ActionDecline, StatusDeclined},
		{StatusRequested, ActionExpire, StatusUnanswered},
		{StatusRequested, ActionClosure, StatusCancelledByClosure},
		{StatusConfirmed, ActionClosure, StatusCancelledByClosure},
		{StatusConfirmed, ActionCancel, StatusCancelled},
		{StatusConfirmed, ActionFulfil, StatusFulfilled},
		{StatusConfirmed, ActionFail, StatusFailedStore},
		{StatusConfirmed, ActionNoShow, StatusNoShow},
		{StatusUnanswered, ActionFulfil, StatusFulfilled},
		{StatusUnanswered, ActionFail, StatusFailedStore},
		{StatusNoShow, ActionFulfil, StatusFulfilled},
	}
	for _, tc := range valid {
		if got, err := Next(tc.from, tc.action); err != nil || got != tc.want {
			t.Errorf("%s + %s = %s, %v, want %s", tc.from, tc.action, got, err, tc.want)
		}
	}
	invalid := [][2]string{{StatusDeclined, string(ActionConfirm)}, {StatusFulfilled, string(ActionFail)}, {StatusCancelled, string(ActionFulfil)}}
	for _, tc := range invalid {
		if _, err := Next(tc[0], Action(tc[1])); !errors.Is(err, ErrNotAllowed) {
			t.Errorf("%s + %s should be rejected", tc[0], tc[1])
		}
	}
}

func TestBR_ANT_08_10_TimingRules(t *testing.T) {
	if CanMarkNoShow(at(9, 7, 30), at(9, 8, 20)) || !CanMarkNoShow(at(9, 7, 30), at(9, 8, 30)) {
		t.Fatal("no show only 60 minutes after window ends")
	}
	if !IsShortNotice(at(9, 5, 0), at(9, 6, 30)) || IsShortNotice(at(9, 4, 0), at(9, 6, 30)) {
		t.Fatal("short notice is under two hours before window")
	}
}
