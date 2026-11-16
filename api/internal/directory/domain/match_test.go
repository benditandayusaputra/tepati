package domain

import (
	"testing"
)

func TestFR_DIR_09_MatchScoreRequiredCase77(t *testing.T) {
	distance, timeliness := 5.0, 0.96
	match := Score(MatchInput{
		DistanceKm: &distance, ReachKm: 25, AcceptsCategory: true, PaymentTimeliness: &timeliness, DaysSinceActive: 1,
	})
	if match.Score != 77 {
		t.Fatalf("score = %d, want 77", match.Score)
	}
	if match.Label != "Sangat cocok" {
		t.Fatalf("label = %q, want Sangat cocok", match.Label)
	}
}

func TestFR_DIR_09_MatchScoreComponents(t *testing.T) {
	far, near := 30.0, 0.0
	cases := []struct {
		name  string
		input MatchInput
		want  int
	}{
		{"di luar jangkauan, toko baru, lama tidak aktif", MatchInput{DistanceKm: &far, HasTargetKinds: true, DaysSinceActive: 60}, 5},
		{"kebutuhan terbuka dan jenis incaran", MatchInput{DistanceKm: &near, HasOpenNeed: true, HasTargetKinds: true, IsTargetKind: true, DaysSinceActive: 20}, 90},
		{"tanpa titik asal", MatchInput{AcceptsCategory: true, DaysSinceActive: 0}, 40},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Score(tc.input).Score; got != tc.want {
				t.Fatalf("score = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestBR_DIR_03_WiderRadiusSteps(t *testing.T) {
	cases := []struct {
		from       int
		want       int
		isWidening bool
	}{
		{2, 5, true}, {5, 10, true}, {10, 25, true}, {25, 0, true}, {0, 0, false},
	}
	for _, tc := range cases {
		got, isWidening := WiderRadius(tc.from)
		if got != tc.want || isWidening != tc.isWidening {
			t.Fatalf("WiderRadius(%d) = %d %v, want %d %v", tc.from, got, isWidening, tc.want, tc.isWidening)
		}
	}
}

func TestBR_DIR_01_FormatKm(t *testing.T) {
	if got := FormatKm(1.24); got != "1,2 km" {
		t.Fatalf("FormatKm = %q, want 1,2 km", got)
	}
}
