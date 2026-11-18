package domain

import "testing"

func TestSpec19_3_RankPutsHighFirstThenLargerAmountAndCapsAtSix(t *testing.T) {
	insights := []Insight{
		{SubjectID: "rendah", Level: LevelLow},
		{SubjectID: "sedang", Level: LevelMedium},
		{SubjectID: "tinggi-kecil", Level: LevelHigh, Amount: 100},
		{SubjectID: "tinggi-besar", Level: LevelHigh, Amount: 500},
		{SubjectID: "tinggi-nol-1", Level: LevelHigh},
		{SubjectID: "tinggi-nol-2", Level: LevelHigh},
		{SubjectID: "sedang-besar", Level: LevelMedium, Amount: 900},
	}
	ranked := Rank(insights)
	want := []string{"tinggi-besar", "tinggi-kecil", "tinggi-nol-1", "tinggi-nol-2", "sedang-besar", "sedang"}
	if len(ranked) != len(want) {
		t.Fatalf("len = %d, want %d", len(ranked), len(want))
	}
	for index, subject := range want {
		if ranked[index].SubjectID != subject {
			t.Fatalf("rank %d = %s, want %s", index, ranked[index].SubjectID, subject)
		}
	}
	if insights[0].SubjectID != "rendah" {
		t.Fatal("Rank must not reorder its input")
	}
	if empty := Rank(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("Rank(nil) = %v", empty)
	}
}
