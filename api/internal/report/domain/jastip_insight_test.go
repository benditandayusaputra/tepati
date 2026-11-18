package domain

import (
	"testing"
	"time"
)

var jastipNow = time.Date(2026, 11, 17, 3, 0, 0, 0, time.UTC)

func session(deadlineIn time.Duration, orders int64, isOpen bool) SessionProgress {
	return SessionProgress{
		ID: "sesi", Code: "SBY-1124", Title: "Titip oleh-oleh Surabaya", IsOpen: isOpen,
		OrderDeadline: jastipNow.Add(deadlineIn), OrderQuota: 20, Orders: orders,
	}
}

func TestINS_11_SessionClosingWithLowFillIsLow(t *testing.T) {
	cases := []struct {
		name    string
		session SessionProgress
		fires   bool
	}{
		{"tutup 10 jam lagi baru 4 dari 20", session(10*time.Hour, 4, true), true},
		{"setengah kuota tidak di bawah setengah", session(10*time.Hour, 10, true), false},
		{"tutup 30 jam lagi", session(30*time.Hour, 4, true), false},
		{"sesi tidak dibuka", session(10*time.Hour, 4, false), false},
		{"batas pesan sudah lewat", session(-time.Hour, 4, true), false},
	}
	for _, tc := range cases {
		insights := JastiperInsights([]SessionProgress{tc.session}, nil, jastipNow)
		if !tc.fires {
			if len(insights) != 0 {
				t.Errorf("%s: unexpected %+v", tc.name, insights)
			}
			continue
		}
		got := only(t, insights)
		if got.Code != CodeSessionClosing || got.Level != LevelLow || got.Units != 4 || got.Number != "SBY-1124" ||
			got.DueAt == nil || !got.DueAt.Equal(tc.session.OrderDeadline) || got.PartnershipID != "" {
			t.Errorf("%s: INS-11 = %+v", tc.name, got)
		}
	}
}

func TestINS_12_RefundDueWithinTwelveHoursIsHigh(t *testing.T) {
	cases := []struct {
		name  string
		dueIn time.Duration
		fires bool
	}{
		{"jatuh tempo 11 jam lagi", 11 * time.Hour, true},
		{"jatuh tempo 13 jam lagi", 13 * time.Hour, false},
		{"sudah lewat tempo", -time.Hour, true},
	}
	for _, tc := range cases {
		refund := RefundDue{OrderID: "pesanan", Number: "JP-202611-0003", BuyerName: "Dimas Saputra", Amount: 50000, DueAt: jastipNow.Add(tc.dueIn)}
		insights := JastiperInsights(nil, []RefundDue{refund}, jastipNow)
		if !tc.fires {
			if len(insights) != 0 {
				t.Errorf("%s: unexpected %+v", tc.name, insights)
			}
			continue
		}
		got := only(t, insights)
		if got.Code != CodeRefundDue || got.Level != LevelHigh || got.Amount != 50000 || got.PartnerName != "Dimas Saputra" ||
			got.DueAt == nil || !got.DueAt.Equal(refund.DueAt) {
			t.Errorf("%s: INS-12 = %+v", tc.name, got)
		}
	}
}
