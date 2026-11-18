package domain

import (
	"testing"
	"time"
)

const (
	partnershipID = "kemitraan"
	productID     = "roti"
)

func soldTwoADay() Runway {
	return Runway{PartnershipID: partnershipID, ProductID: productID, Remaining: 40, RecentlySold: 28, AgeDays: 30}
}

func endingSoldTwoADay() Runway {
	runway := soldTwoADay()
	runway.IsEnding = true
	return runway
}

func nearExpiry(remaining, daysToExpiry int64) Batch {
	return Batch{ID: "batch", PartnershipID: partnershipID, ProductID: productID, ProductName: "Roti Manis", PartnerName: "Warung Bu Sri", Remaining: remaining, IsNearExpiry: true, DaysToExpiry: daysToExpiry}
}

func only(t *testing.T, insights []Insight) Insight {
	t.Helper()
	if len(insights) != 1 {
		t.Fatalf("insights = %+v, want exactly one", insights)
	}
	return insights[0]
}

func TestINS_01_ExpiredBatchIsHigh(t *testing.T) {
	batch := Batch{ID: "batch", PartnershipID: partnershipID, ProductID: productID, Remaining: 4, IsExpired: true, DaysToExpiry: -2}
	got := only(t, StockInsights([]Batch{batch}, nil))
	if got.Code != CodeExpired || got.Level != LevelHigh || got.Units != 4 || got.Days != 2 || got.SubjectID != "batch" {
		t.Fatalf("INS-01 = %+v", got)
	}
}

func TestINS_02_NearExpiryLevelFollowsUnsoldForecast(t *testing.T) {
	cases := []struct {
		name         string
		remaining    int64
		daysToExpiry int64
		runways      []Runway
		want         string
	}{
		{"sisa 10 dua hari lagi tidak habis", 10, 2, []Runway{soldTwoADay()}, LevelHigh},
		{"sisa 3 dua hari lagi habis", 3, 2, []Runway{soldTwoADay()}, LevelMedium},
		{"sisa 6 dua hari lagi pas habis", 6, 2, []Runway{soldTwoADay()}, LevelMedium},
		{"sisa 1 kedaluwarsa hari ini masih laku", 1, 0, []Runway{soldTwoADay()}, LevelMedium},
		{"sisa 3 kedaluwarsa hari ini tidak habis", 3, 0, []Runway{soldTwoADay()}, LevelHigh},
		{"tanpa penjualan tercatat", 3, 2, nil, LevelHigh},
		{"kemitraan berakhir tetap memakai laju jual", 3, 2, []Runway{endingSoldTwoADay()}, LevelMedium},
	}
	for _, tc := range cases {
		insights := StockInsights([]Batch{nearExpiry(tc.remaining, tc.daysToExpiry)}, tc.runways)
		got := only(t, insights)
		if got.Code != CodeNearExpiry || got.Level != tc.want || got.Units != tc.remaining || got.Days != tc.daysToExpiry {
			t.Errorf("%s: INS-02 = %+v, want level %s", tc.name, got, tc.want)
		}
	}
}

func TestINS_03_RunwayUnderThreeDaysIsMedium(t *testing.T) {
	cases := []struct {
		name     string
		runway   Runway
		fires    bool
		wantDays int64
	}{
		{"sisa 5 laku 28 dalam 14 hari", Runway{Remaining: 5, RecentlySold: 28, AgeDays: 30}, true, 2},
		{"sisa 6 tepat tiga hari", Runway{Remaining: 6, RecentlySold: 28, AgeDays: 30}, false, 0},
		{"kemitraan baru empat hari", Runway{Remaining: 8, RecentlySold: 12, AgeDays: 4}, true, 2},
		{"belum ada penjualan", Runway{Remaining: 1, RecentlySold: 0, AgeDays: 30}, false, 0},
		{"umur nol dihitung satu hari", Runway{Remaining: 3, RecentlySold: 1, AgeDays: 0}, false, 0},
		{"kemitraan berakhir tidak diminta kirim lagi", Runway{Remaining: 5, RecentlySold: 28, AgeDays: 30, IsEnding: true}, false, 0},
	}
	for _, tc := range cases {
		tc.runway.PartnershipID, tc.runway.ProductID, tc.runway.ProductName = partnershipID, productID, "Roti Manis"
		insights := StockInsights(nil, []Runway{tc.runway})
		if !tc.fires {
			if len(insights) != 0 {
				t.Errorf("%s: unexpected %+v", tc.name, insights)
			}
			continue
		}
		got := only(t, insights)
		if got.Code != CodeRunningOut || got.Level != LevelMedium || got.SubjectID != productID || got.Days != tc.wantDays || got.Units != tc.runway.Remaining {
			t.Errorf("%s: INS-03 = %+v", tc.name, got)
		}
	}
}

func TestINS_16_PerishableBatchExpiringWhileStoreClosedIsHigh(t *testing.T) {
	closes, reopens := date(2026, time.November, 20), date(2026, time.November, 23)
	cases := []struct {
		expiry time.Time
		want   bool
	}{
		{date(2026, time.November, 20), true},
		{date(2026, time.November, 22), true},
		{date(2026, time.November, 23), false},
		{date(2026, time.November, 19), false},
	}
	for _, tc := range cases {
		if got := ExpiresWhileClosed(tc.expiry, closes, reopens); got != tc.want {
			t.Errorf("expiry %s: ExpiresWhileClosed = %v", tc.expiry.Format(time.DateOnly), got)
		}
	}
	batch := nearExpiry(5, 2)
	batch.ExpiresWhileClosed = true
	got := only(t, StockInsights([]Batch{batch}, []Runway{soldTwoADay()}))
	if got.Code != CodeExpiresWhileClosed || got.Level != LevelHigh || got.Units != 5 || got.Days != 2 {
		t.Fatalf("INS-16 = %+v", got)
	}
	batch.IsExpired, batch.IsNearExpiry, batch.DaysToExpiry = true, false, -1
	if expired := only(t, StockInsights([]Batch{batch}, nil)); expired.Code != CodeExpired {
		t.Fatalf("expired batch while closed = %+v", expired)
	}
}
