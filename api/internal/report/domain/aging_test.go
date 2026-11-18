package domain

import "testing"

func agingVector() []OpenSettlement {
	return []OpenSettlement{
		{ID: "lewat", Number: "ST-202611-0001", Unpaid: 100, DaysToDue: -2, IsOverdue: true},
		{ID: "hari-ini", Number: "ST-202611-0002", Unpaid: 50, DaysToDue: 0},
		{ID: "tiga-hari", Number: "ST-202611-0003", Unpaid: 30, DaysToDue: 3},
		{ID: "empat-hari", Number: "ST-202611-0004", Unpaid: 20, DaysToDue: 4},
		{ID: "sanggah", Number: "ST-202611-0005", Unpaid: 70, DaysToDue: -5, IsOverdue: true, IsDisputed: true},
	}
}

func TestFR_RPT_06_AgeSettlementsBuckets(t *testing.T) {
	aging := AgeSettlements(agingVector())
	want := Aging{
		Unpaid:  CountAmount{Count: 5, Amount: 270},
		Overdue: CountAmount{Count: 1, Amount: 100},
		DueSoon: CountAmount{Count: 2, Amount: 80},
	}
	if aging != want {
		t.Fatalf("aging = %+v, want %+v", aging, want)
	}
	if empty := AgeSettlements(nil); empty != (Aging{}) {
		t.Fatalf("empty aging = %+v", empty)
	}
}

func TestINS_06_OverdueSettlementIsHighUnlessDisputed(t *testing.T) {
	insights := SettlementInsights(agingVector())
	if len(insights) != 1 {
		t.Fatalf("insights = %+v", insights)
	}
	got := insights[0]
	if got.Code != CodeSettlementOverdue || got.Level != LevelHigh || got.SubjectID != "lewat" || got.Days != 2 ||
		got.Amount != 100 || got.Number != "ST-202611-0001" {
		t.Fatalf("INS-06 = %+v", got)
	}
	if none := SettlementInsights(nil); none == nil || len(none) != 0 {
		t.Fatalf("no settlements gives %v", none)
	}
}
