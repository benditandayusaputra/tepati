package domain

import (
	"errors"
	"testing"
	"time"
)

func TestBR_ANT_FailedDeliveryFeeTableOfSection11A(t *testing.T) {
	dispatched := at(9, 5, 0)
	afterDispatch := at(9, 5, 30)
	beforeDispatch := at(9, 4, 0)
	closure := func(kind, timeliness string, announced time.Time) *ClosureState {
		return &ClosureState{Kind: kind, Timeliness: timeliness, AnnouncedAt: announced}
	}
	cases := []struct {
		name    string
		input   FeeInput
		want    bool
		wantErr error
	}{
		{"tutup tanpa pengumuman", FeeInput{Reason: ReasonStoreClosed}, true, nil},
		{"pengumuman setelah jam buka", FeeInput{Reason: ReasonStoreClosed, Closure: closure(KindEmergency, TimelinessAfterStart, afterDispatch)}, true, nil},
		{"terlambat dan libur terjadwal setelah Surat Jalan", FeeInput{Reason: ReasonStoreClosed, Closure: closure(KindPlanned, TimelinessLate, afterDispatch), InTransitSince: &dispatched}, true, nil},
		{"terlambat dan darurat setelah Surat Jalan", FeeInput{Reason: ReasonStoreClosed, Closure: closure(KindEmergency, TimelinessLate, afterDispatch), InTransitSince: &dispatched}, false, nil},
		{"terlambat sebelum Surat Jalan tidak bisa dicatat", FeeInput{Reason: ReasonStoreClosed, Closure: closure(KindPlanned, TimelinessLate, beforeDispatch), InTransitSince: &dispatched}, false, ErrClosureAnnounced},
		{"tepat waktu tidak bisa dicatat", FeeInput{Reason: ReasonStoreClosed, Closure: closure(KindPlanned, TimelinessOnTime, beforeDispatch)}, false, ErrClosureAnnounced},
		{"keadaan kahar tanpa biaya", FeeInput{Reason: ReasonStoreClosed, Closure: closure(KindForceMajeur, TimelinessAfterStart, afterDispatch)}, false, nil},
		{"toko menolak rencana yang dikonfirmasi", FeeInput{Reason: ReasonRefused}, true, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := FeeApplies(tc.input)
			if got != tc.want || !errors.Is(err, tc.wantErr) {
				t.Fatalf("FeeApplies = %v, %v, want %v, %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestBR_ANT_07_FeeAtMostFourTimesPerMonth(t *testing.T) {
	if FeeFor(true, 3, 10000) != 10000 || FeeFor(true, 4, 10000) != 0 || FeeFor(false, 0, 10000) != 0 {
		t.Fatal("fee cap per month is wrong")
	}
	month := MonthOf(at(9, 6, 0), wib)
	if !month.Start.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, wib)) || !month.End.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, wib)) {
		t.Fatalf("month = %+v", month)
	}
}
