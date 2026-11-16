package domain

import (
	"testing"
	"time"
)

func on(day int) *time.Time {
	at := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
	return &at
}

func TestBR_STK_04_BatchStatusThresholds(t *testing.T) {
	today := *on(10)
	two, thirty := 2, 30
	cases := []struct {
		name      string
		expiry    *time.Time
		shelfLife *int
		want      string
	}{
		{"tanpa tanggal aman", nil, &thirty, StatusSafe},
		{"lewat kedaluwarsa", on(9), &thirty, StatusExpired},
		{"tujuh hari lagi mendekati", on(17), &thirty, StatusNearExpiry},
		{"delapan hari lagi aman", on(18), &thirty, StatusSafe},
		{"masa simpan pendek satu hari lagi mendekati", on(11), &two, StatusNearExpiry},
		{"masa simpan pendek dua hari lagi aman", on(12), &two, StatusSafe},
		{"hari ini kedaluwarsa masih mendekati", on(10), &two, StatusNearExpiry},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := BatchStatus(tc.expiry, tc.shelfLife, today); got != tc.want {
				t.Fatalf("status = %s, want %s", got, tc.want)
			}
		})
	}
	if got := AgeDays(time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC), today); got != 3 {
		t.Fatalf("age = %d", got)
	}
}
