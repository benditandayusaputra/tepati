package kernel_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

func day(value int) *time.Time {
	at := time.Date(2026, 12, value, 0, 0, 0, 0, time.UTC)
	return &at
}

func TestBR_STK_02_FEFOExampleSection12(t *testing.T) {
	batches := []kernel.Batch[string]{
		{Key: "B2", ExpiresOn: day(20), Remaining: 12},
		{Key: "B1", ExpiresOn: day(10), Remaining: 5},
	}
	allocations, err := kernel.AllocateFEFO(batches, 8)
	if err != nil {
		t.Fatal(err)
	}
	want := []kernel.Allocation[string]{{Key: "B1", Qty: 5}, {Key: "B2", Qty: 3}}
	if len(allocations) != len(want) || allocations[0] != want[0] || allocations[1] != want[1] {
		t.Fatalf("allocations = %v, want %v", allocations, want)
	}
}

func TestBR_STK_02_FEFOOrdering(t *testing.T) {
	early := time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC)
	late := early.Add(time.Hour)
	cases := []struct {
		name    string
		batches []kernel.Batch[string]
		qty     int
		want    []kernel.Allocation[string]
		wantErr error
	}{
		{"batch tanpa tanggal paling akhir", []kernel.Batch[string]{
			{Key: "tanpa", Remaining: 4, ReceivedAt: early},
			{Key: "bertanggal", ExpiresOn: day(30), Remaining: 2, ReceivedAt: late},
		}, 3, []kernel.Allocation[string]{{Key: "bertanggal", Qty: 2}, {Key: "tanpa", Qty: 1}}, nil},
		{"tanggal sama urut waktu titip", []kernel.Batch[string]{
			{Key: "baru", ExpiresOn: day(5), Remaining: 3, ReceivedAt: late},
			{Key: "lama", ExpiresOn: day(5), Remaining: 3, ReceivedAt: early},
		}, 4, []kernel.Allocation[string]{{Key: "lama", Qty: 3}, {Key: "baru", Qty: 1}}, nil},
		{"nol tidak mengalokasikan", []kernel.Batch[string]{{Key: "a", Remaining: 3}}, 0, []kernel.Allocation[string]{}, nil},
		{"melebihi stok ditolak", []kernel.Batch[string]{{Key: "a", Remaining: 3}}, 4, []kernel.Allocation[string]{}, kernel.ErrInsufficientStock},
		{"batch kosong dilewati", []kernel.Batch[string]{
			{Key: "habis", ExpiresOn: day(1), Remaining: 0}, {Key: "ada", ExpiresOn: day(2), Remaining: 2},
		}, 2, []kernel.Allocation[string]{{Key: "ada", Qty: 2}}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := kernel.AllocateFEFO(tc.batches, tc.qty)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("allocations = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBR_AGR_CommissionRoundsHalfUp(t *testing.T) {
	cases := []struct {
		name  string
		gross int64
		bps   int
		want  int64
	}{
		{"kue bawang 11.812,5 menjadi 11.813", 67500, 1750, 11813},
		{"keripik pedas tepat", 405000, 2000, 81000},
		{"komisi nol", 405000, 0, 0},
		{"komisi lima puluh persen", 15001, 5000, 7501},
		{"omzet nol", 0, 2000, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := kernel.CommissionOf(tc.gross, tc.bps); got != tc.want {
				t.Fatalf("CommissionOf(%d, %d) = %d, want %d", tc.gross, tc.bps, got, tc.want)
			}
		})
	}
}

func TestRuleErrorMatchesByCode(t *testing.T) {
	err := kernel.Rule("NOT_YOUR_TURN").With("pihak", "Warung Bu Sri")
	if !errors.Is(err, kernel.Rule("NOT_YOUR_TURN")) {
		t.Fatal("rule with params should match its code")
	}
	if errors.Is(err, kernel.ErrForbidden) {
		t.Fatal("different codes should not match")
	}
}

func TestFormatRupiahAndLabels(t *testing.T) {
	cases := []struct{ got, want string }{
		{kernel.FormatRupiah(691187), "Rp691.187"},
		{kernel.FormatRupiah(500), "Rp500"},
		{kernel.FormatRupiah(-1750), "-Rp1.750"},
		{kernel.FormatRupiah(100000000), "Rp100.000.000"},
		{kernel.ClockLabel(390), "06.30"},
		{kernel.PercentLabel(2000), "20%"},
		{kernel.PercentLabel(1750), "17,5%"},
		{kernel.WeekdayName(time.Monday), "Senin"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
	}
}

func TestDSP_15_3_ToleranceTwoUnitsOrTenPercent(t *testing.T) {
	cases := []struct {
		name                 string
		difference, recorded int
		want                 bool
	}{
		{"selisih dua unit pada catatan kecil", 2, 5, true},
		{"selisih tiga unit pada catatan kecil", -3, 5, false},
		{"sepuluh persen dari 50", 5, 50, true},
		{"lebih dari sepuluh persen dari 50", 6, 50, false},
	}
	for _, tc := range cases {
		if got := kernel.IsWithinTolerance(tc.difference, tc.recorded); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

func TestBR_DRP_14_DistanceBuckets(t *testing.T) {
	store := &kernel.Point{Latitude: -7.9666, Longitude: 112.6326}
	cases := []struct {
		name string
		at   *kernel.Point
		want string
	}{
		{"di depan toko", &kernel.Point{Latitude: -7.9667, Longitude: 112.6327}, kernel.BucketNear},
		{"sekitar 300 meter", &kernel.Point{Latitude: -7.9693, Longitude: 112.6326}, kernel.BucketMid},
		{"dua kilometer", &kernel.Point{Latitude: -7.9846, Longitude: 112.6326}, kernel.BucketFar},
		{"tanpa lokasi", nil, kernel.BucketUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := kernel.DistanceBucket(tc.at, store); got != tc.want {
				t.Fatalf("bucket = %s, want %s", got, tc.want)
			}
		})
	}
}
