package domain

import "testing"

func TestFR_STL_13_HasAgeUsesDashboardBuckets(t *testing.T) {
	cases := []struct {
		name       string
		settlement OpenSettlement
		age        string
		want       bool
	}{
		{name: "lewat dua hari termasuk lewat tempo", settlement: OpenSettlement{DaysToDue: -2, IsOverdue: true}, age: AgeOverdue, want: true},
		{name: "lewat dua hari bukan segera jatuh tempo", settlement: OpenSettlement{DaysToDue: -2, IsOverdue: true}, age: AgeDueSoon},
		{name: "jatuh tempo hari ini segera jatuh tempo", settlement: OpenSettlement{DaysToDue: 0}, age: AgeDueSoon, want: true},
		{name: "jatuh tempo hari ini belum lewat tempo", settlement: OpenSettlement{DaysToDue: 0}, age: AgeOverdue},
		{name: "tiga hari lagi segera jatuh tempo", settlement: OpenSettlement{DaysToDue: DueSoonDays}, age: AgeDueSoon, want: true},
		{name: "empat hari lagi tidak termasuk", settlement: OpenSettlement{DaysToDue: DueSoonDays + 1}, age: AgeDueSoon},
		{
			name: "lewat tempo tetapi disanggah tidak termasuk", settlement: OpenSettlement{DaysToDue: -5, IsOverdue: true, IsDisputed: true},
			age: AgeOverdue,
		},
		{name: "umur tak dikenal tidak cocok", settlement: OpenSettlement{DaysToDue: -2, IsOverdue: true}, age: "LAMA"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.settlement.HasAge(tc.age); got != tc.want {
				t.Fatalf("HasAge(%q) = %v, want %v", tc.age, got, tc.want)
			}
		})
	}
}
